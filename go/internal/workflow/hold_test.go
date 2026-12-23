package workflow

import (
	"testing"

	"factory/go/internal/hm"
)

// hold puts the goal (or, with scope factory, the whole factory) on hold as the fork's pause and halt write it; the
// pause's own session closing is pinned in hm (TestForkPauseAndHaltCloseTheEnginesSessions), so the rig marks the
// sessions ended itself.
func (r *startRig) hold(t *testing.T, scope, id, kind string) {
	t.Helper()
	if err := r.s.ForkSetHold(hm.ForkHoldRow{Scope: scope, ID: id, Hold: kind}); err != nil {
		t.Fatal(err)
	}
	r.alive = false
	for name := range r.live {
		r.live[name] = false
	}
}

func (r *startRig) unhold(t *testing.T, scope, id string) {
	t.Helper()
	if err := r.s.ForkClearHold(scope, id); err != nil {
		t.Fatal(err)
	}
}

func (r *startRig) resumesCounted(t *testing.T) int {
	n, err := r.state(t).countSince(testFirstRun, "", CauseBuilderResumed)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// main: TestARunOfAPausedGoalWaits (goalHeld, HM-42). A paused goal's run starts, prompts and resumes nobody and
// keeps its state; on resume the builder comes back in its stored session and the review in progress restarts with a
// fresh reviewer of the same round, neither counted.
func TestARunOfAPausedGoalWaitsThenContinuesUncounted(t *testing.T) {
	r, builder := startedRun(t)
	r.setReview(t, builder, "C-1")
	if n := len(r.reviewLaunches()); n != 1 {
		t.Fatalf("reviewers before the pause: %d", n)
	}
	launches, prompts := len(r.launches), len(r.prompts)
	r.hold(t, hm.HoldScopeGoal, testFirstRun, hm.HoldPaused)
	run(r.env, cmdTsr, tsrStatus, "C-2", statusInReview) // owner-side noise must not wake anything either
	for range 3 {
		run(r.env, cmdTick)
	}
	if len(r.launches) != launches || len(r.prompts) != prompts {
		t.Fatalf("held: launches %d (was %d), prompts %d (was %d)", len(r.launches), launches, len(r.prompts), prompts)
	}
	if st, _ := r.runState(t); st != string(RunBuilding) {
		t.Fatalf("held run state %s", st)
	}
	if got := r.childRows(t); got != "ST-1/C-1/reviewing ST-1/C-2/todo ST-1/C-3/todo" {
		t.Fatalf("held children %s", got)
	}

	r.unhold(t, hm.HoldScopeGoal, testFirstRun)
	run(r.env, cmdTick)
	var builders []hm.Launch
	for _, l := range r.launches[launches:] {
		if l.Role == hm.WorkflowLaunchBuilder {
			builders = append(builders, l)
		}
	}
	if len(builders) != 1 || builders[0].Resume != testSID || builders[0].Name != hm.WorkflowBuilderName(testTaskOne) {
		t.Fatalf("builder after the hold: %+v", builders)
	}
	if n := r.resumesCounted(t); n != 0 {
		t.Fatalf("resumes counted: %d", n)
	}
	if n, _ := r.state(t).countSince(testFirstRun, "C-1", CauseReviewerEndedSilently); n != 0 {
		t.Fatalf("the hold's reviewer end counted as silent: %d", n)
	}
	ls := r.reviewLaunches()
	if len(ls) != 2 || ls[1].Name != hm.WorkflowReviewerName("C-1", 1) || ls[1].Resume != "" {
		t.Fatalf("reviewers after the hold: %+v", ls)
	}
	if name, sid := r.reviewer(t, "C-1"); name != ls[1].Name || sid != testReviewSID+"-2" {
		t.Fatalf("recorded reviewer %s %s", name, sid)
	}
	run(r.env, cmdTick) // once only
	if n := len(r.reviewLaunches()); n != 2 {
		t.Fatalf("reviewers after a second tick: %d", n)
	}
}

// A halted factory holds every run the same way; hivemill start (the hold cleared) lets them go on.
func TestAHaltedFactoryHoldsTheRunAndStartRestoresIt(t *testing.T) {
	r, _ := startedRun(t)
	launches := len(r.launches)
	r.hold(t, hm.HoldScopeFactory, hm.HoldScopeFactory, hm.HoldHalted)
	run(r.env, cmdTick)
	run(r.env, cmdTick)
	if len(r.launches) != launches || r.resumesCounted(t) != 0 {
		t.Fatalf("halted: launches %d (was %d)", len(r.launches), launches)
	}
	r.unhold(t, hm.HoldScopeFactory, hm.HoldScopeFactory)
	run(r.env, cmdTick)
	if len(r.launches) != launches+1 || r.launches[launches].Resume != testSID || r.resumesCounted(t) != 0 {
		t.Fatalf("after start: %+v", r.launches[launches:])
	}
}

// A stopped goal (hold stopped, goal cancelled, as hivemill goal stop leaves it) cancels the run; nothing of the
// clone is touched and nobody is started.
func TestAStoppedGoalCancelsTheRun(t *testing.T) {
	r, _ := startedRun(t)
	launches, calls := len(r.launches), len(r.calls)
	r.hold(t, hm.HoldScopeGoal, testFirstRun, hm.HoldStopped)
	if err := r.s.SetGoalStatus(testFirstRun, goalStatusCancelled); err != nil {
		t.Fatal(err)
	}
	run(r.env, cmdTick)
	run(r.env, cmdTick)
	if st, _ := r.runState(t); st != string(RunCancelled) {
		t.Fatalf("run state %s", st)
	}
	if len(r.launches) != launches || len(r.calls) != calls {
		t.Fatalf("after the stop: calls %v", r.calls[calls:])
	}
	var n int
	r.state(t).State.QueryRow("SELECT count(*) FROM incidents WHERE goal_id=? AND cause=?", testFirstRun, string(CauseGoalCancelled)).Scan(&n)
	if n != 1 {
		t.Fatalf("goal-cancelled incidents %d", n)
	}
}

// Keep mode, round 2 interrupted by a pause: the review restarts fresh for round 2, not in the interrupted session.
func TestAHoldRestartsAKeptReviewFresh(t *testing.T) {
	r, builder := startedRun(t)
	r.s.SetCfg(hm.WorkflowReviewerKey, hm.WorkflowReviewerKeep)
	r.setReview(t, builder, "C-1")
	r.finish(t, "C-1", verdictText(verdictChanges, "1. fix it"))
	r.setReview(t, builder, "C-1") // round 2 resumes the round-1 reviewer (keep mode)
	r.hold(t, hm.HoldScopeGoal, testFirstRun, hm.HoldPaused)
	run(r.env, cmdTick)
	r.unhold(t, hm.HoldScopeGoal, testFirstRun)
	run(r.env, cmdTick)
	ls := r.reviewLaunches()
	if len(ls) != 3 || ls[2].Resume != "" || ls[2].Name != hm.WorkflowReviewerName("C-1", 2) ||
		ls[2].PromptFile != r.state(t).reviewerPromptPath(testFirstRun, "C-1", 2) {
		t.Fatalf("reviewers %+v", ls)
	}
}
