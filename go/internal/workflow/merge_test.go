package workflow

import (
	"errors"
	"strings"
	"testing"

	"factory/go/internal/hm"
)

// Ported from main's merge_test.go: TestPRBodyFollowsTheFactoryRules, TestBuiltRunAsksForThePROnceWhenEveryChildIsReviewed,
// TestMergedRunLinksCommentsClosesAndTellsTheBoss (the announcement is an owner alert now), TestAFailedFinishStepResumesWithoutRepeating,
// TestKeyMatchingIsWholeKey, TestFirstDonePicksTheLowestPositionDoneStatus. Not ported: TestAStaleMergingRunIsReportedOnce
// (an ended builder without a pull request is resumed instead), TestTheEngineNeverCallsGh (the engine has no gh: it
// reaches the runner only through the typed Factory), TestAHandMergeEventFinishesTheRun (hand merges arrive with
// HM-145) and TestARunOfAPausedGoalWaits (goal hold, HM-137's tick).

const (
	testPR     = "https://github.com/example/repo/pull/7"
	testPRHead = "0123456789abcdef0123456789abcdef01234567"
	testMerge  = "fedcba9876543210fedcba9876543210fedcba98"
)

func (f fakeRunner) OpenPR(string) (string, string, error) { return f.rig.prURL, f.rig.prHead, nil }

func (f fakeRunner) Handoff(task, head string) (string, error) {
	f.rig.handoffs = append(f.rig.handoffs, task+" "+head)
	if f.rig.handoffErr != nil {
		return "", f.rig.handoffErr
	}
	f.rig.upState = hm.Gated
	return task + ": review started", nil
}

func (f fakeRunner) RunState(string) (string, error) { return f.rig.upState, nil }

// MergeSHA is the rig's upstream merge when set, else the real adapter's answer (a landing's merged event).
func (f fakeRunner) MergeSHA(task string) string {
	if f.rig.mergeSHA != "" {
		return f.rig.mergeSHA
	}
	return f.Factory.MergeSHA(task)
}

func (f fakeRunner) ReviewNote() string { return "" }

func (f fakeRunner) Alert(title, text string) error {
	f.rig.alerts = append(f.rig.alerts, title+": "+text)
	return nil
}

func (f fakeRunner) TaskPR(string) string { return f.rig.prURL }

func (f *fakeTracker) LinkCommit(ids []string, sha, msg string) error {
	f.links = append(f.links, strings.Join(ids, ",")+" "+sha)
	return nil
}

// reviewedRun is a started run whose three children passed review (C-2 after one fix round) and whose builder said built.
func reviewedRun(t *testing.T) (*startRig, hm.Env) {
	t.Helper()
	r, builder := startedRun(t)
	for _, k := range []string{"C-1", "C-2", "C-3"} {
		r.setReview(t, builder, k)
		if k == "C-2" {
			r.finish(t, k, verdictText(verdictChanges, "1. fix"))
			r.setReview(t, builder, k)
		}
		r.finish(t, k, verdictText(verdictPass, "ok"))
	}
	if code, _, errs := run(builder, cmdBuilt); code != 0 {
		t.Fatal(errs)
	}
	r.idle = true
	return r, builder
}

// merged makes upstream's run of the task merged: the task done with its merged event.
func (r *startRig) merged(t *testing.T) {
	t.Helper()
	r.upState, r.mergeSHA = hm.Merged, testMerge
	if err := r.s.TaskStatus(testTaskOne, "done", ""); err != nil {
		t.Fatal(err)
	}
	if err := r.s.Event("hivemill", taskEntity, testTaskOne, eventMerged, "@fedcba98 by=hivemill"); err != nil {
		t.Fatal(err)
	}
}

// main: TestBuiltRunAsksForThePROnceWhenEveryChildIsReviewed
func TestBuiltRunAsksForThePROnceWhenEveryChildIsReviewed(t *testing.T) {
	r, _ := reviewedRun(t)
	run(r.env, cmdTick)
	run(r.env, cmdTick)
	var open []string
	for _, p := range r.prompts {
		if strings.Contains(p, "Open the one pull request") {
			open = append(open, p)
		}
	}
	if len(open) != 1 || !strings.Contains(open[0], "hivemill pr create --title '"+testTaskOne+": ") || placeholderRE.MatchString(open[0]) {
		t.Fatalf("open-pr prompts %v", open)
	}
	if st, _ := r.runState(t); st != string(RunMerging) || len(r.handoffs) != 0 {
		t.Fatalf("state %s handoffs %v", st, r.handoffs)
	}
}

// main: TestPRBodyFollowsTheFactoryRules
func TestPRBodyFollowsTheFactoryRules(t *testing.T) {
	r, _ := reviewedRun(t)
	e := r.state(t)
	runs, _ := e.Runs(testFirstRun)
	kids, _ := e.children(testFirstRun)
	ss, err := e.stories(runs[0], kids)
	if err != nil {
		t.Fatal(err)
	}
	long := map[string]string{}
	for _, c := range kids {
		long[c.key] = strings.Repeat("word ", 200)
	}
	for _, body := range []string{prBody(runs[0], ss, map[string]string{}), prBody(runs[0], ss, long)} {
		// upstream's own check, the one `hivemill pr create` and the gate run
		if probs := hm.BodyProblems(body, false); len(probs) > 0 || !strings.Contains(body, Bin+" "+cmdProof+" "+testStory+" => exit 0") {
			t.Fatalf("problems %v in body\n%s", probs, body)
		}
	}
}

// New: a refused handoff is retried; the third refusal blocks the run with one ask.
func TestAHandoffRefusedThreeTimesBlocksTheRun(t *testing.T) {
	r, _ := reviewedRun(t)
	run(r.env, cmdTick) // the open-pr prompt
	r.prURL, r.prHead, r.handoffErr = testPR, testPRHead, errors.New("refused: over the task budget")
	for i := 0; i < MaxHandoffRefusals+1; i++ {
		run(r.env, cmdTick)
	}
	if st, _ := r.runState(t); st != string(RunBlocked) || len(r.handoffs) != MaxHandoffRefusals || len(r.asks) != 1 ||
		!strings.Contains(r.asks[0], "over the task budget") {
		t.Fatalf("state %s handoffs %v asks %v", st, r.handoffs, r.asks)
	}
}

// New: upstream's run ended without a merge → blocked; resume hands the pull request off again.
func TestAFailedUpstreamRunBlocksAndResumeHandsOffAgain(t *testing.T) {
	r, _ := reviewedRun(t)
	run(r.env, cmdTick)
	r.prURL, r.prHead = testPR, testPRHead
	run(r.env, cmdTick) // handed off
	run(r.env, cmdTick) // upstream has it: nothing
	if len(r.handoffs) != 1 || len(r.asks) != 0 {
		t.Fatalf("handoffs %v asks %v", r.handoffs, r.asks)
	}
	r.upState = hm.Failed
	run(r.env, cmdTick)
	run(r.env, cmdTick)
	if st, _ := r.runState(t); st != string(RunBlocked) || len(r.asks) != 1 {
		t.Fatalf("state %s asks %v", st, r.asks)
	}
	if code, _, errs := run(r.env, cmdResume, "--goal", testFirstRun); code != 0 {
		t.Fatal(errs)
	}
	run(r.env, cmdTick)
	if st, _ := r.runState(t); st != string(RunMerging) || len(r.handoffs) != 2 {
		t.Fatalf("state %s handoffs %v", st, r.handoffs)
	}
}

// main: TestMergedRunLinksCommentsClosesAndTellsTheBoss; new: each finish step runs once although ticks repeat.
func TestMergedRunLinksCommentsClosesAndTellsTheOwner(t *testing.T) {
	r, _ := reviewedRun(t)
	run(r.env, cmdTick)
	r.prURL, r.prHead = testPR, testPRHead
	run(r.env, cmdTick)
	r.merged(t)
	before := len(r.tracker.comments)
	for i := 0; i < 3; i++ {
		run(r.env, cmdTick)
	}
	if st, _ := r.runState(t); st != string(RunDone) {
		t.Fatalf("state %s", st)
	}
	// C-1 and C-3: one commit each, C-2: two; plus the merge commit on the story
	if len(r.tracker.links) != 5 || r.tracker.links[4] != "id-"+testStory+" "+testMerge {
		t.Fatalf("links %v", r.tracker.links)
	}
	if got := r.tracker.comments[before:]; len(got) != 1 || !strings.Contains(got[0], "pull request "+testPR) ||
		!strings.Contains(got[0], "- C-2: 1") {
		t.Fatalf("report %v", got)
	}
	var done int
	for _, m := range r.tracker.moves {
		if strings.HasSuffix(m, " s-done") {
			done++
		}
	}
	if done != 4 || len(r.alerts) != 1 || !strings.Contains(r.childRows(t), "C-1/done") {
		t.Fatalf("done moves %d alerts %v children %s", done, r.alerts, r.childRows(t))
	}
	if !contains(r.closed, hm.WorkflowBuilderName(testTaskOne)) {
		t.Fatalf("closed %v", r.closed)
	}
}

// main: TestAFailedFinishStepResumesWithoutRepeating
func TestAFailedFinishStepResumesWithoutRepeating(t *testing.T) {
	r, _ := reviewedRun(t)
	run(r.env, cmdTick)
	r.prURL, r.prHead = testPR, testPRHead
	run(r.env, cmdTick)
	r.merged(t)
	r.mergeSHA = "" // linking fails: no merge commit yet
	run(r.env, cmdTick)
	run(r.env, cmdTick)
	if st, _ := r.runState(t); st != string(RunLinking) || len(r.tracker.links) != 0 {
		t.Fatalf("state %s links %v", st, r.tracker.links)
	}
	_, inc, _ := run(r.env, cmdIncidents, "--json")
	if strings.Count(inc, `"cause": "`+string(CauseTaskosaurError)+`"`) != 1 {
		t.Fatalf("incidents %s", inc)
	}
	r.mergeSHA = testMerge
	run(r.env, cmdTick)
	if st, _ := r.runState(t); st != string(RunDone) || len(r.tracker.links) != 5 {
		t.Fatalf("state %s links %v", st, r.tracker.links)
	}
}

// main: TestKeyMatchingIsWholeKey
func TestKeyMatchingIsWholeKey(t *testing.T) {
	if !keyIn("feat: x (HM-1)", "HM-1") || keyIn("feat: x (HM-12)", "HM-1") || keyIn("feat: xHM-1", "HM-1") {
		t.Fatal("keyIn")
	}
}

// main: TestFirstDonePicksTheLowestPositionDoneStatus
func TestFirstDonePicksTheLowestPositionDoneStatus(t *testing.T) {
	sts, _ := (&fakeTracker{}).Statuses("")
	sts = append(sts, sts[3])
	sts[4].ID, sts[4].Position = "s-done-2", 0
	if got := firstDone(sts); got != "s-done-2" {
		t.Fatalf("firstDone %s", got)
	}
}
