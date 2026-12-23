package hm

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Rounds (docs/fork-price-limits.md, HM-149): at most ForkJudgeRoundsMax judge rejections; the last one holds the run
// with a question to the owner instead of failing it. A rejection for the same reason as the previous one holds the run
// with a question to the boss before the next round. Either answer resumes the round through upstream's answerHeld.

const (
	ForkJudgeRoundsMax   = 4
	forkJudgeRoundsKey   = "judge_rounds_max"
	forkReasonWhere      = "where:"
	forkReasonFollowUp   = "follow-up, not for this pr:"
	forkRoundsHoldText   = "judge REJECT x%d: round limit reached, held for the owner"
	forkSameReasonText   = "rejected twice for the same reason, held for the boss"
	forkBossNoAnswerNote = "\n\nThe boss gave no answer: the run stays held until you answer."
	forkReasonShortLen   = 200
	forkReasonDigitMark  = "#"
)

var (
	forkReasonDigits = regexp.MustCompile(`\d+`)
	forkReasonSpace  = regexp.MustCompile(`\s+`)
)

func init() {
	ForkUpstreamDefaults[forkJudgeRoundsKey] = Defaults[forkJudgeRoundsKey]
	Defaults[forkJudgeRoundsKey] = strconv.Itoa(ForkJudgeRoundsMax)
}

// ForkReasonKeys are the normalised keys of one rejection text: each "Where:" line of a rework brief, else its first
// line; lower-cased, digit runs and whitespace collapsed. A follow-up reason has none.
func ForkReasonKeys(text string) []string {
	norm := func(s string) string {
		s = forkReasonDigits.ReplaceAllString(strings.ToLower(s), forkReasonDigitMark)
		return strings.TrimSpace(forkReasonSpace.ReplaceAllString(s, " "))
	}
	t := strings.TrimSpace(text)
	if strings.HasPrefix(strings.ToLower(t), forkReasonFollowUp) {
		return nil
	}
	var keys []string
	for _, l := range strings.Split(t, "\n") {
		if l = strings.TrimSpace(l); strings.HasPrefix(strings.ToLower(l), forkReasonWhere) {
			keys = append(keys, norm(l[len(forkReasonWhere):]))
		}
	}
	if len(keys) == 0 && t != "" {
		first, _, _ := strings.Cut(t, "\n")
		keys = append(keys, norm(first))
	}
	return keys
}

// ForkSameReason is the first reason of cur whose key a reason of prev has, with that previous reason; ok false: none.
func ForkSameReason(prev, cur []string) (was, now string, ok bool) {
	for _, c := range cur {
		for _, k := range ForkReasonKeys(c) {
			for _, p := range prev {
				if k != "" && slices.Contains(ForkReasonKeys(p), k) {
					return p, c, true
				}
			}
		}
	}
	return "", "", false
}

// forkJudgeRejected decides a counted REJECT before upstream does (seam S106 in judged): at the round limit the run is
// held for the owner, on the same reason as the previous REJECT it is held for the boss. false: upstream goes on.
func (r *Runner) forkJudgeRejected(run *Run, v Verdict) bool {
	if run.JudgeRounds >= cfgInt(r.Store, forkJudgeRoundsKey) {
		var rs []string
		for _, x := range run.Verdicts {
			if x.Verdict == VerdictReject && !x.Invalid && len(x.Reasons) > 0 {
				rs = append(rs, truncate(x.Reasons[0], forkReasonShortLen))
			}
		}
		why := fmt.Sprintf(forkRoundsHoldText, run.JudgeRounds)
		r.forkRoundHold(run, why, AskToOwner, fmt.Sprintf("%s is held for you: %s. Its branch and PR %s stay. The reasons:\n- %s\n"+
			"Answer with what to do to resume it, or stop the goal.", run.Task, why, or(run.PRURL, "-"), strings.Join(rs, "\n- ")))
		return true
	}
	var prev []string
	for i := len(run.Verdicts) - 2; i >= 0; i-- {
		if x := run.Verdicts[i]; x.Verdict == VerdictReject && !x.Invalid {
			prev = x.Reasons
			break
		}
	}
	was, now, same := ForkSameReason(prev, v.Reasons)
	if !same {
		return false
	}
	r.forkRoundHold(run, forkSameReasonText, AskToBoss, fmt.Sprintf("%s was %s (round %d). Before:\n%s\n\nNow:\n%s\n\n"+
		"Answer with how the coder should fix it this time; the answer resumes the next round.", run.Task, forkSameReasonText,
		run.JudgeRounds, truncate(was, forkReasonShortLen*3), truncate(now, forkReasonShortLen*3)))
	return true
}

// forkRoundHold holds run with one question whose answer resumes it (upstream's answerHeld reads heldRef).
// forkBossNoAnswer (seam S108, each tick for a held run): a same-reason hold whose boss question was closed with no
// answer would stay held with nobody asked. Its question is reopened for the owner, with a note; only an answer resumes
// the run (upstream's answerHeld, the same ref), never this.
func (r *Runner) forkBossNoAnswer(run *Run) {
	if run.State != Held || run.MergeHold != forkSameReasonText {
		return
	}
	s, err := r.sq()
	if err != nil {
		return
	}
	res, err := s.db.Exec(`UPDATE hm_asks SET status='open', to_role=?, question=question||? WHERE ref=? AND task=? AND status='withdrawn' AND to_role=?`,
		AskToOwner, forkBossNoAnswerNote, heldRef(run), run.Task, AskToBoss)
	if err != nil {
		return
	}
	if n, _ := res.RowsAffected(); n > 0 {
		_ = r.Log.Emit("ask.added", nil, Event{Project: run.Project, Data: map[string]any{"by": "runner", "task": run.Task, "to": AskToOwner}})
	}
}

func (r *Runner) forkRoundHold(run *Run, why, to, q string) {
	r.hold(run, why)
	if err := r.Store.PutRun(run); err != nil {
		r.printf("%s: cannot save the round hold: %v\n", run.Task, err)
		return
	}
	s, err := r.sq()
	if err != nil {
		return
	}
	id, created, err := s.AddAsk(Ask{Ref: heldRef(run), Project: run.Project, Goal: run.Goal, Task: run.Task, Question: q, AskedBy: "runner", To: to})
	switch {
	case err != nil:
		r.printf("%s: cannot file the round question: %v\n", run.Task, err)
	case created:
		_ = r.Log.Emit("ask.added", nil, Event{Project: run.Project, Data: map[string]any{"id": id, "by": "runner", "task": run.Task, "to": to}})
	}
}
