package hm

import (
	"database/sql"
	"errors"
	"slices"
)

// No work without an estimated Taskosaur task (docs/fork-price-limits.md, HM-148; owner, 2026-12-21: "Even small task
// that passes through the factory need to be estimated"). A task starts only when it, or its goal, is linked to a
// Taskosaur key whose size and complexity were read at link time. The refusal goes through upstream's spec gate, so
// the owner sees it once as task.unstartable (seam S100 in Queue).

const (
	// ForkRequireEstimateKey switches the rule; off removes it (a home without Taskosaur).
	ForkRequireEstimateKey = "fork_require_estimate"
	forkGroupPrice         = "Price limits"

	// Why a task may not start, the start of upstream's "lint: " reason.
	ForkEstimateNoLink       = "estimate: no Taskosaur task is linked (hivemill tsr link KEY --goal G or --task T)"
	ForkEstimateNoSize       = "estimate: the linked Taskosaur task has no size (rate it, then run hivemill tsr link again)"
	ForkEstimateNoComplexity = "estimate: the linked Taskosaur task has no complexity (rate it, then run hivemill tsr link again)"
	ForkEstimateUnreadable   = "estimate: the Taskosaur links cannot be read: "

	// forkGoalCreatedAction is the fork's event on a goal made by `hivemill goal new`: its actor is who made it (seam
	// S101), so the boss may link the goals it made.
	forkGoalCreatedAction = "fork-goal-created"
	forkGoalEntity        = "goal"
)

func init() {
	Defaults[ForkRequireEstimateKey] = forkSwitchOn
	ForkRegisterSetting(ForkSetting{Key: ForkRequireEstimateKey, Group: forkGroupPrice, Label: "Work needs an estimated Taskosaur task",
		Help: "On: no task starts until it or its goal is linked to a Taskosaur task with a size and a complexity. " +
			"Off removes the rule: tasks start with no Taskosaur task at all.", Kind: ForkSwitch})
}

// forkEstimateOf is ok when one of the links carries a known size and a complexity; else the reason for the most
// complete one.
func forkEstimateOf(links []TsrLink) (bool, string) {
	why := ForkEstimateNoLink
	for _, l := range links {
		sized := slices.Contains(TsrSizes, l.Size)
		switch {
		case sized && l.Complexity > 0:
			return true, ""
		case sized:
			why = ForkEstimateNoComplexity
		case why == ForkEstimateNoLink:
			why = ForkEstimateNoSize
		}
	}
	return false, why
}

// ForkStartAllowed says whether task may start under the rule: ok when the rule is off, or when the task or its goal
// has an estimated link. Fail closed: a store error is not ok.
func (r *Runner) ForkStartAllowed(task string) (bool, string) {
	if r.Store.Cfg(ForkRequireEstimateKey) == forkSwitchOff {
		return true, ""
	}
	t, err := r.Store.Task(task)
	if err != nil {
		return false, ForkEstimateUnreadable + err.Error()
	}
	return r.forkLinksAllowed(t.Goal, task)
}

// ForkGoalStartAllowed is ForkStartAllowed for a goal's own links (the story-run engine's start, before it adds its task).
func (r *Runner) ForkGoalStartAllowed(goal string) (bool, string) {
	if r.Store.Cfg(ForkRequireEstimateKey) == forkSwitchOff {
		return true, ""
	}
	return r.forkLinksAllowed(goal, "")
}

func (r *Runner) forkLinksAllowed(goal, task string) (bool, string) {
	s, err := r.forkSQLite()
	if err != nil {
		return false, ForkEstimateUnreadable + err.Error()
	}
	var links []TsrLink
	if task != "" {
		if links, err = s.ForkTsrLinksOfTask(task); err != nil {
			return false, ForkEstimateUnreadable + err.Error()
		}
	}
	if goal != "" {
		g, err := s.ForkTsrLinksOfGoal(goal)
		if err != nil {
			return false, ForkEstimateUnreadable + err.Error()
		}
		links = append(links, g...)
	}
	return forkEstimateOf(links)
}

// forkDispatchProblems is upstream's spec gate for t (seam S100 in Queue), followed by the estimate rule's reason.
func (r *Runner) forkDispatchProblems(t Task) []string {
	if probs := DispatchProblems(t.Acceptance); len(probs) > 0 {
		return probs
	}
	if ok, why := r.ForkStartAllowed(t.ID); !ok {
		return []string{why}
	}
	return nil
}

// ForkNoteGoalCreated records who made goal (seam S101 after `hivemill goal new`); actor "" is the owner.
func (s *SQLite) ForkNoteGoalCreated(goal, actor string) error {
	return s.Event(or(actor, tsrOwnerActor), forkGoalEntity, goal, forkGoalCreatedAction, "")
}

// ForkGoalCreatedBy is the actor that made goal with `hivemill goal new`, "" when not recorded.
func (s *SQLite) ForkGoalCreatedBy(goal string) (string, error) {
	var actor string
	err := s.db.QueryRow(`SELECT actor FROM events WHERE entity=? AND entity_id=? AND action=? ORDER BY id LIMIT 1`,
		forkGoalEntity, goal, forkGoalCreatedAction).Scan(&actor)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return actor, err
}

const tsrOwnerActor = "owner"
