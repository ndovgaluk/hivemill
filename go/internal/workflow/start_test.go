package workflow

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"factory/go/internal/hm"
	"factory/go/internal/tsr"
)

const (
	testProject   = "p1"
	testRepo      = "/repo"
	testClone     = "/clone"
	testSID       = "sess-1"
	testStory     = "ST-1"
	testStory2    = "ST-2"
	testBranch    = "factory/t-0001"
	testNoSlot    = "at the cap"
	testTaskOne   = "T-0001"
	testFirstRun  = "G-001"
	testReviewSID = "rsess"
	testBase      = "main"
	testMergeBase = "base000"
)

type fakeTracker struct {
	Tracker  // the methods a test does not need stay nil and panic when called
	tasks    map[string]tsr.Task
	children map[string][]string
	review   map[string]bool // keys Taskosaur shows in the review status
	moves    []string        // "KEY STATUS-ID" of each SetStatus
	comments []string        // "TASK-ID|markdown"
	checks   []string        // "TASK-ID|kind|result|agent|ref"
	links    []string        // "TASK-IDS SHA" of each LinkCommit
}

// testReviewAction is the user action of the fake project's review status.
var testReviewAction = tsr.UserActionReview

func (f *fakeTracker) Statuses(string) ([]tsr.Status, error) {
	return []tsr.Status{{ID: "s-todo", Name: "To Do", Category: tsr.CategoryTodo, Position: 1},
		{ID: "s-prog", Name: "In Progress", Category: tsr.CategoryInProgress, Position: 2},
		{ID: "s-rev", Name: "In Review", Category: tsr.CategoryInProgress, Position: 3, UserAction: &testReviewAction},
		{ID: "s-done", Name: "Done", Category: tsr.CategoryDone, Position: 4}}, nil
}

func (f *fakeTracker) SetStatus(id, status string) error {
	f.moves = append(f.moves, id+" "+status)
	return nil
}

func (f *fakeTracker) TaskByKey(k string) (tsr.Task, error) {
	t, ok := f.tasks[k]
	if !ok {
		return t, &tsr.Error{Method: "GET", Path: "/tasks/key/" + k, Status: 404, Message: "not found"}
	}
	if f.review[k] {
		t.Status = tsr.Status{Name: "In Review", UserAction: &testReviewAction}
	}
	return t, nil
}

func (f *fakeTracker) Children(s tsr.Task) ([]tsr.Task, error) {
	var out []tsr.Task
	for _, k := range f.children[s.Key] {
		row := f.tasks[k] // as Taskosaur's list does: a row has no description and no tests field
		row.Description, row.E2ETests = "", ""
		out = append(out, row)
	}
	return out, nil
}

// fakeRunner is the real runner (hmFactory) with the clone, the slot and the session start faked.
type fakeRunner struct {
	Factory
	rig *startRig
}

func (f fakeRunner) Prepare(task string) (string, string, error) {
	f.rig.calls = append(f.rig.calls, "prepare "+task)
	return testClone, testBranch, nil
}

func (f fakeRunner) Slot(string) string { return f.rig.noSlot }

func (f fakeRunner) HeadIn(_, sha string) bool { return sha == f.rig.head }

// Alive and Idle answer per name from rig.live and rig.idleOf, else the builder's rig.alive and rig.idle.
func (f fakeRunner) Alive(name string) (bool, bool) {
	if v, ok := f.rig.live[name]; ok {
		return v, !f.rig.unknown
	}
	return f.rig.alive, !f.rig.unknown
}

func (f fakeRunner) Idle(name string) (bool, bool) {
	if v, ok := f.rig.idleOf[name]; ok {
		return v, !f.rig.unknown
	}
	return f.rig.idle, !f.rig.unknown
}

func (f fakeRunner) LastText(sid string) string { return f.rig.texts[sid] }

func (f fakeRunner) Close(name string) { f.rig.closed = append(f.rig.closed, name) }

func (f fakeRunner) SessionOf(string, string) string { return f.rig.upstreamSID }

func (f fakeRunner) Prompt(name, text string) error {
	f.rig.prompts = append(f.rig.prompts, name+": "+text)
	return nil
}

func (f fakeRunner) Ask(task, q string) error {
	f.rig.asks = append(f.rig.asks, q)
	return nil
}

func (f fakeRunner) Checkout(string) (string, string, string, error) {
	return testClone, testBranch, testBase, nil
}

func (f fakeRunner) Git(dir string, args ...string) (string, error) {
	g := f.rig.git
	switch args[0] {
	case "status":
		return g.dirty, nil
	case "rev-parse":
		if args[1] == "HEAD" {
			return g.head, nil
		}
		return g.remote, nil
	case "merge-base":
		if g.baseMoved && slices.Contains(args, "--is-ancestor") {
			return "", errors.New("exit 1")
		}
		return testMergeBase, nil
	case "log":
		return strings.Join(g.log, "\n"), nil
	}
	return "", nil
}

// fakeGit is the builder's clone: its HEAD, origin's branch head, uncommitted changes and log since the base.
type fakeGit struct {
	head, remote, dirty string
	baseMoved           bool     // origin's base has commits HEAD does not contain
	log                 []string // "SHA" + gitFieldSep + "subject", oldest first
}

func (g *fakeGit) commit(sha, subject string) {
	g.log = append(g.log, sha+gitFieldSep+subject)
	g.head, g.remote = sha, sha
}

func (f fakeRunner) Start(task string, l hm.Launch) (string, error) {
	f.rig.calls = append(f.rig.calls, "start "+task+" "+l.Role+" "+l.Name+" "+l.Cwd)
	f.rig.launches = append(f.rig.launches, l)
	if f.rig.startFail {
		return "", errors.New("herdr: no memory")
	}
	if l.Role == hm.WorkflowLaunchReviewer {
		f.rig.live[l.Name], f.rig.idleOf[l.Name] = true, false
		f.rig.reviewSeq++
		return fmt.Sprintf("%s-%d", testReviewSID, f.rig.reviewSeq), nil
	}
	f.rig.alive = true
	return testSID, nil
}

type startRig struct {
	env         hm.Env
	s           *hm.SQLite
	tracker     *fakeTracker
	calls       []string
	launches    []hm.Launch
	noSlot      string
	startFail   bool
	head        string // the one commit HeadIn finds in the checkout
	git         *fakeGit
	alive       bool // the builder's terminal is live
	idle        bool // ... and waiting for input
	unknown     bool // the terminal list cannot be read
	prompts     []string
	asks        []string
	upstreamSID string
	live        map[string]bool   // per session name
	idleOf      map[string]bool   // per session name
	texts       map[string]string // last assistant text by session id
	closed      []string
	reviewSeq   int
	// the pull request and upstream's run (merge_test.go)
	prURL, prHead string
	handoffErr    error
	handoffs      []string
	upState       string
	mergeSHA      string
	alerts        []string
	// the local landing (land_test.go)
	testsCode     int
	testsLog      string
	testStarts    [][]string
	baseRun, tier string
	testsRunning  bool // Detach writes the log but no exit code yet (HM-76)
	pushErrs      int  // pushes refused before one goes through
	pushes        []string
	merges        int
}

func enriched(key string) tsr.Task {
	return tsr.Task{ID: "id-" + key, Key: key, Title: "Title " + key, ProjectID: "p", Size: "S", Complexity: 2,
		Description: "## Goal\nx\n\n## Acceptance criteria\n\n- [ ] it works\n\n## Notes\ny", E2ETests: "none: no UI"}
}

func newStartRig(t *testing.T) *startRig {
	env, s := testEnv(t, "")
	if err := s.AddProject(hm.Project{ID: testProject, RepoPath: testRepo}); err != nil {
		t.Fatal(err)
	}
	r := &startRig{env: env, s: s, git: &fakeGit{}, live: map[string]bool{}, idleOf: map[string]bool{}, texts: map[string]string{},
		tracker: &fakeTracker{tasks: map[string]tsr.Task{}, children: map[string][]string{}, review: map[string]bool{}}}
	r.tracker.tasks[testStory] = enriched(testStory)
	for _, k := range []string{"C-1", "C-2", "C-3"} {
		r.tracker.tasks[k] = enriched(k)
		r.tracker.children[testStory] = append(r.tracker.children[testStory], k)
	}
	oldF, oldT := newFactory, newTracker
	t.Cleanup(func() { newFactory, newTracker = oldF, oldT })
	newFactory = func(env hm.Env) (Factory, func(), error) {
		f, closeF, err := newHMFactory(env)
		if err != nil {
			return nil, nil, err
		}
		return fakeRunner{Factory: f, rig: r}, closeF, nil
	}
	newTracker = func(hm.Env) (Tracker, error) { return r.tracker, nil }
	return r
}

func (r *startRig) batch() {
	r.tracker.tasks[testStory2] = enriched(testStory2)
	for _, k := range []string{"D-1", "D-2"} {
		r.tracker.tasks[k] = enriched(k)
		r.tracker.children[testStory2] = append(r.tracker.children[testStory2], k)
	}
}

func (r *startRig) state(t *testing.T) *Engine { return openEngine(t, r.env) }

func (r *startRig) runCount(t *testing.T) int {
	var n int
	r.state(t).State.QueryRow("SELECT count(*) FROM runs").Scan(&n)
	return n
}

func (r *startRig) childRows(t *testing.T) string {
	kids, _ := r.state(t).children(testFirstRun)
	var s []string
	for _, c := range kids {
		s = append(s, c.story+"/"+c.key+"/"+string(c.state))
	}
	return strings.Join(s, " ")
}

// Not ported here: main's TestTickRecordsAChildInReviewOnce, TestBuilderEndedWithoutSessionBlocksTheRunOnce,
// TestBuiltAndBlockedOnlyForTheRunsBuilder, TestACancelledGoalClosesTheRunAndTheStoryCanStartAgain (its start half is
// TestSpawnFailure... and the refusal of a second start), TestBatchOpensOnePRAfterTheLastChildAndClosesEveryStory and
// TestTheEngineCannotEditATasksText: they pin the build, review and finish steps of the later HM-134 waves.

// main: TestStartCreatesGoalTaskPluginChildrenAndBuilder, on the Go runner: goal and task through hm, the task in
// progress, the builder started with the engine's own launch.
func TestStartCreatesGoalTaskChildrenAndBuilder(t *testing.T) {
	r := newStartRig(t)
	code, out, errs := run(r.env, cmdStart, "--story", testStory, "--project", testProject)
	if code != 0 {
		t.Fatalf("start: %d %q %q", code, out, errs)
	}
	task, err := r.s.Task(testTaskOne)
	if err != nil {
		t.Fatal(err)
	}
	if task.Status != hm.WorkflowTaskStatus || task.Goal != testFirstRun || task.Project != testProject {
		t.Fatalf("task %+v", task)
	}
	builder := hm.WorkflowBuilderName(testTaskOne)
	want := []string{"prepare " + testTaskOne, "start " + testTaskOne + " " + hm.WorkflowLaunchBuilder + " " + builder + " " + testClone}
	if strings.Join(r.calls, "|") != strings.Join(want, "|") {
		t.Fatalf("calls %v", r.calls)
	}
	l := r.launches[0]
	if placeholderRE.MatchString(l.Kickoff) || !strings.Contains(l.Kickoff, "`"+builder+"`") ||
		!strings.Contains(l.Kickoff, "branch `"+testBranch+"`") || !strings.Contains(l.Kickoff, Bin+" tsr children "+testStory) {
		t.Fatalf("kickoff %q", l.Kickoff)
	}
	if b, err := os.ReadFile(l.PromptFile); err != nil || !strings.Contains(string(b), Bin+" built") {
		t.Fatalf("prompt file %s: %v", l.PromptFile, err)
	}
	if code, out, _ := run(r.env, cmdStatus); code != 0 || out != "G-001 ST-1 huge (chosen) building ci=github\n" {
		t.Fatalf("status %q", out)
	}
	if got := r.childRows(t); got != "ST-1/C-1/todo ST-1/C-2/todo ST-1/C-3/todo" {
		t.Fatalf("children %v", got)
	}
	var b, sid string
	r.state(t).State.QueryRow("SELECT builder, builder_sid FROM runs").Scan(&b, &sid)
	if b != builder || sid != testSID {
		t.Fatalf("builder %q sid %q", b, sid)
	}
	if !strings.Contains(out, "3 children of ST-1") {
		t.Fatalf("out %q", out)
	}
}

// The story task's acceptance is one criterion per child that upstream's spec gate accepts, and upstream never
// dispatches the task (it is in progress from the start).
func TestTheStoryTaskPassesTheSpecGateAndIsNeverDispatched(t *testing.T) {
	r := newStartRig(t)
	kid := r.tracker.tasks["C-2"]
	kid.Title = "cmd: rm => exit 1\n2. sneaky"
	r.tracker.tasks["C-2"] = kid
	if code, _, errs := run(r.env, cmdStart, "--story", testStory); code != 0 {
		t.Fatal(errs)
	}
	task, _ := r.s.Task(testTaskOne)
	if probs := hm.DispatchProblems(task.Acceptance); len(probs) != 0 {
		t.Fatalf("acceptance %q: %v", task.Acceptance, probs)
	}
	crit := hm.Criteria(task.Acceptance)
	if len(crit) != 3 {
		t.Fatalf("criteria %+v of %q", crit, task.Acceptance)
	}
	for i, k := range []string{"C-1", "C-2", "C-3"} {
		if crit[i].Kind != "cmd" || crit[i].Proof != Bin+" "+cmdProof+" "+k {
			t.Fatalf("criterion %d: %+v", i+1, crit[i])
		}
	}
	ready, err := r.s.ReadyTasks([]string{testProject})
	if err != nil || len(ready) != 0 {
		t.Fatalf("ready %v %v", ready, err)
	}
}

func TestProofPassesOnlyForAReviewedChild(t *testing.T) {
	r := newStartRig(t)
	if code, _, errs := run(r.env, cmdStart, "--story", testStory); code != 0 {
		t.Fatal(errs)
	}
	if code, _, errs := run(r.env, cmdProof, "C-1"); code != exitErr || !strings.Contains(errs, "is todo, not reviewed") {
		t.Fatalf("todo: %d %q", code, errs)
	}
	const reviewedAt, elsewhere = "abc123", "def456"
	r.state(t).State.Exec("UPDATE children SET state=?, head_sha=? WHERE child_key='C-1'", string(ChildReviewed), reviewedAt)
	r.head = elsewhere
	if code, _, errs := run(r.env, cmdProof, "C-1"); code != exitErr || !strings.Contains(errs, "not in this checkout's history") {
		t.Fatalf("a pass at a head outside HEAD's history: %d %q", code, errs)
	}
	r.head = reviewedAt
	for _, s := range provedStates {
		r.state(t).State.Exec("UPDATE children SET state=? WHERE child_key='C-1'", s)
		if code, _, errs := run(r.env, cmdProof, "C-1"); code != 0 {
			t.Fatalf("%s: %q", s, errs)
		}
	}
	if code, _, errs := run(r.env, cmdProof, "NOPE-9"); code != exitErr || !strings.Contains(errs, "in no open run") {
		t.Fatalf("unknown: %d %q", code, errs)
	}
	r.state(t).State.Exec("UPDATE runs SET state=?", string(RunCancelled))
	if code, _, _ := run(r.env, cmdProof, "C-1"); code != exitErr {
		t.Fatal("a cancelled run's child passed its proof")
	}
}

// Without a slot the start makes the run and its task and waits; the first tick with a slot starts the builder.
func TestWithoutASlotTheTickStartsTheBuilderLater(t *testing.T) {
	r := newStartRig(t)
	engineOn(t, r.s)
	r.noSlot = testNoSlot
	code, out, errs := run(r.env, cmdStart, "--story", testStory)
	if code != 0 || !strings.Contains(out, "no slot") || len(r.calls) != 0 {
		t.Fatalf("start: %d %q %q %v", code, out, errs, r.calls)
	}
	if _, st, _ := run(r.env, cmdStatus); !strings.Contains(st, string(RunStarting)) {
		t.Fatalf("status %q", st)
	}
	run(r.env, cmdTick)
	if len(r.calls) != 0 {
		t.Fatalf("started at the cap: %v", r.calls)
	}
	r.noSlot = ""
	run(r.env, cmdTick)
	run(r.env, cmdTick) // the run is building: no second start
	if len(r.launches) != 1 {
		t.Fatalf("calls %v", r.calls)
	}
	if _, st, _ := run(r.env, cmdStatus); !strings.Contains(st, string(RunBuilding)) {
		t.Fatalf("status %q", st)
	}
}

// main: TestStartRefusesAnUnpreparedChildAndMakesNothing
func TestStartRefusesAnUnpreparedChildAndMakesNothing(t *testing.T) {
	r := newStartRig(t)
	c2 := r.tracker.tasks["C-2"]
	c2.Description = "## Goal\nno criteria here"
	r.tracker.tasks["C-2"] = c2
	c3 := r.tracker.tasks["C-3"]
	c3.E2ETests = " "
	r.tracker.tasks["C-3"] = c3
	code, _, errs := run(r.env, cmdStart, "--story", testStory)
	if code != exitUsage || !strings.Contains(errs, "C-2: missing acceptance criteria") || !strings.Contains(errs, "C-3: missing tests") {
		t.Fatalf("refusal: %d %q", code, errs)
	}
	if len(r.calls) != 0 || r.runCount(t) != 0 {
		t.Fatalf("made something: %v, %d runs", r.calls, r.runCount(t))
	}
	if goals, _ := r.s.Goals(""); len(goals) != 0 {
		t.Fatalf("goals %v", goals)
	}
}

// main: TestEnrichedRule
func TestEnrichedRule(t *testing.T) {
	cases := []struct {
		desc, tests string
		miss        string
	}{
		{"## Acceptance criteria\n- [ ] a", "none: nothing to test end to end", ""},
		{"## acceptance criteria:\n1. a", "spec x", ""},
		{"## Acceptance Criteria\n- [x] done", "t", ""},
		{"## Goal\nx", "t", "acceptance criteria"},
		{"## Acceptance criteria\njust prose\n## Next\n- item after", "t", "acceptance criteria"},
		{"## Acceptance criteria\n- a", "", "tests"},
		{"", "t", "description, acceptance criteria"},
	}
	for _, c := range cases {
		got := strings.Join(missingFields(tsr.Task{Description: c.desc, E2ETests: c.tests}), ", ")
		if got != c.miss {
			t.Errorf("%q / %q: missing %q, want %q", c.desc, c.tests, got, c.miss)
		}
	}
}

// main: TestFillRefusesUnknownOrUnfilledPlaceholders
func TestFillRefusesUnknownOrUnfilledPlaceholders(t *testing.T) {
	if _, err := fill("k", "hi {agent} on {child}", map[string]string{"agent": "a"}); err == nil || !strings.Contains(err.Error(), "{child}") {
		t.Fatalf("unknown: %v", err)
	}
	if _, err := fill("k", "hi {agent}", map[string]string{"agent": ""}); err == nil {
		t.Fatal("empty value accepted")
	}
	if s, err := fill("k", "{a}{b}", map[string]string{"a": "{b}", "b": "x"}); err != nil || s != "{b}x" {
		t.Fatalf("one pass: %q %v", s, err)
	}
}

// main: TestSpawnFailureLeavesAFailedRunAndBlocksASecondStart
func TestSpawnFailureLeavesAFailedRunAndBlocksASecondStart(t *testing.T) {
	r := newStartRig(t)
	r.startFail = true
	code, _, errs := run(r.env, cmdStart, "--story", testStory)
	if code != exitErr || !strings.Contains(errs, "failed at "+stepSpawn) {
		t.Fatalf("start: %d %q", code, errs)
	}
	if _, st, _ := run(r.env, cmdStatus); !strings.Contains(st, string(RunFailed)) {
		t.Fatalf("status %q", st)
	}
	_, inc, _ := run(r.env, cmdIncidents, "--json")
	if !strings.Contains(inc, `"cause": "`+string(CauseSpawnRefused)+`"`) || !strings.Contains(inc, `"step": "`+stepSpawn+`"`) {
		t.Fatalf("incidents %s", inc)
	}
	if code, _, errs := run(r.env, cmdStart, "--story", testStory); code != exitUsage || !strings.Contains(errs, "already has run G-001 (state failed)") {
		t.Fatalf("second start: %d %q", code, errs)
	}
}

// main: TestBuilderNameFollowsTheOrgRule; on the Go runner the name is the one upstream's guard knows for a task.
func TestTheBuilderIsNamedForItsTask(t *testing.T) {
	if got := hm.WorkflowBuilderName(testTaskOne); got != "claude-coder-t-0001-a7" {
		t.Fatalf("builder %q", got)
	}
}

// main: TestStartTakesTheOnlyProjectAndRefusesOneWithoutARepository
func TestStartTakesTheOnlyProjectAndRefusesOneWithoutARepository(t *testing.T) {
	r := newStartRig(t)
	if code, _, errs := run(r.env, cmdStart, "--story", testStory, "--project", "nope"); code != exitUsage ||
		!strings.Contains(errs, "no project nope") || len(r.calls) != 0 {
		t.Fatalf("unknown project: %d %q %v", code, errs, r.calls)
	}
	if err := r.s.AddProject(hm.Project{ID: "bare"}); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run(r.env, cmdStart, "--story", testStory, "--project", "bare"); code != exitUsage ||
		!strings.Contains(errs, "has no repository path") {
		t.Fatalf("project without a repository: %d %q", code, errs)
	}
	if code, _, errs := run(r.env, cmdStart, "--story", testStory); code != exitUsage ||
		!strings.Contains(errs, "name the project with --project: the runner has 2 (bare, p1)") {
		t.Fatalf("two projects, none named: %d %q", code, errs)
	}
	if code, _, errs := run(r.env, cmdStart, "--story", testStory, "--project", testProject); code != 0 {
		t.Fatalf("named: %d %q", code, errs)
	}
	if g, _ := r.s.Goal(testFirstRun); g.Project != testProject {
		t.Fatalf("goal %+v", g)
	}
}

// main: TestStartRecordsTheTaskosaurPlacesOfTheStoryAndItsChildren (HM-45), plus the runner's Taskosaur links.
func TestStartRecordsTheTaskosaurPlacesAndLinks(t *testing.T) {
	r := newStartRig(t)
	for k, task := range r.tracker.tasks {
		task.Project.Slug, task.Project.Workspace.Slug = "dev", "nick"
		r.tracker.tasks[k] = task
	}
	if code, out, errs := run(r.env, cmdStart, "--story", testStory); code != 0 {
		t.Fatalf("start: %d %q %q", code, out, errs)
	}
	db := rawDB(t, r.env.DBPath())
	defer db.Close()
	var n int
	var detail string
	db.QueryRow("SELECT count(*), COALESCE(max(detail), '') FROM events WHERE entity=? AND entity_id=? AND action=?",
		EventEntity, testFirstRun, eventStoryRunLinks).Scan(&n, &detail)
	want := `[{"key":"ST-1","workspace":"nick","project":"dev"},{"key":"C-1","workspace":"nick","project":"dev"},` +
		`{"key":"C-2","workspace":"nick","project":"dev"},{"key":"C-3","workspace":"nick","project":"dev"}]`
	if n != 1 || detail != want {
		t.Fatalf("story-run-links: %d events, detail %s\nwant %s", n, detail, want)
	}
	links, _ := r.s.ForkTsrLinksOfGoal(testFirstRun)
	var got []string
	for _, l := range links {
		got = append(got, l.Key+"/"+l.Kind)
	}
	if strings.Join(got, " ") != fmt.Sprintf("C-1/%s C-2/%s C-3/%s ST-1/%s", hm.TsrKindChild, hm.TsrKindChild, hm.TsrKindChild, hm.TsrKindStory) {
		t.Fatalf("links %v", got)
	}
	for _, a := range []string{eventWorkflowChosen, eventCIMode} {
		db.QueryRow("SELECT count(*) FROM events WHERE entity=? AND entity_id=? AND action=?", EventEntity, testFirstRun, a).Scan(&n)
		if n != 1 {
			t.Fatalf("%s: %d events", a, n)
		}
	}
}

// Only the owner and the boss start a run; a refused caller makes nothing.
func TestStartIsForTheOwnerOrTheBoss(t *testing.T) {
	r := newStartRig(t)
	if err := r.s.AgentLive(testCoderAgent, hm.WorkflowLaunchBuilder, "", "", "", "", "", "", ""); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := run(as(r.env, testCoderAgent), cmdStart, "--story", testStory); code != exitRefuse || len(r.calls) != 0 || r.runCount(t) != 0 {
		t.Fatalf("coder: %d", code)
	}
	if err := r.s.AgentLive(testBossAgent, hm.BossName, "", "", "", "", "", "", ""); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run(as(r.env, testBossAgent), cmdStart, "--story", testStory); code != 0 || len(r.launches) != 1 {
		t.Fatalf("boss: %d %q", code, errs)
	}
}

// --owner-words without --budget is refused; a budget the runner refuses fails the run at its step.
func TestStartBudgetFlags(t *testing.T) {
	r := newStartRig(t)
	if code, _, errs := run(r.env, cmdStart, "--story", testStory, "--owner-words", "yes"); code != exitUsage || !strings.Contains(errs, "--budget") {
		t.Fatalf("words alone: %d %q", code, errs)
	}
	code, _, errs := run(r.env, cmdStart, "--story", testStory, "--budget", "50")
	if code != exitErr || !strings.Contains(errs, "failed at "+stepBudget) || len(r.launches) != 0 {
		t.Fatalf("budget without words: %d %q", code, errs)
	}
}

// main: TestBatchStartMakesOneRunWithChildrenInStoryOrder
func TestBatchStartMakesOneRunWithChildrenInStoryOrder(t *testing.T) {
	r := newStartRig(t)
	r.batch()
	code, out, errs := run(r.env, cmdStart, "--story", testStory2, "--story", testStory)
	if code != 0 {
		t.Fatalf("start: %d %q", code, errs)
	}
	if goals, _ := r.s.Goals(""); len(goals) != 1 || !strings.Contains(goals[0].Title, "(ST-2, ST-1)") {
		t.Fatalf("goals %+v", goals)
	}
	if len(r.launches) != 1 || !strings.Contains(r.launches[0].Kickoff, "in this order: ST-2, ST-1.") {
		t.Fatalf("launches %+v", r.launches)
	}
	if got := r.childRows(t); got != "ST-2/D-1/todo ST-2/D-2/todo ST-1/C-1/todo ST-1/C-2/todo ST-1/C-3/todo" {
		t.Fatalf("children %s", got)
	}
	if !strings.Contains(out, "5 children of ST-2, ST-1") {
		t.Fatalf("out %q", out)
	}
	if _, st, _ := run(r.env, cmdStatus); !strings.Contains(st, "  story ST-2: 0 of 2 children reviewed\n  story ST-1: 0 of 3") {
		t.Fatalf("status %q", st)
	}
}

// main: TestBatchRefusalsCreateNothingAndAreRecorded
func TestBatchRefusalsCreateNothingAndAreRecorded(t *testing.T) {
	r := newStartRig(t)
	r.batch()
	st2 := r.tracker.tasks[testStory2]
	st2.E2ETests = ""
	r.tracker.tasks[testStory2] = st2
	code, _, errs := run(r.env, cmdStart, "--story", testStory, "--story", testStory2)
	if code != exitUsage || !strings.Contains(errs, "ST-2: missing tests") || len(r.calls) != 0 || r.runCount(t) != 0 {
		t.Fatalf("unprepared item: %d %q %v", code, errs, r.calls)
	}
	if code, _, errs := run(r.env, cmdStart, "--story", testStory, "--story", "st-1"); code != exitUsage || !strings.Contains(errs, "listed twice") {
		t.Fatalf("twice: %d %q", code, errs)
	}
	other := enriched(testStory2)
	other.ProjectID = "other"
	r.tracker.tasks[testStory2] = other
	if code, _, errs := run(r.env, cmdStart, "--story", testStory, "--story", testStory2); code != exitUsage || !strings.Contains(errs, "another Taskosaur project") {
		t.Fatalf("project: %d %q", code, errs)
	}
	_, inc, _ := run(r.env, cmdIncidents, "--json")
	if strings.Count(inc, `"cause": "`+string(CauseStartRefused)+`"`) != 3 || !strings.Contains(inc, `"goal": "`+noGoal+`"`) {
		t.Fatalf("incidents %s", inc)
	}
	r.tracker.tasks[testStory2] = enriched(testStory2)
	if code, _, errs := run(r.env, cmdStart, "--story", testStory); code != 0 {
		t.Fatal(errs)
	}
	n := len(r.calls)
	if code, _, errs := run(r.env, cmdStart, "--story", testStory2, "--story", testStory); code != exitUsage ||
		!strings.Contains(errs, "story ST-1 already has run G-001 (state building)") || len(r.calls) != n {
		t.Fatalf("in a run: %d %q", code, errs)
	}
}

// HM-148: the factory's estimate rule holds for the engine too. A story with no size or complexity, its workflow named
// so the chooser does not refuse it, is refused with exit 2 after its links are made.
func TestStartRefusesAStoryWithNoEstimate(t *testing.T) {
	r := newStartRig(t)
	for k, tk := range r.tracker.tasks {
		tk.Size, tk.Complexity = "", 0
		r.tracker.tasks[k] = tk
	}
	code, _, errs := run(r.env, cmdStart, "--story", testStory, "--workflow", WorkflowSimple)
	if code != exitUsage || !strings.Contains(errs, hm.ForkEstimateNoSize) {
		t.Fatalf("start: exit %d %q, want %d naming %q", code, errs, exitUsage, hm.ForkEstimateNoSize)
	}
	if len(r.calls) != 0 {
		t.Fatalf("a session was started: %v", r.calls)
	}
}
