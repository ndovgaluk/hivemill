package hm

import (
	"bytes"
	"slices"
	"testing"
)

// forkEngineSession files a story task of goal in the engine's status, with no run, and a live agents row for name.
func forkEngineSession(t *testing.T, s *SQLite, goal string, name func(task string) string) (task, agent string) {
	t.Helper()
	id, err := s.AddTask(goal, "zz-test story", "spec", "1. works - cmd:true => exit 0", "todo", "[]", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.TaskStatus(id, WorkflowTaskStatus, ""); err != nil {
		t.Fatal(err)
	}
	agent = name(id)
	if err := s.AgentLive(agent, WorkflowLaunchBuilder, id, goal, "", "", "sid-"+id, "", ""); err != nil {
		t.Fatal(err)
	}
	return id, agent
}

func forkAgentStatus(t *testing.T, s *SQLite, name string) string {
	t.Helper()
	var st string
	if err := s.db.QueryRow("SELECT status FROM agents WHERE name=?", name).Scan(&st); err != nil {
		t.Fatal(err)
	}
	return st
}

const forkAgentLive = "live"

// HM-143: a goal pause closes the story-run engine's builder and reviewers of that goal only; the halt closes them in
// every goal. A session not named as the engine's is left to upstream.
func TestForkPauseAndHaltCloseTheEnginesSessions(t *testing.T) {
	r, s, _ := plannerRunner(t, "")
	var out bytes.Buffer
	r.Out = &out
	if _, err := s.NewGoal(forkProject, "zz-test other goal", "", "", 2); err != nil {
		t.Fatal(err)
	}
	_, builder := forkEngineSession(t, s, forkGoalA, WorkflowBuilderName)
	_, reviewer := forkEngineSession(t, s, forkGoalA, func(task string) string { return WorkflowReviewerName(task, 2) })
	_, other := forkEngineSession(t, s, forkGoalA, func(task string) string { return "coder-t-" + task })
	_, elsewhere := forkEngineSession(t, s, forkGoalB, WorkflowBuilderName)

	if err := r.ForkGoalPause(forkGoalA, forkReasonTxt, ""); err != nil {
		t.Fatalf("pause: %v\n%s", err, out.String())
	}
	for name, want := range map[string]bool{builder: false, reviewer: false, other: true, elsewhere: true} {
		if live := forkAgentStatus(t, s, name) == forkAgentLive; live != want {
			t.Fatalf("after the pause %s live=%v, want %v\n%s", name, live, want, out.String())
		}
	}
	if err := r.ForkHalt(forkReasonTxt, ""); err != nil {
		t.Fatalf("halt: %v\n%s", err, out.String())
	}
	if forkAgentStatus(t, s, elsewhere) == forkAgentLive || forkAgentStatus(t, s, other) != forkAgentLive {
		t.Fatalf("after the halt: %s %s, %s %s", elsewhere, forkAgentStatus(t, s, elsewhere), other, forkAgentStatus(t, s, other))
	}
	if got := r.ForkCloseWorkflowSessions(""); !slices.Equal(got, nil) {
		t.Fatalf("closed again: %v", got)
	}
}
