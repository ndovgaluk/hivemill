package workflow

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"factory/go/internal/citools/risktier"
	"factory/go/internal/hm"
)

// The finish of CI modes local and none: no pull request and no upstream run at any time. Local runs the project's
// tests on this machine first; both land the branch on the base with one merge commit pushed by plain git, hooks on.
const (
	eventLanded            = "story.landed"
	eventLocalTestsStarted = "local-tests-started"
	eventLocalTestsPassed  = "local-tests-passed"
	// HM-76: the progress of a running local test run and the result of a red one, for the flow page.
	eventLocalTestsProgress = "local-tests-progress"
	eventLocalTestsFailed   = "local-tests-failed"
	counterTestsStarted     = "tests-started:"  // + head: unix time the run started
	counterTestsDone        = "tests-progress:" // + head: packages done at the last progress event
	// testsTailLines is how much of a red test log the builder is shown.
	testsTailLines = 30
)

// tierSensitive is the risk tier that never lands without GitHub: it goes through a pull request and the judge.
var tierSensitive = risktier.Tiers[len(risktier.Tiers)-1]

// allReviewed is true when the run is still built and every child passed review.
func (e *Engine) allReviewed(r Run) (bool, error) {
	var state string
	if err := e.State.QueryRow("SELECT state FROM runs WHERE goal_id=?", r.GoalID).Scan(&state); err != nil || state != string(RunBuilt) {
		return false, err // the building step before this may have stopped the run
	}
	kids, err := e.children(r.GoalID)
	if err != nil {
		return false, err
	}
	for _, c := range kids {
		if c.state != string(ChildReviewed) {
			return false, nil
		}
	}
	return len(kids) > 0, nil
}

// startLanding ends building in CI modes local and none: once every child is reviewed and the builder's clone is clean
// and pushed, a local run goes to gating and a none run straight to landing.
func (e *Engine) startLanding(r Run) error {
	if ok, err := e.allReviewed(r); err != nil || !ok {
		return err
	}
	wt, branch, _, err := e.F.Checkout(r.TaskID)
	if err != nil {
		return err
	}
	head, why, err := e.checkoutReady(wt, branch)
	if err != nil {
		return err
	}
	if why != "" {
		return e.refuseLanding(r, head, why, fmt.Sprintf("Commit and push every change on %s (git status clean, HEAD "+
			"equal to origin/%s), then run %s %s.", branch, branch, Bin, cmdBuilt))
	}
	next := RunLanding
	if r.CI == CILocal {
		next = RunGating
	}
	if err := e.setRunState(r.GoalID, next); err != nil {
		return err
	}
	r.State = next
	if next == RunGating {
		return e.advanceGating(r)
	}
	return e.advanceLanding(r)
}

// checkoutReady fetches origin and returns the builder's HEAD and why it may not land yet ("" when it may).
func (e *Engine) checkoutReady(wt, branch string) (head, why string, err error) {
	if _, err := e.F.Git(wt, "fetch", "-q", "origin"); err != nil {
		return "", "", err
	}
	if st, err := e.F.Git(wt, "status", "--porcelain", "--untracked-files=no"); err != nil {
		return "", "", err
	} else if st != "" {
		head, _ = e.F.Git(wt, "rev-parse", "HEAD")
		return head, "the builder's clone has uncommitted changes", nil
	}
	if head, err = e.F.Git(wt, "rev-parse", "HEAD"); err != nil {
		return "", "", err
	}
	if remote, err := e.F.Git(wt, "rev-parse", originRef+branch); err != nil || remote != head {
		return head, fmt.Sprintf("HEAD %s is not pushed to origin/%s", short(head), branch), nil
	}
	return head, "", nil
}

// refuseLanding records why the run cannot land, once per head and cause, tells the builder once what to do, and
// leaves the run where it is.
func (e *Engine) refuseLanding(r Run, head, why, todo string) error {
	var n int
	e.State.QueryRow("SELECT count(*) FROM incidents WHERE goal_id=? AND cause=? AND head_sha=? AND summary=?", r.GoalID,
		string(CauseLandRefused), head, why).Scan(&n)
	if n > 0 {
		return nil
	}
	if err := e.addPending(r.GoalID, "", pendingPrompt, pendingPayload{To: r.Builder, Text: fmt.Sprintf(
		"Story run %s (CI mode %s) cannot merge into the base branch yet: %s. %s", r.GoalID, r.CI, why, todo)}); err != nil {
		return err
	}
	_, err := e.Record(Incident{GoalID: r.GoalID, Kind: KindWarning, Cause: CauseLandRefused, Actor: ActorEngine,
		HeadSHA: head, Summary: why, Detail: map[string]any{"ci": r.CI, "head": head}})
	return err
}

// testFiles are the log, exit-code and pass-marker paths of the local tests of one head.
func (e *Engine) testFiles(goal, head string) (dir, logPath, rcPath, okPath string) {
	dir = filepath.Join(e.Env.StateDir(), promptDir, goal)
	base := filepath.Join(dir, "tests-"+short(head))
	return dir, base + ".log", base + ".rc", base + ".ok"
}

// advanceGating runs the local tests of the builder's head (CI mode local): it starts them once, detached, reads their
// result on a later tick, then lands or sends the failures to the builder. Zero tests counted is a failure.
func (e *Engine) advanceGating(r Run) error {
	wt, branch, base, err := e.F.Checkout(r.TaskID)
	if err != nil {
		return err
	}
	head, why, err := e.checkoutReady(wt, branch)
	if err != nil {
		return err
	}
	if why != "" { // the builder changed the branch meanwhile: back to built until it is pushed again
		if err := e.setRunState(r.GoalID, RunBuilt); err != nil {
			return err
		}
		return e.refuseLanding(r, head, why, fmt.Sprintf("Push it, then run %s %s.", Bin, cmdBuilt))
	}
	dir, logPath, rcPath, okPath := e.testFiles(r.GoalID, head)
	rc, err := os.ReadFile(rcPath)
	if err != nil {
		if st, serr := os.Stat(logPath); serr == nil { // started, not finished
			if e.Now().Sub(st.ModTime()) < e.dur(hm.BIWorkflowTestsStale, time.Minute) {
				return e.testsProgress(r, head, logPath)
			}
			os.Remove(logPath)
			return e.testsError(r, head, fmt.Sprintf("the local tests of %s gave no result in %s", short(head), e.dur(hm.BIWorkflowTestsStale, time.Minute)))
		}
		argv, err := e.F.TestCommand(r.TaskID, wt, base)
		if err != nil {
			return e.testsError(r, head, "the local tests have no command: "+err.Error())
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(logPath, nil, 0o600); err != nil { // the started marker, before the run can write to it
			return err
		}
		if err := e.F.Detach(wt, logPath, rcPath, argv); err != nil {
			os.Remove(logPath)
			return e.testsError(r, head, "the local tests could not start: "+err.Error())
		}
		if err := e.setCounter(r.GoalID, counterTestsStarted+head, int(e.Now().Unix())); err != nil {
			return err
		}
		return e.F.Event(ActorEngine, EventEntity, r.GoalID, eventLocalTestsStarted, fmt.Sprintf("%s log=%s", short(head), logPath))
	}
	code, _ := strconv.Atoi(strings.TrimSpace(string(rc)))
	out, _ := os.ReadFile(logPath)
	ran := hm.ForkTestsRan(string(out)) // upstream's count: zero tests is a failure
	if code == 0 && ran > 0 {
		if err := os.WriteFile(okPath, []byte(head+"\n"), 0o600); err != nil {
			return err
		}
		if err := e.F.Event(ActorEngine, EventEntity, r.GoalID, eventLocalTestsPassed, fmt.Sprintf("%s ran=%d packages=%d elapsed=%s", short(head), ran,
			testReport(string(out)).done, e.testsElapsed(r.GoalID, head))); err != nil {
			return err
		}
		if err := e.setRunState(r.GoalID, RunLanding); err != nil {
			return err
		}
		r.State = RunLanding
		return e.advanceLanding(r)
	}
	return e.testsFailed(r, head, code, ran, string(out), logPath)
}

// testsError records an infrastructure problem with the local tests (warning) and retries next tick.
func (e *Engine) testsError(r Run, head, why string) error {
	_, err := e.Record(Incident{GoalID: r.GoalID, Kind: KindWarning, Cause: CauseLocalTestsError, Actor: ActorEngine,
		HeadSHA: head, Summary: why, Detail: map[string]any{"ci": r.CI}})
	return err
}

// testsFailed sends a red run back to building with the log's tail prompted to the builder, or stops the run at
// MaxLocalTestFailures.
func (e *Engine) testsFailed(r Run, head string, code, ran int, out, logPath string) error {
	why := fmt.Sprintf("the local tests of %s failed (exit %d, %d tests ran)", short(head), code, ran)
	if ran == 0 {
		why = fmt.Sprintf("the local tests of %s ran no test (exit %d): zero tests is a failure", short(head), code)
	}
	n, err := e.countSince(r.GoalID, "", CauseLocalTestsFailed)
	if err != nil {
		return err
	}
	rep := testReport(out)
	detail := map[string]any{"ci": r.CI, "exit_code": code, "ran": ran, "log": logPath, "failed_packages": rep.failedPkgs,
		"failed_tests": rep.failedTests}
	if err := e.F.Event(ActorEngine, EventEntity, r.GoalID, eventLocalTestsFailed, fmt.Sprintf("%s exit=%d ran=%d packages=%s tests=%s log=%s elapsed=%s",
		short(head), code, ran, orDash(strings.Join(rep.failedPkgs, ",")), orDash(strings.Join(rep.failedTests, ",")), logPath,
		e.testsElapsed(r.GoalID, head))); err != nil {
		return err
	}
	if len(rep.failedTests) > 0 {
		why += "; failing: " + strings.Join(rep.failedTests, ", ")
	}
	if _, err := e.Record(Incident{GoalID: r.GoalID, Kind: KindRejection, Cause: CauseLocalTestsFailed, Actor: ActorEngine,
		HeadSHA: head, Summary: why, Detail: detail}); err != nil {
		return err
	}
	if n+1 >= e.lim(hm.BIWorkflowTestFails) {
		return e.stopRun(r, Incident{Kind: KindEscalation, Cause: CauseLocalTestsLimit, Actor: ActorEngine, HeadSHA: head,
			Summary: fmt.Sprintf("%d failed local test runs", n+1), Detail: detail},
			fmt.Sprintf("Story run %s: the local tests failed %d times (last: %s; log %s). The run waits: fix it with the "+
				"builder, then %s %s --goal %s.", r.GoalID, n+1, why, logPath, Bin, cmdResume, r.GoalID))
	}
	if err := e.setRunState(r.GoalID, RunBuilding); err != nil {
		return err
	}
	return e.addPending(r.GoalID, "", pendingPrompt, pendingPayload{To: r.Builder, Text: fmt.Sprintf(
		"%s. The end of the log (%s):\n\n%s\n\nFix what the run caused, commit, push, then run %s %s; the tests run "+
			"again on the new head.", why, logPath, lastLines(out, testsTailLines), Bin, cmdBuilt)})
}

// testRun is what a local test log says so far: packages finished (go test's ok, FAIL and no-test-files lines) and the
// failing packages and tests, at most failedTestsMax of each.
type testRun struct {
	done                    int
	failedPkgs, failedTests []string
}

var (
	pkgDoneRE  = regexp.MustCompile(`(?m)^(ok|FAIL|\?) *\t(\S+)`)
	testFailRE = regexp.MustCompile(`(?m)^\s*--- FAIL: (\S+)`)
)

func testReport(out string) testRun {
	var t testRun
	for _, m := range pkgDoneRE.FindAllStringSubmatch(out, -1) {
		t.done++
		if m[1] == "FAIL" && len(t.failedPkgs) < failedTestsMax {
			t.failedPkgs = append(t.failedPkgs, m[2])
		}
	}
	for _, m := range testFailRE.FindAllStringSubmatch(out, -1) {
		if len(t.failedTests) < failedTestsMax && !slices.Contains(t.failedTests, m[1]) {
			t.failedTests = append(t.failedTests, m[1])
		}
	}
	return t
}

// testsProgress records, once per change, how many packages of a running local test run are done and which failed.
func (e *Engine) testsProgress(r Run, head, logPath string) error {
	out, err := os.ReadFile(logPath)
	if err != nil {
		return nil // read again next tick
	}
	t := testReport(string(out))
	last, err := e.counter(r.GoalID, counterTestsDone+head, 0, false)
	if err != nil || t.done == last {
		return err
	}
	if err := e.setCounter(r.GoalID, counterTestsDone+head, t.done); err != nil {
		return err
	}
	return e.F.Event(ActorEngine, EventEntity, r.GoalID, eventLocalTestsProgress, fmt.Sprintf("%s packages=%d failed=%s elapsed=%s",
		short(head), t.done, orDash(strings.Join(t.failedPkgs, ",")), e.testsElapsed(r.GoalID, head)))
}

// testsElapsed is the time since the run of head started, in whole seconds ("unknown" without a start).
func (e *Engine) testsElapsed(goal, head string) string {
	start, err := e.counter(goal, counterTestsStarted+head, 0, false)
	if err != nil || start == 0 {
		return elapsedUnknown
	}
	return e.Now().Sub(time.Unix(int64(start), 0)).Round(time.Second).String()
}

const elapsedUnknown = "unknown"

func (e *Engine) setCounter(goal, name string, v int) error {
	if _, err := e.counter(goal, name, 0, true); err != nil {
		return err
	}
	_, err := e.counter(goal, name, v, false)
	return err
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// advanceLanding merges the branch into the base and pushes it: a red base holds (retried each tick; pending, none or
// unknown does not wait), the sensitive tier is refused, then one merge commit (the base and the branch as parents, the
// branch's tree) is pushed as a fast-forward of the base, never --force. A refused push is retried; the
// MaxPushRefusals-th since the last resume stops the run.
func (e *Engine) advanceLanding(r Run) error {
	if e.F.MergeSHA(r.TaskID) != "" { // landed earlier: only the finish steps are left
		return e.toLinking(r)
	}
	wt, branch, base, err := e.F.Checkout(r.TaskID)
	if err != nil {
		return err
	}
	head, why, err := e.checkoutReady(wt, branch)
	if err != nil {
		return err
	}
	if why != "" {
		if err := e.setRunState(r.GoalID, RunBuilt); err != nil {
			return err
		}
		return e.refuseLanding(r, head, why, fmt.Sprintf("Push it, then run %s %s.", Bin, cmdBuilt))
	}
	if r.CI == CILocal {
		if _, _, _, okPath := e.testFiles(r.GoalID, head); !fileExists(okPath) { // a new head since the tests passed
			if err := e.setRunState(r.GoalID, RunGating); err != nil {
				return err
			}
			r.State = RunGating
			return e.advanceGating(r)
		}
	}
	if _, err := e.F.Git(wt, "merge-base", "--is-ancestor", originRef+base, "HEAD"); err != nil {
		if err := e.setRunState(r.GoalID, RunBuilding); err != nil {
			return err
		}
		return e.refuseLanding(r, head, fmt.Sprintf("origin/%s moved and %s does not contain it", base, short(head)),
			fmt.Sprintf("Merge it (git fetch origin, then git merge origin/%s), run the tests, push, then run %s %s.", base, Bin, cmdBuilt))
	}
	if st := e.F.MainRun(r.TaskID, wt, base); st == mainRed {
		var n int
		e.State.QueryRow("SELECT count(*) FROM incidents WHERE goal_id=? AND cause=? AND head_sha=?", r.GoalID,
			string(CauseBaseRed), head).Scan(&n)
		if n > 0 {
			return nil
		}
		_, err := e.Record(Incident{GoalID: r.GoalID, Kind: KindWarning, Cause: CauseBaseRed, Actor: ActorEngine, HeadSHA: head,
			Summary: fmt.Sprintf("origin/%s is red: the landing waits", base), Detail: map[string]any{"ci": r.CI}})
		return err
	}
	if tier := e.F.Tier(r.TaskID, wt, base, head); tier == tierSensitive || tier == "" {
		why := fmt.Sprintf("the change is tier %s: it lands only through a pull request", orDash(tier))
		return e.stopRun(r, Incident{Kind: KindEscalation, Cause: CauseTierRefused, Actor: ActorEngine, HeadSHA: head,
			Summary: why, Detail: map[string]any{"ci": r.CI, "tier": tier}},
			fmt.Sprintf("Story run %s (CI mode %s): %s (sensitive paths, or a tier that cannot be decided). Start it again "+
				"with %s %s --ci %s, which hands it to the gate, CI and the judge.", r.GoalID, r.CI, why, Bin, cmdStart, CIGithub))
	}
	kids, err := e.children(r.GoalID)
	if err != nil {
		return err
	}
	ss, err := e.stories(r, kids)
	if err != nil {
		return err
	}
	body := fmt.Sprintf("Story run %s (%s), merged by %s without a pull request, CI mode %s.",
		r.GoalID, strings.Join(keysOf(ss), ", "), Bin, r.CI)
	sha, err := e.F.MergeCommit(r.TaskID, wt, base, prTitle(r.TaskID, ss), body)
	if err != nil {
		return err
	}
	if perr := e.F.Push(wt, sha, base); perr != nil {
		n, err := e.countSince(r.GoalID, "", CausePushRefused)
		if err != nil {
			return err
		}
		inc := Incident{GoalID: r.GoalID, Kind: KindWarning, Cause: CausePushRefused, Actor: ActorEngine, HeadSHA: head,
			Summary: fmt.Sprintf("push of the merge refused (%d of %d): %s", n+1, e.lim(hm.BIWorkflowPushRefusals), firstLine(perr.Error())),
			Detail:  map[string]any{"error": perr.Error(), "ci": r.CI, "merge": sha}}
		if n+1 >= e.lim(hm.BIWorkflowPushRefusals) {
			inc.Kind = KindEscalation
			return e.stopRun(r, inc, fmt.Sprintf("Story run %s: the push of its merge to %s was refused %d times; the last "+
				"answer: %s. The run is stopped. Fix the cause, then %s %s --goal %s.", r.GoalID, base, n+1, perr.Error(), Bin,
				cmdResume, r.GoalID))
		}
		_, err = e.Record(inc)
		return err
	}
	note := fmt.Sprintf("landed without a pull request, CI mode %s", r.CI)
	if err := e.F.Landed(r.TaskID, sha, note); err != nil {
		return err
	}
	if err := e.F.Event(ActorEngine, EventEntity, r.GoalID, eventLanded, fmt.Sprintf("@%s ci=%s", short(sha), r.CI)); err != nil {
		return err
	}
	return e.toLinking(r)
}

func (e *Engine) toLinking(r Run) error {
	if err := e.setRunState(r.GoalID, RunLinking); err != nil {
		return err
	}
	r.State = RunLinking
	return e.finish(r)
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
