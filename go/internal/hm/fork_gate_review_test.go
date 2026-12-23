package hm

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Upstream's tests run with the /code-review step on, as upstream behaves; the fork's tests below set it themselves.
func init() {
	forkCodeReviewShipped, Defaults[ForkCodeReviewKey] = Defaults[ForkCodeReviewKey], ForkCodeReviewOn
}

// forkCodeReviewShipped is the default fork_gate_review.go registers, read before the override above (its init runs
// first: the package's files init in name order).
var forkCodeReviewShipped string

// The shipped default stays off (owner decision F2), whatever the test binaries use.
func TestForkReviewShippedDefaultOff(t *testing.T) {
	if forkCodeReviewShipped != ForkCodeReviewOff {
		t.Fatalf("shipped default %q", forkCodeReviewShipped)
	}
}

const (
	forkReviewAgent   = "claude-task-t-0001"
	forkReviewTask    = "T-0001"
	forkReviewUpProb  = "review: no /code-review ran in this round"
	forkReviewBlock   = `"decision":"block"`
	forkReviewFinding = ".hivemill/findings.json"
	// upstream's gate checks (gate.go add(...)) that still decide while the review step is off
	forkGateCommitted = "committed"
	forkGatePR        = "pr"
	forkGateEvidence  = "evidence"
)

// forkReviewStop sets the step, writes findings.json for head ("" leaves none), stops the session through the gate
// hook in round round, and returns the hook's answer and the gate record it wrote ("" and nil: deferred).
func forkReviewStop(t *testing.T, p *reviewRepo, setting, head string, round int) (string, *GateRecord) {
	t.Helper()
	s := p.r.Store.(*SQLite)
	if err := s.SetCfg(ForkCodeReviewKey, setting); err != nil {
		t.Fatal(err)
	}
	p.r.Env.Actor = forkReviewAgent
	run := &Run{Task: forkReviewTask, Goal: "G-001", Project: "www", Repo: "zz-test/www", Base: "main", Worktree: p.dir,
		Branch: "task", Agent: forkReviewAgent, State: Working, Round: round}
	if err := s.PutRun(run); err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(p.dir, forkReviewFinding)
	_ = os.Remove(f)
	if head != "" {
		_ = os.MkdirAll(filepath.Dir(f), 0o755)
		if err := os.WriteFile(f, []byte(`{"head": "`+head+`", "findings": []}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	if err := p.r.GateHook(strings.NewReader(`{"session_id":"s-1"}`), &out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(p.r.logDir(run), "gate.json"))
	if err != nil {
		return out.String(), nil
	}
	var rec GateRecord
	if err := json.Unmarshal(b, &rec); err != nil {
		t.Fatal(err)
	}
	return out.String(), &rec
}

func forkReviewProblem(rec *GateRecord) bool {
	for _, x := range rec.Problems {
		if strings.HasPrefix(x, forkReviewCheck+":") {
			return true
		}
	}
	return false
}

// must reject: on, no review ran -> upstream's review problem blocks the stop.
func TestForkReviewOnRejects(t *testing.T) {
	p := newReviewRepo(t)
	out, rec := forkReviewStop(t, p, ForkCodeReviewOn, p.reviewed, 1)
	if rec == nil || !strings.Contains(out, forkReviewBlock) || !strings.Contains(out, forkReviewUpProb) {
		t.Fatalf("on, no review: %s", out)
	}
	if strings.Contains(out, forkReviewNote) {
		t.Fatal("on: the skip note reached the session")
	}
}

// must accept: off, findings valid -> no review problem, the fork's check text; everything else the gate needs still blocks.
func TestForkReviewOffAccepts(t *testing.T) {
	p := newReviewRepo(t)
	out, rec := forkReviewStop(t, p, ForkCodeReviewOff, p.reviewed, 1)
	if rec == nil || forkReviewProblem(rec) || rec.Checks[forkReviewCheck] != forkReviewSkipped {
		t.Fatalf("off: %s %+v", out, rec)
	}
	// the planner's condition: tree, PR, evidence and proofs still decide; this head has no PR and no evidence
	if !strings.Contains(out, forkReviewBlock) || len(rec.Problems) == 0 {
		t.Fatalf("off: the gate's other checks did not block: %s", out)
	}
	// a tracked change left uncommitted blocks too
	if err := os.WriteFile(filepath.Join(p.dir, "shared.txt"), []byte("loose\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, dirty := forkReviewStop(t, p, ForkCodeReviewOff, p.reviewed, 1)
	for _, want := range []string{forkGateCommitted, forkGatePR, forkGateEvidence} {
		found := false
		for _, x := range dirty.Problems {
			found = found || strings.HasPrefix(x, want+":")
		}
		if !found {
			t.Errorf("off: no %q problem: %q", want, dirty.Problems)
		}
	}
}

// off, no findings.json: deferred as upstream does (no gate record, no block).
func TestForkReviewOffStillNeedsFindings(t *testing.T) {
	p := newReviewRepo(t)
	if out, rec := forkReviewStop(t, p, ForkCodeReviewOff, "", 1); out != "" || rec != nil {
		t.Fatalf("off, no findings: %q %+v", out, rec)
	}
}

// off, findings for an older head: blocked, and the block tells the session to skip /code-review but rewrite the file.
func TestForkReviewOffBlockNote(t *testing.T) {
	p := newReviewRepo(t)
	old := p.reviewed
	p.commit("own.txt", "own\n")
	out, _ := forkReviewStop(t, p, ForkCodeReviewOff, old, 1)
	if !strings.Contains(out, forkReviewBlock) || !strings.Contains(out, ForkCodeReviewKey+" off") {
		t.Fatalf("off, stale findings: %s", out)
	}
}

// off in round 1, on in round 2 with the same head: the round that skipped is no carried review.
func TestForkReviewOffThenOnNotCarried(t *testing.T) {
	p := newReviewRepo(t)
	if _, rec := forkReviewStop(t, p, ForkCodeReviewOff, p.reviewed, 1); rec == nil || rec.Checks[forkReviewCheck] != forkReviewSkipped {
		t.Fatalf("round 1 off: %+v", rec)
	}
	out, rec := forkReviewStop(t, p, ForkCodeReviewOn, p.reviewed, 2)
	if rec == nil || !strings.Contains(out, forkReviewUpProb) {
		t.Fatalf("round 2 on, same head: carried: %s", out)
	}
}

// fail closed: a setting that cannot be read means the review is required.
func TestForkReviewUnreadableIsRequired(t *testing.T) {
	r, s := testRunner(t, "")
	if err := s.SetCfg(ForkCodeReviewKey, ForkCodeReviewOff); err != nil {
		t.Fatal(err)
	}
	if forkReviewRequired(r.Store) {
		t.Fatal("off: required")
	}
	if _, err := s.db.Exec(`DROP TABLE hm_config`); err != nil {
		t.Fatal(err)
	}
	if !forkReviewRequired(r.Store) {
		t.Fatal("unreadable: not required")
	}
}

// The kickoff and the re-prompts carry the note only while the step is off, and only where /code-review is asked for.
func TestForkReviewNotes(t *testing.T) {
	r, s := testRunner(t, "")
	for _, c := range []struct{ setting, kick, ask, other string }{
		{ForkCodeReviewOff, forkReviewNote, forkReviewNote, ""},
		{ForkCodeReviewOn, "", "", ""},
	} {
		if err := s.SetCfg(ForkCodeReviewKey, c.setting); err != nil {
			t.Fatal(err)
		}
		if got := r.forkKickoffNote(); got != c.kick {
			t.Errorf("%s kickoff: %q", c.setting, got)
		}
		if got := r.forkReviewNoteFor("This is a new round: run /code-review and write findings"); got != c.ask {
			t.Errorf("%s re-prompt: %q", c.setting, got)
		}
		if got := r.forkReviewNoteFor("Act on the requested changes"); got != c.other {
			t.Errorf("%s unrelated re-prompt: %q", c.setting, got)
		}
	}
}

// The kickoff Start sends (seam S69): the note while off, none while on.
func TestForkReviewKickoffNote(t *testing.T) {
	for _, c := range []struct {
		setting string
		want    bool
	}{{ForkCodeReviewOff, true}, {ForkCodeReviewOn, false}} {
		r, s, _, hc := cloneRunner(t)
		if err := s.SetCfg(ForkCodeReviewKey, c.setting); err != nil {
			t.Fatal(err)
		}
		if err := r.Start(forkReviewTask); err != nil {
			t.Fatal(err)
		}
		run, _ := s.Run(forkReviewTask)
		kick := strings.Join(*hc, "\n")
		if b, err := os.ReadFile(filepath.Join(run.Worktree, kickoffFile)); err == nil { // a long kickoff goes to a file
			kick += string(b)
		}
		if got := strings.Contains(kick, forkReviewNote); got != c.want {
			t.Errorf("%s: note in the kickoff %v", c.setting, got)
		}
	}
}

// A re-prompt through resumeAs that asks for /code-review (seam S70) carries the note while off.
func TestForkReviewResumeNote(t *testing.T) {
	r, run, sent := promptRunner(t)
	if err := r.Store.(*SQLite).SetCfg(ForkCodeReviewKey, ForkCodeReviewOff); err != nil {
		t.Fatal(err)
	}
	r.resume(run, "This is a new round: run /code-review and write .hivemill/findings.json")
	if len(*sent) != 1 || !strings.Contains((*sent)[0], forkReviewNote) {
		t.Fatalf("sent %q", *sent)
	}
}
