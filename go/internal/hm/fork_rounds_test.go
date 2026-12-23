package hm

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

// roundsRun is upstream's judge fixture with the fork's round limit, n counted REJECTs so far and prev as the last one.
func roundsRun(t *testing.T, n int, prev string) (*t3Fixture, *Run) {
	t.Helper()
	f := newT3On(t, t3Base, t3Clean)
	if err := f.s.SetCfg(forkJudgeRoundsKey, strconv.Itoa(ForkJudgeRoundsMax)); err != nil {
		t.Fatal(err)
	}
	run := f.run
	run.State, run.JudgeHead, run.JudgeRounds = Judging, run.Head, n
	run.Dispatched = time.Now().Add(-time.Hour).Format(time.RFC3339)
	if prev != "" {
		run.Verdicts = append(run.Verdicts, Verdict{Verdict: VerdictReject, Reasons: []string{prev}, Head: run.Head})
	}
	return f, run
}

func reject(f *t3Fixture, run *Run, reason string) {
	run.Verdicts = append(run.Verdicts, Verdict{Verdict: VerdictReject, Reasons: []string{reason}, Head: run.Head})
	f.r.judged(run)
}

// The fourth REJECT holds the run with one question to the owner, and does not fail it.
func TestForkRoundsFourthRejectHolds(t *testing.T) {
	f, run := roundsRun(t, ForkJudgeRoundsMax-1, "Where: a.go:1 one thing")
	reject(f, run, "Where: b.go:2 another thing")
	if run.State != Held || run.FailReason != "" {
		t.Fatalf("%s %q, want held, not failed", run.State, run.FailReason)
	}
	if a := openAskOf(t, f.s); a.To != AskToOwner || a.Ref != heldRef(run) {
		t.Fatalf("question %+v, want one to the owner on the hold", a)
	}
}

// The same "Where" twice (other line numbers) holds before the next round with one question to the boss; a different
// reason goes on as upstream.
func TestForkRoundsSameReasonAsksTheBoss(t *testing.T) {
	f, run := roundsRun(t, 1, "Where: web/cart.js:62 renderCart() reads the catalog per item\nWhat breaks: x")
	reject(f, run, "Where: web/cart.js:64 renderCart()  reads the catalog per item\nWhat breaks: still")
	if run.State != Held || run.MergeHold != forkSameReasonText {
		t.Fatalf("%s %q, want held for the boss", run.State, run.MergeHold)
	}
	if a := openAskOf(t, f.s); a.To != AskToBoss || a.Ref != heldRef(run) {
		t.Fatalf("question %+v, want one to the boss on the hold (its answer resumes the round)", a)
	}
	r := f.r // HM-149: a boss question closed with no answer becomes the owner's; it resumes nothing
	if err := r.closeAsk(openAskOf(t, f.s).ID, false, "", AskToBoss, ""); err != nil {
		t.Fatal(err)
	}
	r.forkBossNoAnswer(run)
	if a := openAskOf(t, f.s); a.To != AskToOwner || a.Ref != heldRef(run) || !strings.HasSuffix(a.Question, forkBossNoAnswerNote) || run.State != Held {
		t.Fatalf("question %+v, run %s: want the same question reopened for the owner, the run still held", a, run.State)
	}
	f, run = roundsRun(t, 1, "Where: a.go:1 one thing")
	reject(f, run, "Where: b.go:1 something else")
	if run.State == Held || run.State == Failed {
		t.Fatalf("different reasons: %s %q", run.State, run.MergeHold)
	}
}
