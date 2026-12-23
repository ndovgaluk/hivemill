package hm

import (
	"strings"
	"testing"
)

const (
	forkMainSHA      = "zzmainsha"
	forkCIGateLocal  = "none"   // projects.ci_gate of local CI mode (ciMode)
	forkCIGateGitHub = "github" // any other value: GitHub mode
	forkActMerge     = "merge"  // Decide's actions, spelled inline upstream
	forkActHold      = "hold"
	forkMainWhy      = "main's push run for its head "
)

// forkMainRunIn gathers the merge input of a passed run whose base branch's push run is state, in local mode (ciGate
// forkCIGateLocal) or GitHub mode, and decides it.
func forkMainRunIn(t *testing.T, ciGate, state string) MergeDecision {
	t.Helper()
	f := newLocalCIFake(t, ciGate, "make test")
	f.r.gated(f.run)
	_ = f.s.Verdict(f.run.Task, f.run.PRURL, headA, "pass", "ok", "judge")
	git, gh := f.r.Tools.Git, f.r.Tools.GH
	f.r.Tools.Git = func(dir string, args ...string) (int, string, string) {
		if len(args) == 2 && args[0] == "rev-parse" && args[1] == "origin/main" {
			return 0, forkMainSHA, ""
		}
		return git(dir, args...)
	}
	runs := map[string]string{
		forkMainGreen:   `[{"status":"completed","conclusion":"success","headSha":"` + forkMainSHA + `"}]`,
		forkMainRed:     `[{"status":"completed","conclusion":"failure","headSha":"` + forkMainSHA + `"}]`,
		forkMainPending: `[{"status":"in_progress","conclusion":"","headSha":"` + forkMainSHA + `"}]`,
		forkMainNone:    `[]`,
	}
	f.r.Tools.GH = func(stdin string, args ...string) (int, string, string) {
		if len(args) > 1 && args[0] == "run" && args[1] == "list" {
			if state == forkMainUnknown {
				return 1, "", "HTTP 502"
			}
			return 0, runs[state], ""
		}
		return gh(stdin, args...)
	}
	in, _, err := f.r.gatherMerge(f.run)
	if err != nil {
		t.Fatal(err)
	}
	in.CI, in.Tier, in.IdentityOK, in.PublicTextOK = forkMainGreen, "T1", true, true // only the base run decides
	return Decide(in)
}

func TestForkLocalMainRunDecide(t *testing.T) {
	for _, c := range []struct {
		ciGate, state, action, why string
	}{
		{"none", forkMainPending, "merge", ""},                                         // must accept: nothing waits for it
		{"none", forkMainRed, "hold", "main's push run for its head failed"},           // must reject: upstream's text
		{"none", forkMainUnknown, "hold", "main's push run for its head is unknown"},   // fail closed
		{"github", forkMainPending, "hold", "main's push run for its head is pending"}, // GitHub mode: unchanged
	} {
		d := forkMainRunIn(t, c.ciGate, c.state)
		if d.Action != c.action || !strings.Contains(d.Why, c.why) {
			t.Errorf("%s mode, base run %s: %+v", c.ciGate, c.state, d)
		}
	}
}

func TestForkLocalMainRunTable(t *testing.T) {
	for _, s := range []string{forkMainGreen, forkMainRed, forkMainPending, forkMainNone, forkMainUnknown} {
		local := s
		if s == forkMainPending {
			local = forkMainNone
		}
		if got := forkLocalMainRun(true, s); got != local {
			t.Errorf("local %s: %s", s, got)
		}
		if got := forkLocalMainRun(false, s); got != s {
			t.Errorf("github %s: %s", s, got)
		}
	}
}
