package workflow

import (
	"path/filepath"
	"strings"
	"testing"

	"factory/go/internal/hm"
)

// Not ported here: hm35_test's TestCaseBAFixAfterLaterChildren and TestDeliveriesOfNewWorkAreNotLimited need a review
// result (wave 6, HM-140); TestLinkingNeedsNoWorktree, TestReviewEffectsHappenOnceAfterAFailure and
// TestATaskClosedWithoutAMergeIsReportedOnce pin the finish steps (HM-141 to HM-143). TestTickIsForTheOwnerOnly is in
// workflow_test.go.

// startedRun is a run in building with its builder live and its agents row (launch role task); the engine is on.
func startedRun(t *testing.T) (*startRig, hm.Env) {
	r := newStartRig(t)
	engineOn(t, r.s)
	if code, _, errs := run(r.env, cmdStart, "--story", testStory); code != 0 {
		t.Fatal(errs)
	}
	builder := hm.WorkflowBuilderName(testTaskOne)
	if err := r.s.AgentLive(builder, hm.WorkflowLaunchBuilder, testTaskOne, testFirstRun, "", "", testSID, "", ""); err != nil {
		t.Fatal(err)
	}
	return r, as(r.env, builder)
}

func (r *startRig) runState(t *testing.T) (state, sid string) {
	r.state(t).State.QueryRow("SELECT state, COALESCE(builder_sid, '') FROM runs").Scan(&state, &sid)
	return
}

// main hm35: TestCaseABuilderAheadOfTheTick. Child 1 is set In Review, child 2 is built and pushed before the tick
// looks: child 1 keeps only its own commits.
func TestCaseABuilderAheadOfTheTick(t *testing.T) {
	r, builder := startedRun(t)
	r.git.commit("c1a", "feat: one (C-1)")
	if code, out, errs := run(builder, cmdTsr, tsrStatus, "C-1", statusInReview); code != 0 || !strings.Contains(out, "C-1 -> In Review") {
		t.Fatalf("in_review: %d %q %q", code, out, errs)
	}
	r.tracker.review["C-1"] = true
	r.git.commit("c2a", "feat: two (C-2)")
	run(r.env, cmdTick)
	if got := r.childRows(t); got != "ST-1/C-1/reviewing ST-1/C-2/todo ST-1/C-3/todo" { // in review, then its reviewer starts
		t.Fatalf("children %s", got)
	}
	cs, _ := r.state(t).commitsOf(testFirstRun, "C-1", 0)
	if len(cs) != 1 || cs[0].sha != "c1a" {
		t.Fatalf("C-1 commits %+v", cs)
	}
	var base, head string
	r.state(t).State.QueryRow("SELECT base_sha, head_sha FROM children WHERE child_key='C-1'").Scan(&base, &head)
	if base != testMergeBase || head != "c1a" {
		t.Fatalf("range %s..%s", base, head)
	}
}

// main hm35: TestBuilderInReviewRefusalsChangeNothing
func TestBuilderInReviewRefusalsChangeNothing(t *testing.T) {
	r, builder := startedRun(t)
	cases := []struct {
		set  func()
		want string
	}{
		{func() { r.git.commit("c1a", "feat: one (C-1)"); r.git.dirty = " M x.go" }, "uncommitted changes"},
		{func() { r.git.dirty, r.git.remote = "", "old" }, "commit and push first"},
		{func() { r.git.log, r.git.remote = []string{"c9" + gitFieldSep + "feat: other (C-12)"}, r.git.head }, "no commit names C-1"},
	}
	for _, c := range cases {
		c.set()
		if code, _, errs := run(builder, cmdTsr, tsrStatus, "C-1", statusInReview); code != exitUsage || !strings.Contains(errs, c.want) {
			t.Fatalf("%s: %d %q", c.want, code, errs)
		}
	}
	if cs, _ := r.state(t).commitsOf(testFirstRun, "C-1", 0); len(cs) != 0 || len(r.tracker.moves) != 0 {
		t.Fatalf("stored %v, moved %v", cs, r.tracker.moves)
	}
}

// tsr status: the run's builder may; a reviewer, a foreign key and the owner may not (through the binary's entry).
func TestTsrStatusIsForTheRunsBuilderOnly(t *testing.T) {
	r, builder := startedRun(t)
	reviewer := hm.WorkflowReviewerName("C-1", 1)
	r.s.AgentLive(reviewer, hm.WorkflowLaunchReviewer, testTaskOne, testFirstRun, "", "", "", "", "")
	r.state(t).State.Exec("UPDATE children SET reviewer=? WHERE child_key='C-1'", reviewer)
	cases := []struct {
		env       hm.Env
		key, want string
	}{
		{as(r.env, reviewer), "C-1", "allowed"},
		{builder, "HM-77", "HM-77 is not part of your story run"},
		{r.env, "C-1", "for the builder of a story run"},
		{as(r.env, testCoderAgent), "C-1", "not part of a story run"},
	}
	for _, c := range cases {
		if code, _, errs := run(c.env, cmdTsr, tsrStatus, c.key, statusInProgress); code != exitRefuse || !strings.Contains(errs, c.want) {
			t.Fatalf("%q on %s: %d %q", c.env.Actor, c.key, code, errs)
		}
	}
	if len(r.tracker.moves) != 0 {
		t.Fatalf("a refused status reached Taskosaur: %v", r.tracker.moves)
	}
	if code, _, errs := run(builder, cmdTsr, tsrStatus, "C-1", statusInProgress); code != 0 || len(r.tracker.moves) != 1 {
		t.Fatalf("builder: %d %q %v", code, errs, r.tracker.moves)
	}
}

// An unreadable terminal list changes nothing and counts nothing.
func TestAnUnreadableTerminalListChangesNothing(t *testing.T) {
	r, _ := startedRun(t)
	r.alive, r.unknown = false, true
	for i := 0; i < MaxBuilderResumes+2; i++ {
		run(r.env, cmdTick)
	}
	if st, _ := r.runState(t); st != string(RunBuilding) || len(r.launches) != 1 || len(r.asks) != 0 {
		t.Fatalf("state %s, launches %d, asks %v", st, len(r.launches), r.asks)
	}
	if n, _ := r.state(t).countSince(testFirstRun, "", CauseBuilderResumed); n != 0 {
		t.Fatalf("resumes counted: %d", n)
	}
}

// An ended builder is resumed in its own session (MaxBuilderResumes times); the next end blocks the run with one ask.
func TestAnEndedBuilderIsResumedThenTheRunBlocks(t *testing.T) {
	r, _ := startedRun(t)
	for i := 1; i <= MaxBuilderResumes; i++ {
		r.alive = false
		run(r.env, cmdTick)
		l := r.launches[len(r.launches)-1]
		if len(r.launches) != i+1 || l.Resume != testSID || l.Role != hm.WorkflowLaunchBuilder ||
			!strings.Contains(l.Kickoff, "resume "+itoa(int64(i))+" of 3") {
			t.Fatalf("resume %d: %+v", i, l)
		}
	}
	r.alive = false
	run(r.env, cmdTick)
	run(r.env, cmdTick)
	if st, _ := r.runState(t); st != string(RunBlocked) || len(r.launches) != MaxBuilderResumes+1 || len(r.asks) != 1 {
		t.Fatalf("state %s, launches %d, asks %v", st, len(r.launches), r.asks)
	}
	if !strings.Contains(r.asks[0], Bin+" "+cmdResume+" --goal "+testFirstRun) {
		t.Fatalf("ask %q", r.asks[0])
	}
}

// A builder started but not recorded (the engine stopped in between) is resumed with the id upstream recorded.
func TestAnUnrecordedSessionIdIsRecoveredFromUpstream(t *testing.T) {
	r, _ := startedRun(t)
	r.state(t).State.Exec("UPDATE runs SET builder_sid=NULL")
	r.upstreamSID, r.alive = "sess-upstream", false
	run(r.env, cmdTick)
	if l := r.launches[len(r.launches)-1]; l.Resume != "sess-upstream" {
		t.Fatalf("resume %+v", l)
	}
	if _, sid := r.runState(t); sid != testSID {
		t.Fatalf("stored sid %q", sid)
	}
}

// main hm35: TestASpawnRefusalIsRetried. A refused resume is tried again; only MaxSpawnRetries in a row stop the run.
func TestASpawnRefusalIsRetried(t *testing.T) {
	r, _ := startedRun(t)
	r.alive, r.startFail = false, true
	for i := 1; i < MaxSpawnRetries; i++ {
		run(r.env, cmdTick)
		if st, _ := r.runState(t); st != string(RunBuilding) {
			t.Fatalf("refusal %d: %s", i, st)
		}
	}
	run(r.env, cmdTick)
	if st, _ := r.runState(t); st != string(RunBlocked) || len(r.asks) != 1 {
		t.Fatalf("state %s asks %v", st, r.asks)
	}
}

// A queued prompt waits while its session is busy and is typed once when it is idle.
func TestAPromptIsHeldWhileTheSessionIsBusy(t *testing.T) {
	r, _ := startedRun(t)
	e := r.state(t)
	builder := hm.WorkflowBuilderName(testTaskOne)
	if err := e.addPending(testFirstRun, "C-1", pendingPrompt, pendingPayload{To: builder, Text: "fix C-1"}); err != nil {
		t.Fatal(err)
	}
	r.alive = true
	run(r.env, cmdTick)
	if len(r.prompts) != 0 {
		t.Fatalf("typed while busy: %v", r.prompts)
	}
	r.idle = true
	run(r.env, cmdTick)
	run(r.env, cmdTick)
	if len(r.prompts) != 1 || r.prompts[0] != builder+": fix C-1" {
		t.Fatalf("prompts %v", r.prompts)
	}
}

// A version-2 database's queued mails become a prompt (to a session) and an ask (to the boss).
func TestVersion2MailRowsBecomePromptAndAsk(t *testing.T) {
	env, _ := testEnv(t, "")
	path := StatePath(env.StateDir())
	writeV2(t, path)
	d := rawDB(t, path)
	for _, to := range []string{hm.BossName, "claude-coder-t-0001-a7"} {
		if _, err := d.Exec("INSERT INTO pending(goal_id, action, payload, created) VALUES('G-001', ?, ?, 'x')", pendingMailV2,
			mustJSON(pendingPayload{To: to, Text: "x"})); err != nil {
			t.Fatal(err)
		}
	}
	d.Close()
	st, err := OpenState(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	rows, _ := st.Query("SELECT action FROM pending ORDER BY id")
	var got []string
	for rows.Next() {
		var a string
		rows.Scan(&a)
		got = append(got, a)
	}
	rows.Close()
	if strings.Join(got, " ") != pendingAsk+" "+pendingPrompt {
		t.Fatalf("actions %v", got)
	}
}

// main: TestBuiltAndBlockedOnlyForTheRunsBuilder
func TestBuiltAndBlockedOnlyForTheRunsBuilder(t *testing.T) {
	r, builder := startedRun(t)
	for _, env := range []hm.Env{r.env, as(r.env, testCoderAgent)} {
		if code, _, _ := run(env, cmdBuilt); code != exitRefuse {
			t.Fatalf("%q built: %d", env.Actor, code)
		}
	}
	if code, out, errs := run(builder, cmdBlocked, "C-2", "--reason", "the spec contradicts the code"); code != 0 ||
		!strings.Contains(out, "blocked on C-2") {
		t.Fatalf("blocked: %d %q %q", code, out, errs)
	}
	if st, _ := r.runState(t); st != string(RunBlocked) || len(r.asks) != 1 || !strings.Contains(r.asks[0], "the spec contradicts") {
		t.Fatalf("state %s asks %v", st, r.asks)
	}
	if code, _, errs := run(r.env, cmdResume, "--goal", testFirstRun); code != 0 {
		t.Fatalf("resume: %d %q", code, errs)
	}
	if got := r.childRows(t); !strings.Contains(got, "C-2/todo") {
		t.Fatalf("children %s", got)
	}
	if code, out, _ := run(builder, cmdBuilt); code != 0 || !strings.Contains(out, "built") {
		t.Fatalf("built: %d %q", code, out)
	}
	if code, _, errs := run(r.env, cmdResume, "--goal", testFirstRun); code != exitUsage || !strings.Contains(errs, "not blocked") {
		t.Fatalf("resume a built run: %d %q", code, errs)
	}
}

// --fresh-builder starts a new session (no Resume) under the same name, told what is built.
func TestResumeWithAFreshBuilder(t *testing.T) {
	r, builder := startedRun(t)
	run(builder, cmdBlocked, "C-1", "--reason", "x")
	if code, _, _ := run(r.env, cmdResume, "--goal", testFirstRun, "--fresh-builder"); code != exitErr {
		t.Fatalf("fresh while live: %d", code)
	}
	r.alive = false
	run(r.env, cmdResume, "--goal", testFirstRun) // the first try was refused before anything changed; block again
	run(builder, cmdBlocked, "C-1", "--reason", "x")
	if code, _, errs := run(r.env, cmdResume, "--goal", testFirstRun, "--fresh-builder"); code != 0 {
		t.Fatalf("fresh: %d %q", code, errs)
	}
	l := r.launches[len(r.launches)-1]
	if l.Resume != "" || l.Name != hm.WorkflowBuilderName(testTaskOne) || !strings.Contains(l.Kickoff, "Still to do, in order: C-1, C-2, C-3") ||
		filepath.Base(l.PromptFile) != builderPrompt {
		t.Fatalf("launch %+v", l)
	}
}

// writeV2 makes a version-2 workflow.db: today's schema without the version-3 columns.
func writeV2(t *testing.T, path string) {
	t.Helper()
	st, err := OpenState(path)
	if err != nil {
		t.Fatal(err)
	}
	st.Close()
	d := rawDB(t, path)
	defer d.Close()
	for _, q := range []string{"DROP TABLE runs", "DROP TABLE children",
		`CREATE TABLE runs(goal_id TEXT PRIMARY KEY, story_key TEXT NOT NULL, workflow TEXT NOT NULL, task_id TEXT,
		  state TEXT NOT NULL, created TEXT NOT NULL, updated TEXT NOT NULL, ci TEXT NOT NULL DEFAULT 'github')`,
		`CREATE TABLE children(goal_id TEXT NOT NULL, story_key TEXT NOT NULL, child_key TEXT NOT NULL, position INTEGER NOT NULL,
		  state TEXT NOT NULL, rounds INTEGER NOT NULL DEFAULT 0, base_sha TEXT, head_sha TEXT, updated TEXT NOT NULL,
		  PRIMARY KEY(goal_id, child_key))`,
		"PRAGMA user_version = 2"} {
		if _, err := d.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
}
