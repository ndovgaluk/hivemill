package workflow

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"factory/go/internal/hm"
)

const (
	stubOrigin   = "https://example.com/zz-test/www.git"
	stubSignedIn = `{"loggedIn":true,"authMethod":"claude.ai"}`
	stubCore     = `{"core":{"name":"core-a"}}`
	stubScreen   = "Welcome to Claude Code"
	hcAgent      = "claude-code"
	hcLive       = "live"
	hcIdle       = "idle"
)

// stubTools are the runner's tools for a temp home: git makes an empty clone, hc starts every terminal live and idle.
func stubTools(t *testing.T) hm.Tools {
	var terms []hm.Terminal
	flag := func(args []string, name string) string {
		for i := 0; i+1 < len(args); i++ {
			if args[i] == name {
				return args[i+1]
			}
		}
		return ""
	}
	hc := func(args ...string) (int, string, string) {
		switch {
		case args[0] == "exec" && strings.HasSuffix(args[len(args)-1], "claude auth status"):
			return 0, stubSignedIn, ""
		case args[0] == "run":
			terms = append(terms, hm.Terminal{Name: flag(args, "--name"), State: hcLive, Agent: hcAgent, Status: hcIdle})
		case args[0] == "ls":
			b, _ := json.Marshal(map[string]any{"terminals": terms})
			return 0, string(b), ""
		case args[0] == "server":
			return 0, stubCore, ""
		case args[0] == "read":
			return 0, stubScreen, ""
		}
		return 0, "", ""
	}
	return hm.Tools{
		Git: func(dir string, args ...string) (int, string, string) {
			switch {
			case slices.Contains(args, "get-url"):
				return 0, stubOrigin, ""
			case args[0] == "clone":
				if err := os.MkdirAll(filepath.Join(args[len(args)-1], ".git"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			return 0, "", ""
		},
		GH:      func(string, ...string) (int, string, string) { return 1, "", "offline" },
		HC:      hc,
		HCCheck: hc,
		Sh:      func(string, time.Duration, []string, ...string) (int, string) { return 0, "" },
	}
}

// The real hm adapter with stubbed tools: start reaches building with the builder's agents row and session row, and
// upstream has no run row for the task.
func TestStartWithTheRealRunnerReachesBuilding(t *testing.T) {
	r := newStartRig(t)
	realRunner(t, r, stubTools(t))
	if code, out, errs := run(r.env, cmdStart, "--story", testStory, "--project", "www"); code != 0 {
		t.Fatalf("start: %d %q %q", code, out, errs)
	}
	if _, st, _ := run(r.env, cmdStatus); !strings.Contains(st, string(RunBuilding)) {
		t.Fatalf("status %q", st)
	}
	builder := hm.WorkflowBuilderName(testTaskOne)
	db := rawDB(t, r.env.DBPath())
	defer db.Close()
	var role, task string
	if err := db.QueryRow("SELECT role, COALESCE(task_id, '') FROM agents WHERE name=?", builder).Scan(&role, &task); err != nil ||
		role != hm.WorkflowLaunchBuilder || task != testTaskOne {
		t.Fatalf("agents row: %q %q %v", role, task, err)
	}
	if sess, err := r.s.Sessions(testTaskOne); err != nil || len(sess) != 1 {
		t.Fatalf("sessions %v %v", sess, err)
	}
	var runs int
	if err := db.QueryRow("SELECT count(*) FROM hm_runs WHERE task=?", testTaskOne).Scan(&runs); err != nil || runs != 0 {
		t.Fatalf("upstream run rows: %d %v", runs, err)
	}
}

// realRunner makes the rig use the real hm adapter over tools, in a temp home with a project "www", a fresh usage
// reading and a trusted home folder.
func realRunner(t *testing.T, r *startRig, tools hm.Tools) {
	t.Helper()
	repo := t.TempDir()
	if err := r.s.AddProject(hm.Project{ID: "www", RepoPath: repo, GHRepo: "zz-test/www"}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(r.env.UserHome, ".claude.json"),
		[]byte(`{"projects":{`+strings.TrimSpace(mustJSON(r.env.Home))+`:{"hasTrustDialogAccepted":true}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	usage := filepath.Join(r.env.UserHome, ".claude")
	if err := os.MkdirAll(usage, 0o700); err != nil {
		t.Fatal(err)
	}
	reading := `{"five_hour_pct": "10", "seven_day_pct": "12", "updated_at": ` + strconv.FormatInt(time.Now().Unix(), 10) + `}`
	if err := os.WriteFile(filepath.Join(usage, "usage-limits.json"), []byte(reading), 0o600); err != nil {
		t.Fatal(err)
	}
	oldR := newRunner
	t.Cleanup(func() { newRunner = oldR })
	newRunner = func(env hm.Env) (*hm.Runner, error) {
		x, err := oldR(env)
		if err != nil {
			return nil, err
		}
		x.Tools, x.ReadyWait, x.Poll = tools, 20*time.Millisecond, time.Millisecond
		return x, nil
	}
	newFactory = newHMFactory // the real adapter, not the rig's fake
}

// The real hm adapter: a reviewed story with an open pull request is handed off and reaches upstream's gated state with
// the builder as the run's agent; after the merge is recorded the engine run is done and the task done.
func TestARealHandoffReachesTheGateAndTheMergeFinishesTheRun(t *testing.T) {
	r := newStartRig(t)
	tools := stubTools(t)
	git := tools.Git
	tools.Git = func(dir string, args ...string) (int, string, string) {
		switch args[0] {
		case "rev-parse":
			return 0, testPRHead, ""
		case "log":
			return 0, testPRHead + gitFieldSep + "feat: work (C-1)", ""
		}
		return git(dir, args...)
	}
	var view string
	tools.GH = func(_ string, args ...string) (int, string, string) {
		switch {
		case args[0] == "pr" && args[1] == "list":
			return 0, testPR, ""
		case args[0] == "pr" && args[1] == "view":
			return 0, view, ""
		}
		return 1, "", "offline"
	}
	realRunner(t, r, tools)
	real := newRunner
	newRunner = func(env hm.Env) (*hm.Runner, error) {
		x, err := real(env)
		if err == nil { // the gate's checks of the code itself need a real clone: hm's TaskReview tests stub it the same way
			x.ForkReviewGate(func(run *hm.Run) *hm.GateRecord {
				return &hm.GateRecord{Head: run.Head, Tier: "low", Checks: map[string]string{}}
			})
		}
		return x, err
	}
	engineOn(t, r.s)
	if code, out, errs := run(r.env, cmdStart, "--story", testStory, "--project", "www"); code != 0 {
		t.Fatalf("start: %d %q %q", code, out, errs)
	}
	e := r.state(t)
	runs, _ := e.Runs(testFirstRun)
	kids, _ := e.children(testFirstRun)
	ss, err := e.stories(runs[0], kids)
	if err != nil {
		t.Fatal(err)
	}
	view = mustJSON(map[string]any{"number": 7, "state": "OPEN", "headRefOid": testPRHead, "url": testPR,
		"headRefName": testBranch, "baseRefName": testBase, "mergeable": "MERGEABLE", "title": testTaskOne + ": x",
		"body": prBody(runs[0], ss, map[string]string{})})
	if _, err := e.State.Exec("UPDATE children SET state=?, base_sha=?, head_sha=?", string(ChildReviewed), testMergeBase, testPRHead); err != nil {
		t.Fatal(err)
	}
	if err := e.setRunState(testFirstRun, RunBuilt); err != nil {
		t.Fatal(err)
	}
	run(r.env, cmdTick) // the open-pr prompt
	if code, out, errs := run(r.env, cmdTick); code != 0 {
		t.Fatalf("tick: %d %q %q", code, out, errs)
	}
	up, err := r.s.Run(testTaskOne)
	if err != nil || up == nil || up.State != hm.Gated || up.Agent != hm.WorkflowBuilderName(testTaskOne) {
		_, inc, _ := run(r.env, cmdIncidents, "--json")
		t.Fatalf("upstream run %+v %v; incidents %s", up, err, inc)
	}
	up.State, up.MergeSHA = hm.Merged, testMerge
	if err := r.s.PutRun(up); err != nil {
		t.Fatal(err)
	}
	if err := r.s.TaskStatus(testTaskOne, "done", ""); err != nil {
		t.Fatal(err)
	}
	if err := r.s.Event("hivemill", taskEntity, testTaskOne, eventMerged, "@fedcba98 by=hivemill"); err != nil {
		t.Fatal(err)
	}
	run(r.env, cmdTick)
	if st, _ := r.runState(t); st != string(RunDone) {
		_, inc, _ := run(r.env, cmdIncidents, "--json")
		t.Fatalf("state %s; incidents %s", st, inc)
	}
	if task, err := r.s.Task(testTaskOne); err != nil || task.Status != "done" {
		t.Fatalf("task %+v %v", task, err)
	}
}
