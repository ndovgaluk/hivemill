package workflow

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"factory/go/internal/hm"
	"factory/go/internal/tsr"
)

// ActorEngine is the actor of what the engine does on its own.
const ActorEngine = "engine"

// EventEntity is events.entity of the runner events the engine writes.
const EventEntity = hm.WorkflowEventEntity

const tsLayout = "2006-01-02T15:04:05-07:00"

// goalStatusCancelled is goals.status of a goal the owner or the boss gave up.
const goalStatusCancelled = "cancelled"

// Engine holds what one engine command works with.
type Engine struct {
	Env   hm.Env
	Now   func() time.Time
	State *sql.DB // workflow.db
	F     Factory // the runner; nil for a read-only command that could not open it
	T     Tracker // Taskosaur; nil until a step needs it (tracker)
}

// newTracker opens the Taskosaur client from the runner's token files; tests replace it.
var newTracker = func(env hm.Env) (Tracker, error) { return tsr.Load(hm.TsrConfigDir(env)) }

// tracker is the engine's Taskosaur client, opened once.
func (e *Engine) tracker() (Tracker, error) {
	if e.T == nil {
		t, err := newTracker(e.Env)
		if err != nil {
			return nil, err
		}
		e.T = t
	}
	return e.T, nil
}

// Run is one row of runs.
type Run struct {
	GoalID, StoryKey, Workflow, TaskID string
	State                              RunState
	CI                                 string
	Builder, BuilderSID                string // the builder's agent name and the session id the engine started (v3)
}

// runCols is the select list every Run is read with, in the order scanRun expects.
const runCols = "goal_id, story_key, workflow, COALESCE(task_id, ''), state, ci, COALESCE(builder, ''), COALESCE(builder_sid, '')"

type scanner interface{ Scan(dest ...any) error }

func scanRun(s scanner) (Run, error) {
	var r Run
	err := s.Scan(&r.GoalID, &r.StoryKey, &r.Workflow, &r.TaskID, &r.State, &r.CI, &r.Builder, &r.BuilderSID)
	return r, err
}

// Incident is one rejection, failure, warning or escalation, with everything known at that moment in Detail.
// Empty strings and a zero Round are stored as NULL.
type Incident struct {
	GoalID, ChildKey string
	Kind             Kind
	Cause            Cause
	Actor            string
	Round            int
	BaseSHA, HeadSHA string
	Summary          string
	Detail           map[string]any
}

func null(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// Record stores the incident and writes exactly one runner event for it (entity workflow, entity id the goal, action
// the kind, detail "cause=<cause> incident=<id>"). No free text goes into the event: the console shows the event log.
func (e *Engine) Record(inc Incident) (int64, error) {
	if inc.Detail == nil {
		inc.Detail = map[string]any{}
	}
	detail, err := json.Marshal(inc.Detail)
	if err != nil {
		return 0, fmt.Errorf("incident detail: %w", err)
	}
	var round any
	if inc.Round > 0 {
		round = inc.Round
	}
	res, err := e.State.Exec(`INSERT INTO incidents(goal_id, child_key, kind, cause, actor, round, base_sha, head_sha,
		summary, detail, created) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, inc.GoalID, null(inc.ChildKey), string(inc.Kind),
		string(inc.Cause), inc.Actor, round, null(inc.BaseSHA), null(inc.HeadSHA), inc.Summary, string(detail),
		e.Now().Format(tsLayout))
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, e.F.Event(inc.Actor, EventEntity, inc.GoalID, string(inc.Kind), fmt.Sprintf("cause=%s incident=%d", inc.Cause, id))
}

// advance moves one run forward by one step (Engine.step). A variable, so tests can make it fail.
var advance = func(e *Engine, r Run) error { return e.step(r) }

// Runs lists the runs, oldest first; goal "" means all.
func (e *Engine) Runs(goal string) ([]Run, error) {
	rows, err := e.State.Query(`SELECT `+runCols+` FROM runs WHERE ?1 = '' OR goal_id = ?1 ORDER BY created, goal_id`, goal)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Run
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Tick advances every run once. A run whose step fails or panics gets an engine-error incident and the others still
// run. The error returned is only about reading the runs or recording an incident.
func (e *Engine) Tick() error {
	runs, err := e.Runs("")
	if err != nil {
		return err
	}
	for _, r := range runs {
		if stepErr := safeAdvance(e, r); stepErr != nil {
			if _, err := e.Record(Incident{GoalID: r.GoalID, Kind: KindFailure, Cause: CauseEngineError,
				Actor: ActorEngine, Summary: "advance failed: " + firstLine(stepErr.Error()),
				Detail: map[string]any{"error": stepErr.Error(), "run_state": string(r.State), "story": r.StoryKey,
					"workflow": r.Workflow, "task_id": r.TaskID}}); err != nil {
				return fmt.Errorf("recording the failure of %s: %w", r.GoalID, err)
			}
		}
	}
	return nil
}

// safeAdvance runs one run's step in main's order: a cancelled goal closes the run, then the step. The goal holds
// (HM-134, holds) and the queued comments and mails (build loop) come in before the step with their parts.
func safeAdvance(e *Engine, r Run) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()
	if closed, err := e.closeIfGoalCancelled(r); err != nil || closed {
		return err
	}
	if held, err := e.held(r); err != nil || held {
		return err
	}
	return advance(e, r)
}

// counterHeld is 1 while the run waits on a hold; the first tick after it lifts restarts the sessions the hold ended.
const counterHeld = "held"

// held reports whether the factory is halted or the run's goal paused or stopped: then nothing is started, prompted,
// resumed, handed off or landed, and the run keeps its state. The pause or halt itself closed the run's sessions
// (ForkCloseWorkflowSessions). When the hold lifts, the builder is resumed in its stored session and a review in
// progress restarts with a fresh reviewer for the same round, neither counted.
func (e *Engine) held(r Run) (bool, error) {
	if r.State == RunDone || r.State == RunCancelled || r.State == RunFailed {
		return false, nil
	}
	if e.F.Halted() || e.F.GoalHeld(r.GoalID) {
		_, err := e.counter(r.GoalID, counterHeld, 1-mustCounter(e, r.GoalID, counterHeld), false)
		return true, err
	}
	if mustCounter(e, r.GoalID, counterHeld) == 0 {
		return false, nil
	}
	if _, err := e.counter(r.GoalID, counterHeld, 0, true); err != nil {
		return false, err
	}
	return false, e.afterHold(r)
}

func mustCounter(e *Engine, goal, name string) int {
	n, _ := e.counter(goal, name, 0, false)
	return n
}

// afterHold restarts what a hold ended: the builder in its own session (while the engine builds; a handed-off run is
// upstream's), and a review in progress as a fresh reviewer of the same round.
func (e *Engine) afterHold(r Run) error {
	kids, err := e.children(r.GoalID)
	if err != nil {
		return err
	}
	for i := range kids {
		if kids[i].state == string(ChildReviewing) {
			kids[i].state = string(ChildInReview)
			if err := e.setChild(r.GoalID, kids[i]); err != nil {
				return err
			}
			if err := e.startReview(r, &kids[i], true); err != nil {
				return err
			}
		}
	}
	if handed, _ := e.counter(r.GoalID, counterHandedOff, 0, false); handed > 0 || r.Builder == "" || r.BuilderSID == "" {
		return nil
	}
	switch r.State {
	case RunBuilding, RunBuilt, RunMerging, RunGating, RunLanding:
	default:
		return nil
	}
	if alive, known := e.F.Alive(r.Builder); alive || !known {
		return nil
	}
	used, err := e.countSince(r.GoalID, "", CauseBuilderResumed) // the text shows the count; the hold adds none
	if err != nil {
		return err
	}
	text, err := e.builderResumedText(r, kids, used)
	if err != nil {
		return err
	}
	prompt, err := e.writeBuilderPrompt(r.GoalID)
	if err != nil {
		return err
	}
	clone, _, _, err := e.F.Checkout(r.TaskID)
	if err != nil {
		return err
	}
	sid, err := e.F.Start(r.TaskID, hm.Launch{Role: hm.WorkflowLaunchBuilder, Name: r.Builder, Cwd: clone, PromptFile: prompt,
		Kickoff: text, Resume: r.BuilderSID})
	if err != nil {
		return err // tried again by the next tick's resume rules (checkBuilder)
	}
	if sid != "" && sid != r.BuilderSID {
		if _, err := e.State.Exec("UPDATE runs SET builder_sid=?, updated=? WHERE goal_id=?", sid, e.Now().Format(tsLayout),
			r.GoalID); err != nil {
			return err
		}
	}
	_, err = e.Record(Incident{GoalID: r.GoalID, Kind: KindWarning, Cause: CauseBuilderWoken, Actor: ActorEngine,
		Summary: fmt.Sprintf("builder %s resumed after a hold; not counted", r.Builder),
		Detail:  map[string]any{"agent": r.Builder, "session": r.BuilderSID, "counted": false}})
	return err
}

// closeIfGoalCancelled ends a run whose goal was cancelled in the runner: without it the engine kept bringing the
// builder back, and the abandoned run blocked a new start for its stories. A goal that cannot be read counts as not
// cancelled.
func (e *Engine) closeIfGoalCancelled(r Run) (bool, error) {
	if r.State == RunDone || r.State == RunCancelled || e.F.GoalStatus(r.GoalID) != goalStatusCancelled {
		return false, nil
	}
	if err := e.setRunState(r.GoalID, RunCancelled); err != nil {
		return false, err
	}
	_, err := e.Record(Incident{GoalID: r.GoalID, Kind: KindWarning, Cause: CauseGoalCancelled, Actor: ActorEngine,
		Summary: "the run's goal was cancelled in the runner; the run is closed",
		Detail:  map[string]any{"run_state": string(r.State), "story": r.StoryKey, "task_id": r.TaskID}})
	return true, err
}

func (e *Engine) setRunState(goal string, s RunState) error {
	_, err := e.State.Exec("UPDATE runs SET state=?, updated=? WHERE goal_id=?", string(s), e.Now().Format(tsLayout), goal)
	return err
}

func firstLine(s string) string {
	for i, c := range s {
		if c == '\n' {
			return s[:i]
		}
	}
	return s
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

type childRow struct {
	key, story, state, base, head string
	rounds                        int
	reviewer, reviewerSID         string // v3
}

func (e *Engine) children(goal string) ([]childRow, error) {
	rows, err := e.State.Query(`SELECT child_key, story_key, state, rounds, COALESCE(base_sha, ''), COALESCE(head_sha, ''),
		COALESCE(reviewer, ''), COALESCE(reviewer_sid, '') FROM children WHERE goal_id=? ORDER BY position`, goal)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var kids []childRow
	for rows.Next() {
		var c childRow
		if err := rows.Scan(&c.key, &c.story, &c.state, &c.rounds, &c.base, &c.head, &c.reviewer, &c.reviewerSID); err != nil {
			return nil, err
		}
		kids = append(kids, c)
	}
	return kids, rows.Err()
}

type storyCount struct {
	key         string
	done, total int
}

// storyCounts is, per story in run order, how many of its children passed review (or went further).
func storyCounts(kids []childRow) []storyCount {
	var out []storyCount
	for _, c := range kids {
		if len(out) == 0 || out[len(out)-1].key != c.story {
			out = append(out, storyCount{key: c.story})
		}
		s := &out[len(out)-1]
		s.total++
		if c.state == string(ChildReviewed) || c.state == string(ChildReported) || c.state == string(ChildDone) {
			s.done++
		}
	}
	return out
}
