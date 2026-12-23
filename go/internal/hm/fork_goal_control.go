package hm

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Pause, resume and stop of one goal (docs/fork-stop-and-pause.md "Goals", HM-112). A pause writes the hold first, so
// nothing new starts even when a stop fails; the goal's active runs end through the runner's own Stop, which keeps
// branch, PR and clone. Resume re-queues exactly the stopped tasks through Retry, which counts no retry for them.

// ErrForkStopFailed: a step of a goal control, halt or start failed (a run that did not stop, the planner); the others
// ran and the output names it (exit 1).
var ErrForkStopFailed = errors.New("some steps failed: the lines above name them; run the command again")

const (
	forkTaskCancelled = "cancelled"
	forkTaskDone      = "done"
	forkOwner         = "owner"
	forkStatusField   = "status"
)

func (r *Runner) forkSQLite() (*SQLite, error) {
	s, ok := r.Store.(*SQLite)
	if !ok {
		return nil, fmt.Errorf("goal controls need the factory database")
	}
	return s, nil
}

func forkActor(actor string) string {
	if actor == "" {
		return forkOwner
	}
	return actor
}

func forkReason(reason, action string) string {
	if reason = strings.TrimSpace(reason); reason != "" {
		return reason
	}
	return forkOwner + ": " + action
}

// forkGoalOpen loads a goal that is neither done nor cancelled.
func forkGoalOpen(s *SQLite, goal, action string) (*Goal, error) {
	g, err := s.Goal(goal)
	if err != nil {
		return nil, err
	}
	if g.Status == navGoalDone || g.Status == navGoalCancelled {
		return nil, fmt.Errorf("%w: %s is %s: nothing to %s", ErrRefused, goal, g.Status, action)
	}
	return g, nil
}

// forkStopGoalRuns stops every active run of goal and returns the stopped tasks; a run whose stop fails is printed and
// counted, and the others still stop.
func (r *Runner) forkStopGoalRuns(goal string) (stopped []string, failed int, err error) {
	runs, err := r.Store.Runs()
	if err != nil {
		return nil, 0, err
	}
	for _, x := range runs {
		if x.Goal != goal || !Active(x.State) {
			continue
		}
		if err := r.Stop(x.Task); err != nil {
			r.printf("%s: not stopped: %v\n", x.Task, err)
			failed++
			continue
		}
		r.printf("%s stopped (branch and PR kept)\n", x.Task)
		stopped = append(stopped, x.Task)
	}
	return stopped, failed, nil
}

// forkHoldGoal writes the hold, blocks the goal and stops its runs: the common start of pause and stop.
func (r *Runner) forkHoldGoal(s *SQLite, goal, hold, reason, actor string, kept []string) (*ForkHoldRow, int, error) {
	h := &ForkHoldRow{Scope: HoldScopeGoal, ID: goal, Hold: hold, Reason: reason, Since: s.now(), By: actor, Stopped: ForkStopped{Tasks: kept}}
	if err := s.ForkSetHold(*h); err != nil {
		return nil, 0, err
	}
	if err := s.SetGoalStatus(goal, navGoalBlocked); err != nil {
		return nil, 0, err
	}
	stopped, failed, err := r.forkStopGoalRuns(goal)
	if err != nil {
		return nil, 0, err
	}
	if n := len(r.ForkCloseWorkflowSessions(goal)); n > 0 { // the story-run engine's sessions have no run to stop
		r.printf("%d story-run session(s) of %s closed\n", n, goal)
	}
	for _, t := range stopped {
		if !slices.Contains(h.Stopped.Tasks, t) {
			h.Stopped.Tasks = append(h.Stopped.Tasks, t)
		}
	}
	return h, failed, s.ForkSetHold(*h)
}

func (r *Runner) forkGoalEvent(name string, g *Goal, h *ForkHoldRow, data map[string]any) {
	data["reason"], data["by"] = h.Reason, h.By
	_ = r.Log.Emit(name, nil, Event{GoalID: g.ID, Project: g.Project, Data: data})
}

// ForkGoalPause pauses goal: hold paused, status blocked, its active runs stopped and recorded.
func (r *Runner) ForkGoalPause(goal, reason, actor string) error {
	s, err := r.forkSQLite()
	if err != nil {
		return err
	}
	g, err := forkGoalOpen(s, goal, "pause")
	if err != nil {
		return err
	}
	if h, err := s.ForkHold(HoldScopeGoal, goal); err != nil || h != nil {
		if err == nil {
			err = fmt.Errorf("%w: %s is %s already", ErrRefused, goal, h.Hold)
		}
		return err
	}
	h, failed, err := r.forkHoldGoal(s, goal, HoldPaused, forkReason(reason, "pause"), forkActor(actor), nil)
	if err != nil {
		return err
	}
	r.forkGoalEvent(EvGoalPaused, g, h, map[string]any{"stopped": h.Stopped.Tasks})
	r.printf("goal %s paused: %d run(s) stopped, %d not stopped; nothing of it starts until `hivemill goal resume %s`\n",
		goal, len(h.Stopped.Tasks), failed, goal)
	if failed > 0 {
		return ErrForkStopFailed
	}
	return nil
}

// ForkGoalResume lifts a pause: status active, then each recorded task that is still a stopped run is restarted.
func (r *Runner) ForkGoalResume(goal, reason, actor string) error {
	s, err := r.forkSQLite()
	if err != nil {
		return err
	}
	if err := r.forkHaltedErr(); err != nil {
		return err
	}
	h, err := s.ForkHold(HoldScopeGoal, goal)
	if err != nil {
		return err
	}
	if h == nil {
		return fmt.Errorf("%w: %s is not paused; nothing to resume", ErrRefused, goal)
	}
	if h.Hold != HoldPaused {
		return fmt.Errorf("%w: %s was %s: a stopped goal is not resumed; start a new goal", ErrRefused, goal, h.Hold)
	}
	g, err := forkGoalOpen(s, goal, "resume")
	if err != nil {
		return err
	}
	if err := s.ForkClearHold(HoldScopeGoal, goal); err != nil {
		return err
	}
	if err := s.SetGoalStatus(goal, navGoalActive); err != nil {
		_ = s.ForkSetHold(*h) // the goal stays paused
		return err
	}
	var resumed, refused []string
	for _, t := range h.Stopped.Tasks {
		if run, err := s.Run(t); err != nil || run == nil || !stoppedRun(run) {
			continue // it moved on since the pause (cancelled, retried by hand): nothing to restart
		}
		out, err := r.Retry(t, "goal "+goal+" resumed")
		if err != nil {
			r.printf("%s: not restarted: %v\n", t, err)
			refused = append(refused, t)
			continue
		}
		r.printf("%s", out)
		resumed = append(resumed, t)
	}
	h.Reason, h.By = forkReason(reason, "resume"), forkActor(actor)
	r.forkGoalEvent(EvGoalResumed, g, h, map[string]any{"resumed": resumed, "refused": refused})
	r.printf("goal %s resumed: %d task(s) restarted, %d refused\n", goal, len(resumed), len(refused))
	return nil
}

// ForkGoalStop stops goal for good: as pause with hold stopped, then its open tasks and the goal are cancelled. Open
// PRs are listed, never closed.
func (r *Runner) ForkGoalStop(goal, reason, actor string) error {
	s, err := r.forkSQLite()
	if err != nil {
		return err
	}
	g, err := forkGoalOpen(s, goal, "stop")
	if err != nil {
		return err
	}
	var kept []string // a pause before the stop keeps its record
	if old, err := s.ForkHold(HoldScopeGoal, goal); err != nil {
		return err
	} else if old != nil {
		kept = old.Stopped.Tasks
	}
	h, failed, err := r.forkHoldGoal(s, goal, HoldStopped, forkReason(reason, "stop"), forkActor(actor), kept)
	if err != nil {
		return err
	}
	tasks, err := s.Tasks(goal, "")
	if err != nil {
		return err
	}
	var cancelled, prs []string
	for _, t := range tasks {
		if t.Status == forkTaskDone || t.Status == forkTaskCancelled {
			continue
		}
		if run, _ := s.Run(t.ID); run != nil && Active(run.State) {
			r.printf("%s: left open, its run did not stop\n", t.ID)
			continue
		}
		if err := s.UpdateTask(t.ID, map[string]any{forkStatusField: forkTaskCancelled}); err != nil {
			return err
		}
		cancelled = append(cancelled, t.ID)
		if t.PRURL != "" {
			prs = append(prs, t.ID+" "+t.PRURL)
		}
	}
	if err := s.SetGoalStatus(goal, navGoalCancelled); err != nil {
		return err
	}
	for _, p := range prs {
		r.printf("open PR left as it is: %s\n", p)
	}
	r.forkGoalEvent(EvGoalStopped, g, h, map[string]any{"stopped": h.Stopped.Tasks, "cancelled": cancelled, "prs": prs})
	r.printf("goal %s stopped: %d run(s) stopped, %d not stopped, %d task(s) cancelled\n", goal, len(h.Stopped.Tasks), failed,
		len(cancelled))
	if failed > 0 {
		return ErrForkStopFailed
	}
	return nil
}
