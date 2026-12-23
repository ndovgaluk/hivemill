package hm

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// HM-135: one test per runner behaviour the story-run engine's design relies on (docs/workflow-engine.md). If one
// fails after an upstream merge, the engine's design no longer holds: do not work around it here.

const workflowTestOrigin = "https://github.com/zz-test/www.git"

// workflowStory is a story task the way the engine files it: in progress, one proof criterion.
func workflowStory(t *testing.T, s *SQLite) string {
	t.Helper()
	id, err := s.AddTask("G-001", "zz-test story", "spec", "1. DEV-2 child: cmd: true => exit 0", WorkflowTaskStatus, "", 1)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// Assumption 1: AddTask takes status in_progress, and upstream never dispatches such a task.
func TestWorkflowInProgressTaskIsNeverDispatched(t *testing.T) {
	_, s, _ := herdrRunner(t)
	id := workflowStory(t, s)
	got, err := s.Task(id)
	if err != nil || got.Status != WorkflowTaskStatus {
		t.Fatalf("task %+v, %v", got, err)
	}
	todo, err := s.AddTask("G-001", "zz-test todo", "spec", "1. x: cmd: true => exit 0", "todo", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	ready, err := s.ReadyTasks([]string{got.Project})
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 0, len(ready))
	for _, x := range ready {
		ids = append(ids, x.ID)
	}
	if !slices.Contains(ids, todo) || slices.Contains(ids, id) {
		t.Fatalf("ready tasks %v: want %s (todo) and not %s (in progress)", ids, todo, id)
	}
}

// Assumptions 2 and 3: a session started for a task without a run writes its agents row (with the goal) and its
// session row, and no run; the Stop, SessionStart and judge hooks then do nothing for the builder or the reviewer.
func TestWorkflowSessionsWithoutRunAreLeftAlone(t *testing.T) {
	r, s, _ := herdrRunner(t)
	id := workflowStory(t, s)
	builder, reviewer := WorkflowBuilderName(id), WorkflowReviewerName("DEV-2", 1)
	start := func(role, sessRole, name, prompt string) string {
		sid, err := r.ForkStartSession(id, "G-001", "www", Launch{Role: role, SessRole: sessRole, Name: name, Cwd: t.TempDir(),
			Model: "claude-sonnet-5-5", Effort: "medium", PromptFile: r.Env.Home + "/roles/hivemill/" + prompt, Kickoff: "x"})
		if err != nil || sid == "" {
			t.Fatalf("start %s: %q %v", name, sid, err)
		}
		return sid
	}
	bsid := start(WorkflowLaunchBuilder, "", builder, "task.md")
	start(WorkflowLaunchReviewer, WorkflowSessReview, reviewer, "task-judge.md")

	var role, goal, task string
	if err := s.db.QueryRow(`SELECT role, COALESCE(goal_id,''), COALESCE(task_id,'') FROM agents WHERE name=?`, builder).Scan(&role, &goal, &task); err != nil {
		t.Fatal(err)
	}
	if role != WorkflowLaunchBuilder || goal != "G-001" || task != id {
		t.Fatalf("builder agents row: role %q goal %q task %q", role, goal, task)
	}
	sess, err := s.Sessions(id)
	if err != nil {
		t.Fatal(err)
	}
	roles := map[string]string{}
	for _, x := range sess {
		roles[x.Agent] = x.Role
	}
	if roles[builder] != WorkflowLaunchBuilder || roles[reviewer] != WorkflowSessReview {
		t.Fatalf("session rows %v", roles)
	}
	noRun := func(when string) {
		t.Helper()
		if run, err := s.Run(id); err != nil || run != nil {
			t.Fatalf("%s: a run record exists: %+v %v", when, run, err)
		}
	}
	noRun("after the starts")

	var out strings.Builder
	r.Env.Actor = builder
	if err := r.GateHook(strings.NewReader(`{"session_id":"`+bsid+`"}`), &out); err != nil || out.Len() != 0 {
		t.Fatalf("builder Stop hook: %v %q", err, out.String())
	}
	if err := r.SessionHook(strings.NewReader(`{"session_id":"other"}`)); err != nil {
		t.Fatalf("builder SessionStart hook: %v", err)
	}
	r.Env.Actor = reviewer
	if err := r.JudgeHook(strings.NewReader(`{"session_id":"r"}`), &out); err != nil || out.Len() != 0 {
		t.Fatalf("reviewer judge hook: %v %q", err, out.String())
	}
	noRun("after the hooks")
}

// Assumption 4: TaskReview takes over a story task that never had a run, in the clone the engine made, with an open
// PR: the run is gated and its agent is the engine's builder, so a REJECT or a red CI resumes that builder.
func TestWorkflowTaskReviewTakesOverTheStory(t *testing.T) {
	r, s, _ := evalRunner(t, "OPEN", false)
	r.reviewGate = func(run *Run) *GateRecord {
		return &GateRecord{Head: run.Head, Tier: "low", Checks: map[string]string{}}
	}
	r.Tools.Git = func(_ string, args ...string) (int, string, string) {
		switch args[0] {
		case "remote":
			return 0, workflowTestOrigin, ""
		case "rev-parse":
			return 0, reviewHead, ""
		}
		return 0, "", ""
	}
	r.Tools.HC = func(...string) (int, string, string) { return 0, `{"terminals": []}`, "" }
	if _, err := s.db.Exec(`UPDATE tasks SET status=?, acceptance='1. DEV-2 child: cmd: true => exit 0' WHERE id='T-0001'`, WorkflowTaskStatus); err != nil {
		t.Fatal(err)
	}
	task, err := s.Task("T-0001")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(r.Env.Home, "worktrees", task.Goal+"-"+task.ID, ".git"), 0o700); err != nil {
		t.Fatal(err)
	}
	if run, _ := s.Run("T-0001"); run != nil {
		t.Fatalf("precondition: no run, got %+v", run)
	}
	if _, err := r.TaskReview("T-0001", reviewHead); err != nil {
		t.Fatal(err)
	}
	run := mustRun(t, s)
	if run.State != Gated || run.Agent != WorkflowBuilderName("T-0001") || run.Branch != r.ForkWorkBranch(task) || run.Round != 1 {
		t.Fatalf("run %+v", run)
	}
}

// Assumption 5: `hivemill pr create` works for the builder while its task has no run.
func TestWorkflowBuilderOpensThePRWithoutRun(t *testing.T) {
	r, s, calls, _ := prCreateSetup(t, "", false)
	if r.Env.Actor != WorkflowBuilderName("T-0001") {
		t.Fatalf("the fixture's session is %q, the engine's builder %q", r.Env.Actor, WorkflowBuilderName("T-0001"))
	}
	if run, _ := s.Run("T-0001"); run != nil {
		t.Fatalf("precondition: no run, got %+v", run)
	}
	if _, err := r.PR("create", "T-0001: story", goodBody, "/wt"); err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(*calls, func(c []string) bool { return len(c) > 1 && c[0] == "pr" && c[1] == "create" }) {
		t.Fatalf("no gh pr create: %v", *calls)
	}
}

// The small exports: the test-count rule and the build record.
func TestWorkflowExports(t *testing.T) {
	if n := ForkTestsRan("ok\nRan 3 tests in 0.1s\n5 passed\n"); n != 8 {
		t.Errorf("tests ran %d, want 8", n)
	}
	if n := ForkTestsRan("nothing ran"); n != 0 {
		t.Errorf("tests ran %d, want 0", n)
	}
	e := Env{Home: t.TempDir()}
	if got := ForkInstalledBuild(e); got != "" {
		t.Errorf("no build.json: %q", got)
	}
	_ = os.MkdirAll(e.StateDir(), 0o700)
	_ = os.WriteFile(filepath.Join(e.StateDir(), "build.json"), []byte(`{"installed":"abc123"}`), 0o600)
	if got := ForkInstalledBuild(e); got != "abc123" {
		t.Errorf("installed %q", got)
	}
	r, _ := testRunner(t, "")
	dir := filepath.Join(r.Env.UserHome, ".claude", "projects", "p")
	_ = os.MkdirAll(dir, 0o700)
	_ = os.WriteFile(filepath.Join(dir, "sid-1.jsonl"), []byte(`{"type":"assistant","message":{"content":[{"type":"text","text":"verdict"}]}}`+"\n"), 0o600)
	if got := r.ForkLastText("sid-1"); got != "verdict" {
		t.Errorf("last text %q", got)
	}
	if got := r.ForkLastText("missing"); got != "" {
		t.Errorf("missing transcript %q", got)
	}
	for _, k := range []string{WorkflowEngineKey, WorkflowCIKey, WorkflowReviewerKey} {
		if _, ok := ForkSettingOf(k); !ok {
			t.Errorf("setting %s not registered", k)
		}
	}
}
