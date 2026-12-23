package hm

import "strings"

// The session's own /code-review step is optional (docs/fork-gates.md, HM-124; owner decision F2): one factory-wide
// setting, off by default. Off, the gate needs no /code-review run; it still needs findings.json for the head, and every
// other check (tree, PR body, evidence, proofs, required checks, CI, the judge) is unchanged. This loosens upstream's
// gate on purpose.

const (
	ForkCodeReviewKey = "fork_code_review"
	ForkCodeReviewOff = "off"
	ForkCodeReviewOn  = "on"
	forkGroupGates    = "Gates"
	forkReviewCheck   = "review"
	// the gate's review check when the step is not required; never upstream's "/code-review ran in this round", so a
	// round that passed with it is not carried as a review once the setting is on again (reviewedBefore)
	forkReviewSkipped = "code review not required (" + ForkCodeReviewKey + " off)"
	forkReviewWord    = "/code-review"
	// what the session is told while the step is off: the findings file stays, with an empty list
	forkReviewNote = "\n\nCode review is off in this factory (" + ForkCodeReviewKey + " off): skip the /code-review step. " +
		"Still write .hivemill/findings.json for your head before you stop: " +
		`{"head": "<the output of git rev-parse HEAD>", "findings": []}.`
)

func init() {
	Defaults[ForkCodeReviewKey] = ForkCodeReviewOff
	ForkRegisterSetting(ForkSetting{Key: ForkCodeReviewKey, Group: forkGroupGates, Label: "Code review step",
		Help: "on: the gate refuses a finish until the session ran /code-review in that round, as upstream does. " +
			"off (the default): no /code-review is needed; the session still writes findings.json, and the gate's other " +
			"checks, CI and the judge still decide. Off loosens the gate on purpose.",
		Kind: ForkChoice, Options: []ForkOption{{ForkCodeReviewOff, "Off: no review step"}, {ForkCodeReviewOn, "On: /code-review required"}}})
}

// forkReviewRequired: the /code-review step is required unless the setting reads off; a read error means required.
func forkReviewRequired(st Store) bool {
	if s, ok := st.(*SQLite); ok {
		v, err := s.CfgErr(ForkCodeReviewKey)
		return err != nil || v != ForkCodeReviewOff
	}
	return st.Cfg(ForkCodeReviewKey) != ForkCodeReviewOff
}

// forkReviewSkip is the gate's review check when the step is not required: the fork's text, no problem. It reports
// whether it decided the check (seam S68 in Gate).
func (r *Runner) forkReviewSkip(rec *GateRecord) bool {
	if forkReviewRequired(r.Store) {
		return false
	}
	rec.Checks[forkReviewCheck] = forkReviewSkipped
	return true
}

// forkKickoffNote is added to the first prompt while the step is off (seam S69).
func (r *Runner) forkKickoffNote() string {
	if forkReviewRequired(r.Store) {
		return ""
	}
	return forkReviewNote
}

// forkReviewNoteFor is added to a re-prompt or a gate block that asks for /code-review while the step is off (seams
// S70, S71).
func (r *Runner) forkReviewNoteFor(text string) string {
	if !strings.Contains(text, forkReviewWord) {
		return ""
	}
	return r.forkKickoffNote()
}
