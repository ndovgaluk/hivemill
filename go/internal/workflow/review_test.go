package workflow

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"factory/go/internal/hm"
	"factory/go/internal/tsr"
)

// main's TestAnEndedBuilderIsResumedThreeTimesThenTheRunStops is TestAnEndedBuilderIsResumedThenTheRunBlocks in
// build_test.go. main's TestReviewIsRefusedForTheWrongAgentOrChild (the caller of `factory wf review`) is rewritten as
// TestAVerdictIsTakenOnlyFromTheRecordedSession: the review command is gone, the verdict is read from the transcript.

func (f *fakeTracker) Comment(id, md string) error {
	f.comments = append(f.comments, id+"|"+md)
	return nil
}

func (f *fakeTracker) AgentCheck(id string, kind tsr.CheckKind, res *tsr.CheckResult, agent, ref string) error {
	f.checks = append(f.checks, strings.Join([]string{id, string(kind), string(*res), agent, ref}, "|"))
	return nil
}

// verdictText is a reviewer's last message ending in its verdict block.
func verdictText(v, notes string) string {
	return "I checked everything.\n\n" + verdictFence + "\n" + mustJSON(verdict{Verdict: v, Notes: notes}) + "\n" + fenceEnd
}

// setReview: the builder commits one change naming key (sha "{key}-{n}"), pushes, and sets the child in_review; the
// next tick starts its reviewer.
func (r *startRig) setReview(t *testing.T, builder hm.Env, key string) {
	t.Helper()
	r.git.commit(fmt.Sprintf("%s-%d", key, len(r.git.log)+1), "feat: work ("+key+")")
	if code, _, errs := run(builder, cmdTsr, tsrStatus, key, statusInReview); code != 0 {
		t.Fatalf("in_review %s: %q", key, errs)
	}
	r.tracker.review[key] = true
	run(r.env, cmdTick)
}

// reviewer is the recorded reviewer of key and its session id.
func (r *startRig) reviewer(t *testing.T, key string) (string, string) {
	return r.state(t).reviewerOf(testFirstRun, key)
}

// finish makes the reviewer of key idle with text as its last message, and ticks once.
func (r *startRig) finish(t *testing.T, key, text string) {
	t.Helper()
	name, sid := r.reviewer(t, key)
	r.idleOf[name], r.texts[sid] = true, text
	r.tracker.review[key] = false // a verdict moves the task out of review (the mark), as Taskosaur does
	run(r.env, cmdTick)
}

func (r *startRig) reviewLaunches() []hm.Launch {
	var out []hm.Launch
	for _, l := range r.launches {
		if l.Role == hm.WorkflowLaunchReviewer {
			out = append(out, l)
		}
	}
	return out
}

// main: TestOneReviewerStartsForTheFirstChildInReview
func TestOneReviewerStartsForTheFirstChildInReview(t *testing.T) {
	r, builder := startedRun(t)
	r.setReview(t, builder, "C-1")
	r.git.commit("C-2-x", "feat: two (C-2)")
	run(builder, cmdTsr, tsrStatus, "C-2", statusInReview)
	r.tracker.review["C-2"] = true
	run(r.env, cmdTick)
	ls := r.reviewLaunches()
	if len(ls) != 1 || ls[0].Name != hm.WorkflowReviewerName("C-1", 1) || ls[0].SessRole != hm.WorkflowSessReview || ls[0].Cwd != testClone {
		t.Fatalf("reviewers %+v", ls)
	}
	b, err := os.ReadFile(ls[0].PromptFile)
	if err != nil || placeholderRE.Match(b) || !strings.Contains(string(b), "C-1-1 feat: work (C-1)") ||
		!strings.Contains(string(b), fmt.Sprintf("review round 1 of %d", MaxFixRounds)) || !strings.Contains(string(b), verdictFence) {
		t.Fatalf("prompt %s: %v", b, err)
	}
	if got := r.childRows(t); got != "ST-1/C-1/reviewing ST-1/C-2/in_review ST-1/C-3/todo" {
		t.Fatalf("children %s", got)
	}
	if name, sid := r.reviewer(t, "C-1"); name != ls[0].Name || sid != testReviewSID+"-1" {
		t.Fatalf("recorded %s %s", name, sid)
	}
}

// main: TestReviewPassSetsTheMark; plus the reviewer is closed after its verdict.
func TestReviewPassSetsTheMark(t *testing.T) {
	r, builder := startedRun(t)
	r.setReview(t, builder, "C-1")
	name, _ := r.reviewer(t, "C-1")
	r.finish(t, "C-1", verdictText(verdictPass, "1. works: test X passes"))
	run(r.env, cmdTick) // the queued comment and mark go out
	if !strings.Contains(r.childRows(t), "C-1/reviewed") {
		t.Fatalf("children %s", r.childRows(t))
	}
	if len(r.tracker.checks) != 1 || r.tracker.checks[0] != "id-C-1|"+string(tsr.CheckReview)+"|"+string(tsr.ResultPassed)+"|"+name+"|C-1-1" {
		t.Fatalf("checks %v", r.tracker.checks)
	}
	if len(r.tracker.comments) != 1 || !strings.Contains(r.tracker.comments[0], fmt.Sprintf("round 1 of %d: pass", MaxFixRounds)) {
		t.Fatalf("comments %v", r.tracker.comments)
	}
	if len(r.closed) != 1 || r.closed[0] != name {
		t.Fatalf("closed %v", r.closed)
	}
}

// main: TestChangesGoToTheBuilderAndANewRoundStarts
func TestChangesGoToTheBuilderAndANewRoundStarts(t *testing.T) {
	r, builder := startedRun(t)
	r.setReview(t, builder, "C-1")
	r.finish(t, "C-1", verdictText(verdictChanges, "1. a.go:3 nil map"))
	if got := r.childRows(t); !strings.Contains(got, "C-1/fixing") {
		t.Fatalf("children %s", got)
	}
	r.idle = true
	run(r.env, cmdTick)
	if len(r.prompts) != 1 || !strings.Contains(r.prompts[0], fmt.Sprintf("changes requested (round 1 of %d)", MaxFixRounds)) ||
		!strings.HasPrefix(r.prompts[0], hm.WorkflowBuilderName(testTaskOne)+": ") {
		t.Fatalf("prompts %v", r.prompts)
	}
	r.setReview(t, builder, "C-1")
	ls := r.reviewLaunches()
	if len(ls) != 2 || ls[1].Name != hm.WorkflowReviewerName("C-1", 2) {
		t.Fatalf("reviewers %+v", ls)
	}
	b, _ := os.ReadFile(ls[1].PromptFile)
	if !strings.Contains(string(b), "Findings of round 1, to check first:\n\n1. a.go:3 nil map") ||
		strings.Contains(string(b), "C-1-1 feat") || !strings.Contains(string(b), "C-1-2 feat") {
		t.Fatalf("round 2 prompt %s", b)
	}
}

// main: TestTheFifthChangesStopsTheRunUntilResume (the fork stops at MaxFixRounds 4, HM-149)
func TestTheFifthChangesStopsTheRunUntilResume(t *testing.T) {
	r, builder := startedRun(t)
	for i := 1; i <= MaxFixRounds; i++ {
		r.setReview(t, builder, "C-1")
		r.finish(t, "C-1", verdictText(verdictChanges, fmt.Sprintf("%d. still wrong in part %c", i, 'a'+i)))
	}
	if st, _ := r.runState(t); st != string(RunBlocked) || !strings.Contains(r.childRows(t), "C-1/stuck") || len(r.asks) != 1 {
		t.Fatalf("state %s children %s asks %v", st, r.childRows(t), r.asks)
	}
	if !strings.Contains(r.asks[0], fmt.Sprintf("%d. still wrong", MaxFixRounds)) || len(r.tracker.comments) != MaxFixRounds {
		t.Fatalf("ask %q comments %d", r.asks[0], len(r.tracker.comments))
	}
	if code, _, errs := run(r.env, cmdResume, "--goal", testFirstRun); code != 0 {
		t.Fatal(errs)
	}
	var rounds int
	r.state(t).State.QueryRow("SELECT rounds FROM children WHERE child_key='C-1'").Scan(&rounds)
	if !strings.Contains(r.childRows(t), "C-1/fixing") || rounds != 0 {
		t.Fatalf("after resume %s rounds %d", r.childRows(t), rounds)
	}
}

// Must reject: a verdict block in another session's transcript; must accept: the recorded session's.
func TestAVerdictIsTakenOnlyFromTheRecordedSession(t *testing.T) {
	r, builder := startedRun(t)
	r.setReview(t, builder, "C-1")
	name, sid := r.reviewer(t, "C-1")
	r.texts[testSID] = verdictText(verdictPass, "the builder says it is fine") // the builder's own session
	r.texts["sess-other"] = verdictText(verdictPass, "x")
	r.idleOf[name] = true
	run(r.env, cmdTick)
	if !strings.Contains(r.childRows(t), "C-1/reviewing") || len(r.prompts) != 1 || !strings.HasPrefix(r.prompts[0], name+": ") {
		t.Fatalf("children %s prompts %v", r.childRows(t), r.prompts)
	}
	r.texts[sid] = verdictText(verdictPass, "ok")
	run(r.env, cmdTick)
	if !strings.Contains(r.childRows(t), "C-1/reviewed") {
		t.Fatalf("children %s", r.childRows(t))
	}
}

func TestParseVerdictIsStrict(t *testing.T) {
	block := func(s string) string { return "x\n" + verdictFence + "\n" + s + "\n" + fenceEnd }
	for _, c := range []struct {
		text string
		ok   bool
	}{
		{block(`{"verdict": "pass", "notes": ""}`), true},
		{block(`{"verdict": "changes", "notes": "1. bug"}`), true},
		{block(`{"verdict": "changes", "notes": " "}`), false},
		{block(`{"verdict": "approve", "notes": "x"}`), false},
		{block(`{"verdict": "pass", "notes": "x", "extra": 1}`), false},
		{block(`{"verdict": "pass", "notes": "x"`), false},
		{block(`{"verdict": "pass"} {"verdict": "changes"}`), false},
		{block(`{"verdict": "pass"}`) + "\nand one more thing", false},
		{`{"verdict": "pass", "notes": "x"}`, false},
		{"", false},
	} {
		if _, ok := parseVerdict(c.text); ok != c.ok {
			t.Errorf("%q: ok %v, want %v", c.text, ok, c.ok)
		}
	}
}

// main: TestASilentReviewerIsRetriedOnceThenTheRunStops; with the nudge of the Go runner first.
func TestASilentReviewerIsNudgedThenReplacedThenTheRunStops(t *testing.T) {
	r, builder := startedRun(t)
	r.setReview(t, builder, "C-1")
	first, _ := r.reviewer(t, "C-1")
	r.idleOf[first] = true
	run(r.env, cmdTick) // nudged
	run(r.env, cmdTick) // silent again: closed, a new reviewer starts
	if len(r.prompts) != 1 || r.prompts[0] != first+": "+reviewNudge || len(r.closed) != 1 {
		t.Fatalf("prompts %v closed %v", r.prompts, r.closed)
	}
	run(r.env, cmdTick)
	second, sid := r.reviewer(t, "C-1")
	if len(r.reviewLaunches()) != 2 || sid != testReviewSID+"-2" {
		t.Fatalf("reviewers %d sid %s", len(r.reviewLaunches()), sid)
	}
	r.live[second] = false // the second one ends without a verdict
	run(r.env, cmdTick)
	if st, _ := r.runState(t); st != string(RunBlocked) || len(r.asks) != 1 || !strings.Contains(r.asks[0], "without a verdict") {
		t.Fatalf("state %s asks %v", st, r.asks)
	}
}

// main: TestKeepModeResumesOneReviewerAndMailsTheNextChild; on the Go runner keep mode resumes the child's last
// reviewer session for its next round.
func TestKeepModeResumesTheReviewerForTheNextRound(t *testing.T) {
	r, builder := startedRun(t)
	r.s.SetCfg(hm.WorkflowReviewerKey, hm.WorkflowReviewerKeep)
	r.setReview(t, builder, "C-1")
	name, sid := r.reviewer(t, "C-1")
	r.finish(t, "C-1", verdictText(verdictChanges, "1. fix it"))
	r.setReview(t, builder, "C-1")
	ls := r.reviewLaunches()
	if len(ls) != 2 || ls[1].Resume != sid || ls[1].Name != name || !strings.Contains(ls[1].Kickoff, fmt.Sprintf("review round 2 of %d", MaxFixRounds)) {
		t.Fatalf("reviewers %+v", ls)
	}
}

// main: TestKeepModeWithoutSessionFallsBackToFresh; plus a refused resume falls back too.
func TestKeepModeWithoutSessionFallsBackToFresh(t *testing.T) {
	r, builder := startedRun(t)
	r.s.SetCfg(hm.WorkflowReviewerKey, hm.WorkflowReviewerKeep)
	r.setReview(t, builder, "C-1")
	r.finish(t, "C-1", verdictText(verdictChanges, "1. fix it"))
	r.state(t).State.Exec("UPDATE children SET reviewer_sid=NULL WHERE child_key='C-1'")
	r.setReview(t, builder, "C-1")
	ls := r.reviewLaunches()
	if len(ls) != 2 || ls[1].Resume != "" || ls[1].Name != hm.WorkflowReviewerName("C-1", 2) {
		t.Fatalf("reviewers %+v", ls)
	}
	_, inc, _ := run(r.env, cmdIncidents, "--json")
	if strings.Count(inc, `"cause": "`+string(CauseReviewerResumeFallback)+`"`) != 1 {
		t.Fatalf("incidents %s", inc)
	}
}

// HM-149: a child rejected twice for the same "Where" stops the run with one question before a third round.
func TestTheSameReasonTwiceStopsTheRun(t *testing.T) {
	r, builder := startedRun(t)
	for _, line := range []string{"62", "64"} {
		r.setReview(t, builder, "C-1")
		r.finish(t, "C-1", verdictText(verdictChanges, "Where: web/cart.js:"+line+" reads the catalog per item\nWhat breaks: slow"))
	}
	if st, _ := r.runState(t); st != string(RunBlocked) || len(r.asks) != 1 || !strings.Contains(r.asks[0], "twice for the same reason") {
		t.Fatalf("state %s asks %v", st, r.asks)
	}
}
