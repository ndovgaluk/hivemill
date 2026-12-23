package workflow

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"factory/go/internal/hm"
)

// Ported from main's land_test.go with its fake git and fake tests: TestNoneMergesAndPushesWithoutAPullRequestAndWithoutTests,
// TestNoneWithAChildStillFixingDoesNothing, TestLocalRunsTheAffectedTestsOfTheHeadThenLands, TestLocalRedTestsGoBackToTheBuilderWithTheFailingTests
// (the log's tail is prompted now), TestTheThirdRedRunStopsForTheOwner, TestAMovedBaseIsNotMergedAndGoesBackToTheBuilder,
// TestARefusedPushIsRetriedOnTheNextTickAndPushesOnce (now: three refusals block) and TestADirtyOrUnpushedCheckoutIsRefusedOnceAndNothingRuns.
// Not ported: TestALoadRefusalIsRetriedNotFailed (the Go runner's `hivemill affected` has no load-refusal exit) and
// TestAGithubRunStillAsksForThePullRequest (TestBuiltRunAsksForThePROnceWhenEveryChildIsReviewed in merge_test.go).

// testLandSHA is the fake merge commit of the n-th MergeCommit.
func testLandSHA(n int) string { return fmt.Sprintf("%040x", 0xa000+n) }

func (f fakeRunner) TestCommand(_, dir, base string) ([]string, error) {
	return []string{"hivemill", affectedCmd, "--root", dir, "--base", originRef + base, "--run"}, nil
}

// Detach "runs" the tests at once: the rig's log and exit code.
func (f fakeRunner) Detach(dir, logPath, rcPath string, argv []string) error {
	f.rig.testStarts = append(f.rig.testStarts, argv)
	if err := os.WriteFile(logPath, []byte(f.rig.testsLog), 0o600); err != nil {
		return err
	}
	if f.rig.testsRunning {
		return nil
	}
	return os.WriteFile(rcPath, []byte(strconv.Itoa(f.rig.testsCode)+"\n"), 0o600)
}

func (f fakeRunner) MainRun(string, string, string) string { return f.rig.baseRun }

func (f fakeRunner) Tier(string, string, string, string) string { return f.rig.tier }

func (f fakeRunner) MergeCommit(string, string, string, string, string) (string, error) {
	f.rig.merges++
	return testLandSHA(f.rig.merges), nil
}

func (f fakeRunner) Push(dir, sha, base string) error {
	f.rig.pushes = append(f.rig.pushes, strings.Join(pushArgs(sha, base), " "))
	if f.rig.pushErrs > 0 {
		f.rig.pushErrs--
		return errors.New("git push: exit 1: ! [remote rejected] (pre-push hook declined)")
	}
	return nil
}

const testsPassLog = "ok  \tfactory/x\t0.1s\nRan 12 tests in 0.1s\nOK\n"

// builtCI is a built run (every child reviewed, the builder done) in CI mode ci, with green tests, a green base and tier T1.
func builtCI(t *testing.T, ci string) *startRig {
	t.Helper()
	r, _ := reviewedRun(t)
	if _, err := r.state(t).State.Exec("UPDATE runs SET ci=?", ci); err != nil {
		t.Fatal(err)
	}
	r.testsLog, r.baseRun, r.tier = testsPassLog, mainGreen, risktierT1
	return r
}

const risktierT1 = "T1"

func (r *startRig) incidents(t *testing.T, cause Cause) int {
	t.Helper()
	var n int
	r.state(t).State.QueryRow("SELECT count(*) FROM incidents WHERE cause=?", string(cause)).Scan(&n)
	return n
}

// upstreamMergedRE is the form of upstream's merged event (merge.go recordMerged: "@{sha} by=...").
var upstreamMergedRE = regexp.MustCompile(`^@[0-9a-f]{8,40} by=\S+`)

// assertLanded: one plain push of merge n to the base, the merged event in upstream's form, the task and run done, no
// upstream run row, no open-pr prompt.
func assertLanded(t *testing.T, r *startRig, n int) {
	t.Helper()
	want := strings.Join(pushArgs(testLandSHA(n), testBase), " ")
	if len(r.pushes) == 0 || r.pushes[len(r.pushes)-1] != want {
		t.Fatalf("pushes %v, want last %q", r.pushes, want)
	}
	detail := r.s.ForkLastEventDetail(taskEntity, testTaskOne, eventMerged)
	task, err := r.s.Task(testTaskOne)
	if err != nil || !upstreamMergedRE.MatchString(detail) || !strings.HasPrefix(detail, "@"+testLandSHA(n)) || task.Status != taskStatusDone {
		t.Fatalf("merged event %q, task %+v %v", detail, task, err)
	}
	if st, _ := r.runState(t); st != string(RunDone) {
		t.Fatalf("run %s", st)
	}
	if run, err := r.s.Run(testTaskOne); err != nil || run != nil {
		t.Fatalf("upstream run row %+v %v", run, err)
	}
	for _, p := range r.prompts {
		if strings.Contains(p, "Open the one pull request") {
			t.Fatalf("open-pr prompt in mode local/none: %q", p)
		}
	}
}

// main: TestNoneMergesAndPushesWithoutAPullRequestAndWithoutTests; must accept: a normal diff lands.
func TestNoneMergesAndPushesWithoutAPullRequestAndWithoutTests(t *testing.T) {
	r := builtCI(t, CINone)
	run(r.env, cmdTick)
	assertLanded(t, r, 1)
	if len(r.testStarts) != 0 {
		t.Fatalf("tests ran: %v", r.testStarts)
	}
	found := false
	for _, c := range r.tracker.comments {
		found = found || strings.Contains(c, "without a pull request and without tests")
	}
	if !found || len(r.tracker.links) != 5 || !strings.Contains(r.alerts[0], "without a pull request") {
		t.Fatalf("comments %v links %v alerts %v", r.tracker.comments, r.tracker.links, r.alerts)
	}
}

// main: TestNoneWithAChildStillFixingDoesNothing
func TestNoneWithAChildStillFixingDoesNothing(t *testing.T) {
	r := builtCI(t, CINone)
	r.state(t).State.Exec("UPDATE children SET state=? WHERE child_key='C-2'", string(ChildFixing))
	r.alive = true // the builder works on it
	run(r.env, cmdTick)
	if st, _ := r.runState(t); len(r.pushes) != 0 || st != string(RunBuilt) {
		t.Fatalf("state %s pushes %v", st, r.pushes)
	}
}

// main: TestLocalRunsTheAffectedTestsOfTheHeadThenLands
func TestLocalRunsTheAffectedTestsOfTheHeadThenLands(t *testing.T) {
	r := builtCI(t, CILocal)
	run(r.env, cmdTick) // starts the tests (the fake finishes them at once)
	if st, _ := r.runState(t); len(r.testStarts) != 1 || st != string(RunGating) || len(r.pushes) != 0 {
		t.Fatalf("starts %v state %s pushes %v", r.testStarts, st, r.pushes)
	}
	if got := strings.Join(r.testStarts[0], " "); got != "hivemill affected --root "+testClone+" --base origin/"+testBase+" --run" {
		t.Fatalf("argv %q", got)
	}
	run(r.env, cmdTick) // reads the pass and lands
	assertLanded(t, r, 1)
	if len(r.testStarts) != 1 {
		t.Fatalf("tests started again: %v", r.testStarts)
	}
}

// main: TestLocalRedTestsGoBackToTheBuilderWithTheFailingTests
func TestLocalRedTestsGoBackToTheBuilderWithTheLogTail(t *testing.T) {
	r := builtCI(t, CILocal)
	r.testsCode, r.testsLog = 1, "--- FAIL: TestX (0.00s)\n    x_test.go:9: want 2\nFAIL\tfactory/x\t0.1s\n"
	run(r.env, cmdTick)
	run(r.env, cmdTick)
	run(r.env, cmdTick) // the queued prompt goes out
	if st, _ := r.runState(t); st != string(RunBuilding) || len(r.pushes) != 0 || r.incidents(t, CauseLocalTestsFailed) != 1 {
		t.Fatalf("state %s pushes %v incidents %d", st, r.pushes, r.incidents(t, CauseLocalTestsFailed))
	}
	last := r.prompts[len(r.prompts)-1]
	if !strings.HasPrefix(last, hm.WorkflowBuilderName(testTaskOne)+": ") || !strings.Contains(last, "x_test.go:9: want 2") {
		t.Fatalf("prompt %q", last)
	}
}

// New: zero tests counted is red, even with exit 0.
func TestZeroTestsIsRed(t *testing.T) {
	r := builtCI(t, CILocal)
	r.testsLog = "no test files\n"
	run(r.env, cmdTick)
	run(r.env, cmdTick)
	if st, _ := r.runState(t); st != string(RunBuilding) || len(r.pushes) != 0 || r.incidents(t, CauseLocalTestsFailed) != 1 {
		t.Fatalf("state %s pushes %v", st, r.pushes)
	}
}

// main: TestTheThirdRedRunStopsForTheOwner
func TestTheThirdRedRunStopsForTheOwner(t *testing.T) {
	r := builtCI(t, CILocal)
	r.testsCode, r.testsLog = 1, "FAIL\n"
	builder := as(r.env, hm.WorkflowBuilderName(testTaskOne))
	for i := 0; i < MaxLocalTestFailures; i++ {
		r.git.commit(fmt.Sprintf("fix-%d", i), "fix: again (C-1)") // a new head each round
		run(builder, cmdBuilt)
		run(r.env, cmdTick)
		run(r.env, cmdTick)
	}
	if st, _ := r.runState(t); st != string(RunBlocked) || len(r.asks) != 1 || r.incidents(t, CauseLocalTestsLimit) != 1 {
		t.Fatalf("state %s asks %v", st, r.asks)
	}
}

// New, must reject: the sensitive tier (or a tier that cannot be decided) never lands in local or none.
func TestTheSensitiveTierIsRefusedInBothModes(t *testing.T) {
	for _, c := range []struct{ ci, tier string }{{CINone, tierSensitive}, {CILocal, tierSensitive}, {CINone, ""}} {
		r := builtCI(t, c.ci)
		r.tier = c.tier
		run(r.env, cmdTick)
		run(r.env, cmdTick)
		if st, _ := r.runState(t); st != string(RunBlocked) || len(r.pushes) != 0 || len(r.asks) != 1 ||
			!strings.Contains(r.asks[0], "--ci "+CIGithub) {
			t.Fatalf("%+v: state %s pushes %v asks %v", c, st, r.pushes, r.asks)
		}
	}
}

// New: a red base holds (retried each tick, said once); a pending base does not wait.
func TestARedBaseHoldsAPendingBaseDoesNot(t *testing.T) {
	r := builtCI(t, CINone)
	r.baseRun = mainRed
	run(r.env, cmdTick)
	run(r.env, cmdTick)
	if st, _ := r.runState(t); st != string(RunLanding) || len(r.pushes) != 0 || r.incidents(t, CauseBaseRed) != 1 {
		t.Fatalf("state %s pushes %v incidents %d", st, r.pushes, r.incidents(t, CauseBaseRed))
	}
	r.baseRun = "pending"
	run(r.env, cmdTick)
	assertLanded(t, r, 1)
}

// main: TestAMovedBaseIsNotMergedAndGoesBackToTheBuilder; new: after the builder merges the base, a new merge commit is
// made and, in local mode, the tests run again on the new head.
func TestAMovedBaseGoesBackToTheBuilderThenANewMergeAndTestsAgain(t *testing.T) {
	r := builtCI(t, CILocal)
	run(r.env, cmdTick) // tests of the first head pass
	r.pushErrs = 1      // the base moved between the merge commit and its push: refused as not a fast-forward
	run(r.env, cmdTick)
	r.git.baseMoved = true
	run(r.env, cmdTick)
	if st, _ := r.runState(t); st != string(RunBuilding) || len(r.pushes) != 1 || r.merges != 1 || r.incidents(t, CauseLandRefused) != 1 {
		t.Fatalf("state %s pushes %v merges %d", st, r.pushes, r.merges)
	}
	r.git.baseMoved = false
	r.git.commit("merged-base", "Merge origin/main (C-3)")
	run(as(r.env, hm.WorkflowBuilderName(testTaskOne)), cmdBuilt)
	run(r.env, cmdTick)
	run(r.env, cmdTick)
	if len(r.testStarts) != 2 || r.merges != 2 {
		t.Fatalf("test runs %v merges %d", r.testStarts, r.merges)
	}
	assertLanded(t, r, 2)
}

// main: TestARefusedPushIsRetriedOnTheNextTickAndPushesOnce; new: the third refusal blocks with one ask.
func TestARefusedPushIsRetriedThenTheThirdBlocks(t *testing.T) {
	r := builtCI(t, CINone)
	r.pushErrs = 1
	run(r.env, cmdTick)
	run(r.env, cmdTick)
	assertLanded(t, r, 2)
	if len(r.pushes) != 2 || r.incidents(t, CausePushRefused) != 1 {
		t.Fatalf("pushes %v", r.pushes)
	}
	r = builtCI(t, CINone)
	r.pushErrs = MaxPushRefusals + 1
	for i := 0; i < MaxPushRefusals+1; i++ {
		run(r.env, cmdTick)
	}
	if st, _ := r.runState(t); st != string(RunBlocked) || len(r.pushes) != MaxPushRefusals || len(r.asks) != 1 {
		t.Fatalf("state %s pushes %v asks %v", st, r.pushes, r.asks)
	}
}

// main: TestADirtyOrUnpushedCheckoutIsRefusedOnceAndNothingRuns
func TestADirtyOrUnpushedCheckoutIsRefusedOnceAndNothingRuns(t *testing.T) {
	r := builtCI(t, CILocal)
	r.git.dirty = " M a.go"
	run(r.env, cmdTick)
	run(r.env, cmdTick)
	if st, _ := r.runState(t); st != string(RunBuilt) || len(r.testStarts) != 0 || r.incidents(t, CauseLandRefused) != 1 {
		t.Fatalf("state %s starts %v", st, r.testStarts)
	}
	r.git.dirty, r.git.remote = "", "older"
	run(r.env, cmdTick)
	if len(r.testStarts) != 0 || r.incidents(t, CauseLandRefused) != 2 {
		t.Fatalf("starts %v incidents %d", r.testStarts, r.incidents(t, CauseLandRefused))
	}
}

// New: the landing push is plain git with the clone's hooks on: a pre-push hook of a real clone runs and can refuse
// it. Pushes only to a temp bare repository.
func TestTheLandingPushRunsTheClonesHooks(t *testing.T) {
	for _, a := range pushArgs("x", testBase) {
		if strings.Contains(a, "hooksPath") || a == "--no-verify" || a == "--force" || a == "-f" || strings.HasPrefix(a, "+") {
			t.Fatalf("push argv %v", pushArgs("x", testBase))
		}
	}
	dir := t.TempDir()
	bare, clone := filepath.Join(dir, "origin.git"), filepath.Join(dir, "clone")
	git := func(d string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", d}, args...)...)
		cmd.Env = append(ownerEnv(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t",
			"GIT_COMMITTER_EMAIL=t@example.com")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git(dir, "init", "-q", "--bare", "-b", testBase, bare)
	git(dir, "clone", "-q", bare, clone)
	git(clone, "commit", "-q", "--allow-empty", "-m", "first")
	sha := git(clone, "rev-parse", "HEAD")
	marker := filepath.Join(dir, "hook-ran")
	hook := filepath.Join(clone, ".git", "hooks", "pre-push")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\ntouch "+marker+"\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := (hmFactory{}).Push(clone, sha, testBase); err == nil {
		t.Fatal("a refusing pre-push hook did not refuse the push")
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("the hook did not run: %v", err)
	}
	os.WriteFile(hook, []byte("#!/bin/sh\nexit 0\n"), 0o755)
	if err := (hmFactory{}).Push(clone, sha, testBase); err != nil {
		t.Fatal(err)
	}
	if got := git(bare, "rev-parse", testBase); got != sha {
		t.Fatalf("origin %s at %s, want %s", testBase, got, sha)
	}
}
