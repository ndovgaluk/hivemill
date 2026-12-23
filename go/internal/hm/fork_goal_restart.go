package hm

import (
	"errors"
	"fmt"
	"strings"
)

// Restart from scratch (docs/fork-stop-and-pause.md "Restart", HM-74): only while nothing of the goal is merged. The
// goal stops as ForkGoalStop does, each cancelled task's open PR is closed through upstream's CloseTaskPR (branch kept,
// so nothing is lost; its worktree goes through `hivemill clean` and its attic), and a new goal with the same text is
// filed. Both goals carry an event naming the other.

const (
	EvGoalRestarted = "goal.restarted"  // on the old goal: data "new"
	EvGoalRestartOf = "goal.restart_of" // on the new goal: data "old"
	forkRestartAct  = "restart"
)

// forkGoalMerged lists the tasks of goal with merged work: a task done, or a run that merged.
func forkGoalMerged(s *SQLite, goal string) ([]string, error) {
	tasks, err := s.Tasks(goal, "")
	if err != nil {
		return nil, err
	}
	var merged []string
	for _, t := range tasks {
		run, err := s.Run(t.ID)
		if err != nil {
			return nil, err
		}
		if t.Status == forkTaskDone || (run != nil && (run.State == Merged || run.MergeSHA != "")) {
			merged = append(merged, t.ID)
		}
	}
	return merged, nil
}

// ForkGoalRestart restarts goal from scratch and returns the new goal's id.
func (r *Runner) ForkGoalRestart(goal, reason, actor string) (string, error) {
	s, err := r.forkSQLite()
	if err != nil {
		return "", err
	}
	g, err := forkGoalOpen(s, goal, forkRestartAct)
	if err != nil {
		return "", err
	}
	merged, err := forkGoalMerged(s, goal)
	if err != nil {
		return "", err
	}
	if len(merged) > 0 {
		return "", fmt.Errorf("%w: %s has merged work (%s): a restart would discard it; stop the goal and file a new one",
			ErrRefused, goal, strings.Join(merged, ", "))
	}
	reason = forkReason(reason, forkRestartAct)
	if err := r.ForkGoalStop(goal, reason, actor); err != nil {
		if errors.Is(err, ErrForkStopFailed) { // fail closed: no new goal while a session of the old one may still run
			r.printf("goal %s: no new goal filed, a run did not stop; file it by hand once it has\n", goal)
		}
		return "", err
	}
	tasks, err := s.Tasks(goal, "")
	if err != nil {
		return "", err
	}
	var closed, notClosed []string
	for i := range tasks {
		t := &tasks[i]
		if t.Status != forkTaskCancelled || !r.MayHavePR(t) {
			continue
		}
		pr, err := r.CloseTaskPR(t)
		switch {
		case err != nil:
			r.printf("%s: PR not closed: %v\n", t.ID, err)
			notClosed = append(notClosed, t.ID)
		case pr != "":
			r.printf("%s closed (branch kept)\n", pr)
			closed = append(closed, pr)
		}
	}
	id, err := s.NewGoal(g.Project, g.Title, g.Intent, g.Criteria, g.Priority)
	if err != nil {
		return "", err
	}
	by := forkActor(actor)
	_ = r.Log.Emit(EvGoalRestarted, nil, Event{GoalID: goal, Project: g.Project,
		Data: map[string]any{"new": id, "closed": closed, "not_closed": notClosed, "reason": reason, "by": by}})
	_ = r.Log.Emit(EvGoalRestartOf, nil, Event{GoalID: id, Project: g.Project, Data: map[string]any{"old": goal, "reason": reason, "by": by}})
	r.printf("goal %s restarted as %s: %d PR(s) closed, branches kept; worktrees go with `hivemill clean`\n", goal, id, len(closed))
	if len(notClosed) > 0 {
		return id, ErrForkStopFailed
	}
	return id, nil
}
