package workflow

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"factory/go/internal/hm"
	"factory/go/internal/tsr"
)

// Templates the build loop fills (loaded, never reworded).
const (
	builderResumedTemplate = assetPromptsDir + "/builder-resumed.md"
	builderFreshTemplate   = assetPromptsDir + "/builder-fresh.md"
)

// Placeholders of those templates (the kickoff ones are in start.go).
const (
	phResumeCount   = "resume_count"
	phMaxResumes    = "max_resumes"
	phChildrenState = "children_state"
	phPending       = "pending"
	phChildrenDone  = "children_done"
	phChildrenTodo  = "children_todo"
)

// eventBuilt is the runner event of a builder's `built`.
const eventBuilt = "built"

// counterOpenPRLive is 1 once the builder had the instruction to open the pull request while it was running.
const counterOpenPRLive = "open-pr-delivered"

// counterSpawnRefused prefixes the per-name counter of refused session starts.
const counterSpawnRefused = "spawn-refused:"

// step advances one run by one tick: its queued actions first, then the step of its state.
func (e *Engine) step(r Run) error {
	switch r.State {
	case RunStarting:
		return e.advanceStarting(r)
	case RunBuilding, RunBuilt:
		if err := e.runPending(r); err != nil {
			return err
		}
		if err := e.advanceBuilding(r); err != nil {
			return err
		}
		if r.CI == CILocal || r.CI == CINone {
			return e.startLanding(r)
		}
		return e.openPR(r)
	case RunGating:
		if err := e.runPending(r); err != nil {
			return err
		}
		return e.advanceGating(r)
	case RunLanding:
		if err := e.runPending(r); err != nil {
			return err
		}
		return e.advanceLanding(r)
	case RunMerging:
		if err := e.runPending(r); err != nil {
			return err
		}
		return e.advanceMerging(r)
	case RunLinking, RunReporting, RunClosing, RunAnnouncing:
		return e.finish(r)
	}
	return nil
}

// advanceStarting starts the builder of a run that found no slot at start. A builder already live under the run's
// name (the engine stopped between the start and recording it) is adopted with the session id upstream recorded.
func (e *Engine) advanceStarting(r Run) error {
	if r.TaskID == "" || r.Builder == "" {
		return nil
	}
	alive, known := e.F.Alive(r.Builder)
	if !known {
		return nil
	}
	if alive {
		sid := e.F.SessionOf(r.TaskID, r.Builder)
		if sid == "" {
			return nil // live but not recorded yet: the next tick looks again
		}
		_, err := e.State.Exec("UPDATE runs SET builder_sid=?, state=?, updated=? WHERE goal_id=?", sid, string(RunBuilding),
			e.Now().Format(tsLayout), r.GoalID)
		return err
	}
	_, err := e.startBuilder(r)
	return err
}

func (e *Engine) setChild(goal string, c childRow) error {
	_, err := e.State.Exec(`UPDATE children SET state=?, rounds=?, base_sha=?, head_sha=?, updated=? WHERE goal_id=? AND child_key=?`,
		c.state, c.rounds, null(c.base), null(c.head), e.Now().Format(tsLayout), goal, c.key)
	return err
}

// advanceBuilding moves a building (or built) run on by one tick: a child the builder set In Review, with its commits
// recorded for the next round, becomes in_review; one review at a time runs (review.go); a builder that ended while
// work is left is resumed.
func (e *Engine) advanceBuilding(r Run) error {
	kids, err := e.children(r.GoalID)
	if err != nil {
		return err
	}
	tr, err := e.tracker()
	if err != nil {
		return err
	}
	for i := range kids {
		c := &kids[i]
		if c.state != string(ChildTodo) && c.state != string(ChildFixing) {
			continue
		}
		t, err := tr.TaskByKey(c.key)
		if err != nil {
			return err
		}
		if !inReview(t.Status) {
			continue
		}
		// the commits were recorded when the builder set the status (tsr status ... in_review); a child moved
		// another way has none for this round and waits until the builder runs that command
		cs, err := e.commitsOf(r.GoalID, c.key, c.rounds+1)
		if err != nil || len(cs) == 0 {
			continue
		}
		c.state = string(ChildInReview)
		if err := e.setChild(r.GoalID, *c); err != nil {
			return err
		}
	}
	if stopped, err := e.advanceReview(r, kids); err != nil || stopped {
		return err
	}
	left := 0
	for _, c := range kids {
		if c.state == string(ChildTodo) || c.state == string(ChildFixing) {
			left++
		}
	}
	if left > 0 {
		return e.checkBuilder(r, kids, left)
	}
	return nil
}

func inReview(s tsr.Status) bool { return s.UserAction != nil && *s.UserAction == tsr.UserActionReview }

// countSince counts this run's incidents of one cause (and child, when given) after the owner's last resume.
func (e *Engine) countSince(goal, child string, cause Cause) (int, error) {
	var n int
	err := e.State.QueryRow(`SELECT count(*) FROM incidents WHERE goal_id=?1 AND cause=?2 AND (?3 = '' OR child_key=?3)
		AND id > COALESCE((SELECT max(id) FROM incidents WHERE goal_id=?1 AND cause=?4), 0)`,
		goal, string(cause), child, string(CauseOwnerResumed)).Scan(&n)
	return n, err
}

// workInHand reports whether the ended builder had work it was doing (an early end, which counts against
// MaxBuilderResumes) rather than new work that arrived after it ended (a wake-up, not limited; HM-35 finding 6): a
// child still to build, a child to fix whose findings reached the builder while it ran or after a later resume, or the
// pull request after its instruction reached the builder.
func (e *Engine) workInHand(r Run, kids []childRow) (bool, error) {
	var lastWake int64
	e.State.QueryRow(`SELECT COALESCE(max(id), 0) FROM incidents WHERE goal_id=? AND cause IN (?, ?)`, r.GoalID,
		string(CauseBuilderResumed), string(CauseBuilderWoken)).Scan(&lastWake)
	open := false
	for _, c := range kids {
		switch c.state {
		case string(ChildTodo):
			return true, nil
		case string(ChildFixing):
			open = true
			var id int64
			var raw string
			if err := e.State.QueryRow(`SELECT id, detail FROM incidents WHERE goal_id=? AND child_key=? AND cause=?
				ORDER BY id DESC LIMIT 1`, r.GoalID, c.key, string(CauseReviewChanges)).Scan(&id, &raw); err != nil {
				continue
			}
			var d struct {
				BuilderLive bool `json:"builder_live"`
			}
			json.Unmarshal([]byte(raw), &d)
			if d.BuilderLive || id < lastWake {
				return true, nil
			}
		}
	}
	if open {
		return false, nil
	}
	delivered, err := e.counter(r.GoalID, counterOpenPRLive, 0, false)
	return delivered > 0, err
}

// checkBuilder resumes a builder that ended while work is left, in its own session (Launch.Resume = the recorded
// session id) with the resumed-builder text. An early end with work in hand is limited to MaxBuilderResumes; a resume
// that only delivers new work is not. With no session id, or after MaxSpawnRetries refusals in a row, the run stops
// for the boss. When the terminals cannot be listed nothing happens and nothing is counted this tick. The engine never
// starts a builder fresh on its own: a fresh builder would not know the earlier children.
func (e *Engine) checkBuilder(r Run, kids []childRow, left int) error {
	alive, known := e.F.Alive(r.Builder)
	if !known || alive || r.Builder == "" {
		return nil
	}
	sid := r.BuilderSID
	if sid == "" { // started but not recorded (the engine stopped in between): upstream's session row has it
		sid = e.F.SessionOf(r.TaskID, r.Builder)
	}
	inWork, err := e.workInHand(r, kids)
	if err != nil {
		return err
	}
	used, err := e.countSince(r.GoalID, "", CauseBuilderResumed)
	if err != nil {
		return err
	}
	why := ""
	switch {
	case inWork && used >= e.lim(hm.BIWorkflowResumes):
		why = fmt.Sprintf("resumed %d times already (limit %d)", used, e.lim(hm.BIWorkflowResumes))
	case sid == "":
		why = "no session id is recorded for it"
	}
	if why != "" {
		q := fmt.Sprintf("Story run %s: the builder %s ended while %d children are not built; it was not resumed: %s. "+
			"Decide, then %s %s --goal %s (add --fresh-builder for a new session that is told what is built).",
			r.GoalID, r.Builder, left, why, Bin, cmdResume, r.GoalID)
		return e.stopRun(r, Incident{Kind: KindEscalation, Cause: CauseBuilderResumeLimit, Actor: ActorEngine,
			Summary: fmt.Sprintf("builder %s ended with %d children left: %s", r.Builder, left, firstLine(why)),
			Detail:  map[string]any{"agent": r.Builder, "children_left": left, "why": why, "resumes_used": used}}, q)
	}
	count, cause := used, CauseBuilderWoken
	summary := fmt.Sprintf("builder %s resumed to receive new work; not counted", r.Builder)
	if inWork {
		count, cause = used+1, CauseBuilderResumed
		summary = fmt.Sprintf("builder %s ended early; resumed %d of %d", r.Builder, count, e.lim(hm.BIWorkflowResumes))
	}
	text, err := e.builderResumedText(r, kids, count)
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
	var newSID string
	ok, err := e.spawnRetried(r, r.Builder, func() error {
		var serr error
		newSID, serr = e.F.Start(r.TaskID, hm.Launch{Role: hm.WorkflowLaunchBuilder, Name: r.Builder, Cwd: clone,
			PromptFile: prompt, Kickoff: text, Resume: sid})
		return serr
	})
	if err != nil || !ok {
		return err // refused: retried next tick, or the run was stopped after MaxSpawnRetries
	}
	if newSID == "" {
		newSID = sid
	}
	if _, err := e.State.Exec("UPDATE runs SET builder_sid=?, updated=? WHERE goal_id=?", newSID, e.Now().Format(tsLayout),
		r.GoalID); err != nil {
		return err
	}
	if left == 0 { // the open-PR instruction reached it with this text
		e.counter(r.GoalID, counterOpenPRLive, 1, false)
	}
	_, err = e.Record(Incident{GoalID: r.GoalID, Kind: KindWarning, Cause: cause, Actor: ActorEngine, Summary: summary,
		Detail: map[string]any{"agent": r.Builder, "session": sid, "resume": count, "counted": inWork}})
	return err
}

func (e *Engine) builderResumedText(r Run, kids []childRow, n int) (string, error) {
	tmpl, err := template(builderResumedTemplate)
	if err != nil {
		return "", err
	}
	_, branch, _, err := e.F.Checkout(r.TaskID)
	if err != nil {
		return "", err
	}
	var lines []string
	pending := ""
	for _, c := range kids {
		lines = append(lines, fmt.Sprintf("- %s (story %s): %s", c.key, c.story, c.state))
		if pending == "" && c.state == string(ChildFixing) {
			pending = fmt.Sprintf("fix the review findings on child %s (%s %s %s %s)", c.key, Bin, cmdTsr, tsrShow, c.key)
		}
	}
	for _, c := range kids {
		if pending == "" && c.state == string(ChildTodo) {
			pending = fmt.Sprintf("child %s is in work", c.key)
		}
	}
	if pending == "" {
		pending = "open the pull request (see the earlier instruction)"
	}
	return fill(builderResumedTemplate, tmpl, map[string]string{phResumeCount: strconv.Itoa(n),
		phMaxResumes: strconv.Itoa(e.lim(hm.BIWorkflowResumes)), phGoal: r.GoalID, phTask: r.TaskID, phBranch: branch,
		phChildrenState: strings.Join(lines, "\n"), phPending: pending})
}

// spawnRetried runs one session start. A refusal is retried on the next ticks; only the MaxSpawnRetries-th refusal in
// a row for the same agent name stops the run for the boss (HM-35 finding 5). ok reports a successful start.
func (e *Engine) spawnRetried(r Run, name string, spawn func() error) (ok bool, err error) {
	key := counterSpawnRefused + name
	serr := spawn()
	if serr == nil {
		_, err = e.counter(r.GoalID, key, 0, true)
		return true, err
	}
	n, err := e.counter(r.GoalID, key, 1, false)
	if err != nil || n < e.lim(hm.BIWorkflowSpawnRetries) {
		return false, err
	}
	e.counter(r.GoalID, key, 0, true)
	q := fmt.Sprintf("Story run %s: %s could not be started %d times in a row; the last answer: %s. The run is stopped. "+
		"Fix the cause, then %s %s --goal %s.", r.GoalID, name, n, firstLine(serr.Error()), Bin, cmdResume, r.GoalID)
	return false, e.stopRun(r, Incident{Kind: KindEscalation, Cause: CauseSpawnRetryLimit, Actor: ActorEngine,
		Summary: fmt.Sprintf("%s refused %d times in a row", name, n),
		Detail:  map[string]any{"agent": name, "refusals": n, "error": serr.Error()}}, q)
}

// stopRun blocks the run, asks the boss and records the incident (with the ask's error, when there is one).
func (e *Engine) stopRun(r Run, inc Incident, question string) error {
	if err := e.setRunState(r.GoalID, RunBlocked); err != nil {
		return err
	}
	askErr := e.F.Ask(r.TaskID, question)
	inc.GoalID = r.GoalID
	if inc.Detail == nil {
		inc.Detail = map[string]any{}
	}
	inc.Detail["task_id"] = r.TaskID
	if askErr != nil {
		inc.Detail["ask_error"] = askErr.Error()
	}
	if _, err := e.Record(inc); err != nil {
		return err
	}
	return askErr
}

// blocked stops the run on one child: child and run state blocked, an escalation incident, an ask to the boss.
func (e *Engine) blocked(r Run, child, reason string) error {
	res, err := e.State.Exec("UPDATE children SET state=?, updated=? WHERE goal_id=? AND child_key=?",
		string(ChildBlocked), e.Now().Format(tsLayout), r.GoalID, child)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return usageError{fmt.Sprintf("%s is not a child of run %s", child, r.GoalID)}
	}
	q := fmt.Sprintf("Story run %s is blocked on %s: the builder %s cannot build it as written:\n\n%s\n\nIts comment on %s "+
		"has the details. Decide, tell the builder, then %s %s --goal %s.", r.GoalID, child, r.Builder, reason, child, Bin,
		cmdResume, r.GoalID)
	return e.stopRun(r, Incident{ChildKey: child, Kind: KindEscalation, Cause: CauseBuilderBlocked, Actor: r.Builder,
		Summary: firstLine(reason), Detail: map[string]any{"reason": reason}}, q)
}

// builderRun is the run whose recorded builder is the caller (launch role task); anyone else is refused.
func (e *Engine) builderRun() (Run, error) {
	actor := e.Env.Actor
	r, err := scanRun(e.State.QueryRow(`SELECT `+runCols+` FROM runs WHERE builder=? AND state NOT IN (?, ?)
		ORDER BY created DESC LIMIT 1`, actor, string(RunDone), string(RunCancelled)))
	if err != nil {
		return Run{}, errRole{fmt.Sprintf("%s is not the builder of a story run; only a run's builder may do this", actor)}
	}
	if _, err := e.who(r.GoalID, "", CallerBuilder); err != nil {
		return Run{}, err
	}
	return r, nil
}

// built marks the builder's run built.
func (e *Engine) built(r Run, w io.Writer) error {
	if err := e.setRunState(r.GoalID, RunBuilt); err != nil {
		return err
	}
	if err := e.F.Event(e.Env.Actor, EventEntity, r.GoalID, eventBuilt, "run built"); err != nil {
		return err
	}
	fmt.Fprintf(w, "run %s: built\n", r.GoalID)
	return nil
}

// resume lets a stopped run go on (boss or owner): stuck children get their rounds back, blocked children wait to be
// built again, and the counters of early ends start over. --fresh-builder starts a new builder session under the same
// name, told what is built; otherwise an ended builder is resumed by the next tick.
func (e *Engine) resume(goal string, freshBuilder bool, who Caller, w io.Writer) error {
	r, err := scanRun(e.State.QueryRow(`SELECT `+runCols+` FROM runs WHERE goal_id=?`, goal))
	if err != nil {
		return usageError{fmt.Sprintf("no run %s", goal)}
	}
	if r.State != RunBlocked {
		return usageError{fmt.Sprintf("run %s is %s, not blocked; nothing to resume", goal, r.State)}
	}
	kids, err := e.children(goal)
	if err != nil {
		return err
	}
	for _, c := range kids {
		switch c.state {
		case string(ChildStuck):
			c.state, c.rounds = string(ChildFixing), 0
		case string(ChildBlocked):
			c.state = string(ChildTodo)
		default:
			continue
		}
		if err := e.setChild(goal, c); err != nil {
			return err
		}
	}
	if _, err := e.Record(Incident{GoalID: goal, Kind: KindWarning, Cause: CauseOwnerResumed, Actor: string(who),
		Summary: fmt.Sprintf("run resumed by %s (fresh builder: %v)", who, freshBuilder),
		Detail:  map[string]any{"fresh_builder": freshBuilder}}); err != nil {
		return err
	}
	if freshBuilder {
		if err := e.startFreshBuilder(r, kids); err != nil {
			return err
		}
	}
	next := RunMerging // every child reviewed: the pull request is handed off again
	for _, c := range kids {
		if c.state != string(ChildReviewed) {
			next = RunBuilding
		}
	}
	if _, err := e.counter(goal, counterHandedOff, 0, true); err != nil {
		return err
	}
	if err := e.setRunState(goal, next); err != nil {
		return err
	}
	fmt.Fprintf(w, "run %s: %s again\n", goal, next)
	return nil
}

// startFreshBuilder is the one path that starts a builder without Resume: the owner's or the boss's decision.
func (e *Engine) startFreshBuilder(r Run, kids []childRow) error {
	if alive, known := e.F.Alive(r.Builder); !known || alive {
		return fmt.Errorf("the builder %s is still running or its state is unknown; close it first", r.Builder)
	}
	keys, err := e.storyKeys(r.GoalID)
	if err != nil {
		return err
	}
	var done, todo []string
	for _, c := range kids {
		if c.head != "" && c.state != string(ChildTodo) {
			done = append(done, fmt.Sprintf("- %s (story %s): %s..%s, %s", c.key, c.story, c.base, c.head, c.state))
		} else {
			todo = append(todo, c.key)
		}
	}
	if len(done) == 0 {
		done = []string{"- none"}
	}
	clone, branch, _, err := e.F.Checkout(r.TaskID)
	if err != nil {
		return err
	}
	tmpl, err := template(builderFreshTemplate)
	if err != nil {
		return err
	}
	kick, err := fill(builderFreshTemplate, tmpl, map[string]string{phAgent: r.Builder, phGoal: r.GoalID, phTask: r.TaskID,
		phBranch: branch, phStories: strings.Join(keys, ", "), phChildrenDone: strings.Join(done, "\n"),
		phChildrenTodo: strings.Join(todo, ", ")}, phChildrenTodo)
	if err != nil {
		return err
	}
	prompt, err := e.writeBuilderPrompt(r.GoalID)
	if err != nil {
		return err
	}
	sid, err := e.F.Start(r.TaskID, hm.Launch{Role: hm.WorkflowLaunchBuilder, Name: r.Builder, Cwd: clone, PromptFile: prompt,
		Kickoff: kick})
	if err != nil {
		return err
	}
	_, err = e.State.Exec("UPDATE runs SET builder_sid=?, updated=? WHERE goal_id=?", sid, e.Now().Format(tsLayout), r.GoalID)
	return err
}

// Pending outside effects, done after the engine's own state is saved (HM-35 finding 7). main's mail is split in two
// on the Go runner: a prompt typed into a session, and an ask to the boss.
const (
	pendingComment = "comment"
	pendingMark    = "mark"
	pendingPrompt  = "prompt"
	pendingAsk     = "ask"
	pendingMailV2  = "mail" // a version-2 database's mail rows; migrated to prompt or ask
)

type pendingPayload struct {
	Key, Text, Agent, Ref, To, Subject, Kind string
	Passed                                   bool
}

// errHeld holds a prompt without a warning until its session is idle.
var errHeld = errors.New("held until the session is idle")

func (e *Engine) addPending(goal, child, action string, p pendingPayload) error {
	b, _ := json.Marshal(p)
	_, err := e.State.Exec("INSERT INTO pending(goal_id, child_key, action, payload, created) VALUES(?,?,?,?,?)",
		goal, null(child), action, string(b), e.Now().Format(tsLayout))
	return err
}

// runPending does a run's queued actions in order, each once: a done item is deleted, the first failure stops the
// queue until the next tick (one warning per item). A prompt to a busy session is held without a warning, and with it
// that session's later prompts; the other items go on.
func (e *Engine) runPending(r Run) error {
	rows, err := e.State.Query("SELECT id, COALESCE(child_key, ''), action, payload FROM pending WHERE goal_id=? ORDER BY id", r.GoalID)
	if err != nil {
		return err
	}
	type item struct {
		id            int64
		child, action string
		p             pendingPayload
	}
	var items []item
	for rows.Next() {
		var it item
		var raw string
		if err := rows.Scan(&it.id, &it.child, &it.action, &raw); err != nil {
			rows.Close()
			return err
		}
		json.Unmarshal([]byte(raw), &it.p)
		items = append(items, it)
	}
	rows.Close()
	held := map[string]bool{} // sessions whose prompt waits: their later prompts wait too, other items go on
	for _, it := range items {
		if it.action == pendingPrompt && held[it.p.To] {
			continue
		}
		err := e.doPending(r, it.action, it.p)
		if errors.Is(err, errHeld) {
			held[it.p.To] = true
			continue
		}
		if err != nil {
			summary := fmt.Sprintf("queued %s for %s failed; retried next tick", it.action, it.child)
			var n int
			e.State.QueryRow("SELECT count(*) FROM incidents WHERE goal_id=? AND cause=? AND summary=?", r.GoalID,
				string(CausePendingFailed), summary).Scan(&n)
			if n == 0 {
				detail := map[string]any{"action": it.action, "error": err.Error(), "pending_id": it.id}
				var te *tsr.Error
				if errors.As(err, &te) {
					detail["http_status"], detail["route"] = te.Status, te.Method+" "+te.Path
				}
				e.Record(Incident{GoalID: r.GoalID, ChildKey: it.child, Kind: KindWarning, Cause: CausePendingFailed,
					Actor: ActorEngine, Summary: summary, Detail: detail})
			}
			return nil
		}
		if _, err := e.State.Exec("DELETE FROM pending WHERE id=?", it.id); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) doPending(r Run, action string, p pendingPayload) error {
	switch action {
	case pendingPrompt:
		if idle, known := e.F.Idle(p.To); !known || !idle {
			return errHeld
		}
		return e.F.Prompt(p.To, p.Text)
	case pendingAsk:
		return e.F.Ask(r.TaskID, p.Text)
	}
	tr, err := e.tracker()
	if err != nil {
		return err
	}
	t, err := tr.TaskByKey(p.Key)
	if err != nil {
		return err
	}
	switch action {
	case pendingComment:
		return tr.Comment(t.ID, p.Text)
	case pendingMark:
		result := tsr.ResultFailed
		if p.Passed {
			result = tsr.ResultPassed
		}
		return tr.AgentCheck(t.ID, tsr.CheckReview, &result, p.Agent, p.Ref)
	}
	return fmt.Errorf("unknown queued action %q", action)
}
