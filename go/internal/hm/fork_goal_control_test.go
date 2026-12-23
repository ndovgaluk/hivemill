package hm

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

const (
	forkGoalA     = "G-001"
	forkGoalB     = "G-002"
	forkGoalDone  = "G-003"
	forkProject   = "www"
	forkBranch    = "factory/zz-kept"
	forkPR        = "https://github.com/zz-test/www/pull/7"
	forkPROpen    = "OPEN\n"
	forkDispatch  = "2026-11-27T01:00:00Z"
	forkReasonTxt = "zz-test lunch"
)

// forkWorking files a task in goal with an active run on its own branch.
func forkWorking(t *testing.T, s *SQLite, goal, branch string) string {
	t.Helper()
	id, err := s.AddTask(goal, "zz-test "+branch, "spec", "1. works - cmd:true => exit 0", "todo", "[]", 1)
	if err != nil {
		t.Fatal(err)
	}
	run := Run{Task: id, Goal: goal, Project: forkProject, Repo: "zz-test/www", State: Working, Branch: branch, Dispatched: forkDispatch}
	if err := s.PutRun(&run); err != nil {
		t.Fatal(err)
	}
	if err := s.TaskStatus(id, "in_progress", ""); err != nil {
		t.Fatal(err)
	}
	return id
}

func forkGoalStatus(t *testing.T, s *SQLite, goal string) string {
	t.Helper()
	g, err := s.Goal(goal)
	if err != nil {
		t.Fatal(err)
	}
	return g.Status
}

func forkRunState(t *testing.T, s *SQLite, id string) string {
	t.Helper()
	run, err := s.Run(id)
	if err != nil || run == nil {
		t.Fatalf("run %s: %v", id, err)
	}
	return run.State
}

func TestForkGoalPauseResume(t *testing.T) {
	r, s, _ := plannerRunner(t, "")
	var out bytes.Buffer
	r.Out = &out
	if _, err := s.NewGoal(forkProject, "zz-test other goal", "", "", 2); err != nil {
		t.Fatal(err)
	}
	a := forkWorking(t, s, forkGoalA, forkBranch)
	b := forkWorking(t, s, forkGoalB, "factory/zz-other")
	before := r.retryMark(a)

	if err := r.ForkGoalPause(forkGoalA, forkReasonTxt, ""); err != nil {
		t.Fatalf("pause: %v\n%s", err, out.String())
	}
	if st := forkRunState(t, s, a); st != Cancelled {
		t.Fatalf("this goal's run is %s, want stopped", st)
	}
	if st := forkRunState(t, s, b); st != Working {
		t.Fatalf("the other goal's run is %s, want still working", st)
	}
	if st := forkGoalStatus(t, s, forkGoalA); st != navGoalBlocked {
		t.Fatalf("paused goal is %s", st)
	}
	h, err := s.ForkHold(HoldScopeGoal, forkGoalA)
	if err != nil || h == nil || h.Hold != HoldPaused || h.Reason != forkReasonTxt || h.By != forkOwner || len(h.Stopped.Tasks) != 1 || h.Stopped.Tasks[0] != a {
		t.Fatalf("hold %+v %v", h, err)
	}
	if readyIDs(t, r)[a] {
		t.Fatal("a task of a paused goal is dispatched")
	}
	// refused and changing nothing: a second pause, and setting the goal active by any path
	if err := r.ForkGoalPause(forkGoalA, "", ""); !errors.Is(err, ErrRefused) {
		t.Fatalf("second pause: %v", err)
	}
	if err := s.SetGoalStatus(forkGoalA, navGoalActive); !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), "hivemill goal resume "+forkGoalA) {
		t.Fatalf("set active while paused: %v", err)
	}
	if st := forkGoalStatus(t, s, forkGoalA); st != navGoalBlocked {
		t.Fatalf("after the refusals the goal is %s", st)
	}

	r.Tools.GH = func(string, ...string) (int, string, string) { return 0, forkPROpen, "" }
	if err := r.ForkGoalResume(forkGoalA, "", ""); err != nil {
		t.Fatalf("resume: %v\n%s", err, out.String())
	}
	if st := forkGoalStatus(t, s, forkGoalA); st != navGoalActive {
		t.Fatalf("resumed goal is %s", st)
	}
	if after := r.retryMark(a); after.N != before.N || after.Of != forkDispatch {
		t.Fatalf("retry mark %+v, before %+v: a resume counts no retry", after, before)
	}
	if !readyIDs(t, r)[a] {
		t.Fatal("the resumed task is not ready")
	}
	task, _ := s.Task(a)
	if got := r.workBranch(task); got != forkBranch {
		t.Fatalf("resumed on %s, want the old branch %s", got, forkBranch)
	}
	if h, _ := s.ForkHold(HoldScopeGoal, forkGoalA); h != nil {
		t.Fatalf("hold left after resume: %+v", h)
	}
	if err := r.ForkGoalResume(forkGoalA, "", ""); !errors.Is(err, ErrRefused) {
		t.Fatalf("resume without a hold: %v", err)
	}
}

func TestForkGoalStop(t *testing.T) {
	r, s, _ := plannerRunner(t, "")
	var out bytes.Buffer
	r.Out = &out
	if _, err := s.NewGoal(forkProject, "zz-test other goal", "", "", 2); err != nil {
		t.Fatal(err)
	}
	a := forkWorking(t, s, forkGoalA, forkBranch)
	if err := s.TaskPR(a, forkPR, ""); err != nil {
		t.Fatal(err)
	}
	waiting := refileAdd(t, s, "zz-test waiting", "todo", "[]")
	b := forkWorking(t, s, forkGoalB, "factory/zz-other")
	if err := r.ForkGoalStop(forkGoalA, "", ""); err != nil {
		t.Fatalf("stop: %v\n%s", err, out.String())
	}
	if st := forkGoalStatus(t, s, forkGoalA); st != navGoalCancelled {
		t.Fatalf("stopped goal is %s", st)
	}
	for _, id := range []string{a, waiting} {
		if task, _ := s.Task(id); task.Status != forkTaskCancelled {
			t.Fatalf("%s is %s, want cancelled", id, task.Status)
		}
	}
	if task, _ := s.Task(a); task.PRURL != forkPR || !strings.Contains(out.String(), "open PR left as it is: "+a+" "+forkPR) {
		t.Fatalf("PR %q, output %s", task.PRURL, out.String())
	}
	if st := forkRunState(t, s, b); st != Working {
		t.Fatalf("the other goal's run is %s", st)
	}
	if h, _ := s.ForkHold(HoldScopeGoal, forkGoalA); h == nil || h.Hold != HoldStopped {
		t.Fatalf("the stop keeps its record: %+v", h)
	}
	if err := r.ForkGoalResume(forkGoalA, "", ""); !errors.Is(err, ErrRefused) {
		t.Fatalf("resume of a stopped goal: %v", err)
	}
}

func TestForkGoalControlRefusesClosedGoal(t *testing.T) {
	r, s, _ := plannerRunner(t, "")
	if _, err := s.NewGoal(forkProject, "zz-test other goal", "", "", 2); err != nil {
		t.Fatal(err)
	}
	if _, err := s.NewGoal(forkProject, "zz-test done goal", "", "", 2); err != nil {
		t.Fatal(err)
	}
	if err := s.SetGoalStatus(forkGoalDone, navGoalDone); err != nil {
		t.Fatal(err)
	}
	for name, f := range map[string]func(string, string, string) error{"pause": r.ForkGoalPause, "stop": r.ForkGoalStop} {
		if err := f(forkGoalDone, "", ""); !errors.Is(err, ErrRefused) {
			t.Fatalf("%s of a done goal: %v", name, err)
		}
	}
	if h, _ := s.ForkHold(HoldScopeGoal, forkGoalDone); h != nil || forkGoalStatus(t, s, forkGoalDone) != navGoalDone {
		t.Fatalf("a refusal changed the goal: %+v", h)
	}
}
