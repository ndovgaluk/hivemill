package hm

import (
	"bytes"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

const (
	forkHaltText   = "the factory is halted"
	forkMetaBoss   = "boss"
	forkMetaOff    = "off"
	forkFieldWho   = "who"
	forkAgentsPost = "/settings/agents/session"
)

func forkHaltRig(t *testing.T) (*Runner, *SQLite, *bytes.Buffer) {
	t.Helper()
	r, s, _ := plannerRunner(t, "")
	var out bytes.Buffer
	r.Out = &out
	r.Tools.GH = func(string, ...string) (int, string, string) { return 0, forkPROpen, "" }
	return r, s, &out
}

func TestForkHaltAndStart(t *testing.T) {
	r, s, out := forkHaltRig(t)
	a := forkWorking(t, s, forkGoalA, forkBranch)
	b := forkWorking(t, s, forkGoalA, "factory/zz-second")
	if err := s.SetMeta(forkMetaPlanner, forkMetaOn); err != nil {
		t.Fatal(err)
	}
	if err := s.SetMeta(forkMetaBoss, forkMetaOff); err != nil {
		t.Fatal(err)
	}
	marks := map[string]retryMark{a: r.retryMark(a), b: r.retryMark(b)}

	if err := r.ForkHalt("zz-test", ""); err != nil {
		t.Fatalf("halt: %v\n%s", err, out)
	}
	for _, id := range []string{a, b} {
		if st := forkRunState(t, s, id); st != Cancelled {
			t.Fatalf("%s is %s after halt", id, st)
		}
	}
	h := r.ForkHalted()
	if h == nil || len(h.Stopped.Tasks) != 2 || !h.Stopped.PlannerWas || h.Stopped.BossWas || h.Stopped.DrainWas {
		t.Fatalf("record %+v", h)
	}
	if !r.Draining() || s.Meta(forkMetaPlanner) != forkMetaOff || s.Meta(forkMetaBoss) != forkMetaOff {
		t.Fatalf("drain %v planner %q boss %q", r.Draining(), s.Meta(forkMetaPlanner), s.Meta(forkMetaBoss))
	}
	// a daemon that starts while halted revives nobody: its start-up steps read the switches halt turned off
	if r.plannerKeep(time.Now(), true, false) || r.BossKeep(time.Now()) {
		t.Fatal("a daemon start revived the planner or the boss while halted")
	}
	// every way to start work again refuses while halted
	for name, err := range map[string]error{
		"drain off":         r.SetDrain(false),
		"project drain off": r.SetProjectDrain(forkProject, false),
		"planner start":     r.PlannerStart(time.Now()),
		"boss start":        r.BossStart(),
		"goal resume":       r.ForkGoalResume(forkGoalA, "", ""),
	} {
		if !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), forkHaltText) {
			t.Errorf("%s while halted: %v", name, err)
		}
	}
	if _, err := r.Retry(a, ""); !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), forkHaltText) {
		t.Errorf("task retry while halted: %v", err)
	}
	if err := s.SetMeta(autoRetryKey+a, forkMetaOn); err != nil {
		t.Fatal(err)
	}
	r.autoExtendRetry(a)
	if !strings.Contains(out.String(), "no retry: refused: "+forkHaltText) {
		t.Errorf("automatic retry while halted: %s", out)
	}
	if err := r.ForkHalt("", ""); !errors.Is(err, ErrRefused) {
		t.Fatalf("second halt: %v", err)
	}

	if err := r.ForkStart("", ""); err != nil {
		t.Fatalf("start: %v\n%s", err, out)
	}
	if r.ForkHalted() != nil || r.Draining() || s.Meta(forkMetaPlanner) != forkMetaOn || s.Meta(forkMetaBoss) != forkMetaOff {
		t.Fatalf("after start: halted %v drain %v planner %q boss %q", r.ForkHalted(), r.Draining(), s.Meta(forkMetaPlanner), s.Meta(forkMetaBoss))
	}
	ready := readyIDs(t, r)
	for id, before := range marks {
		if m := r.retryMark(id); m.N != before.N || m.Of != forkDispatch || !ready[id] {
			t.Errorf("%s: mark %+v before %+v ready %v", id, m, before, ready[id])
		}
	}
	if err := r.ForkStart("", ""); !errors.Is(err, ErrRefused) {
		t.Fatalf("start when not halted: %v", err)
	}
	// accepted again once started
	if err := r.SetProjectDrain(forkProject, false); err != nil {
		t.Fatalf("project drain off after start: %v", err)
	}
}

func TestForkHaltKeepsDrainThatWasOn(t *testing.T) {
	r, s, out := forkHaltRig(t)
	if err := s.SetMeta(forkMetaBoss, forkMetaOff); err != nil {
		t.Fatal(err)
	}
	if err := r.SetDrain(true); err != nil {
		t.Fatal(err)
	}
	if err := r.ForkHalt("", ""); err != nil {
		t.Fatalf("halt: %v\n%s", err, out)
	}
	if err := r.ForkStart("", ""); err != nil {
		t.Fatalf("start: %v\n%s", err, out)
	}
	if !r.Draining() {
		t.Fatal("start turned off a drain that was on before the halt")
	}
}

// A halt cut short after its record (runs still active): a second halt is refused, start still works.
func TestForkHaltCutShort(t *testing.T) {
	r, s, out := forkHaltRig(t)
	a := forkWorking(t, s, forkGoalA, forkBranch)
	if err := s.ForkSetHold(ForkHoldRow{Scope: HoldScopeFactory, ID: HoldScopeFactory, Hold: HoldHalted, Since: s.now(), By: forkOwner}); err != nil {
		t.Fatal(err)
	}
	if err := r.ForkHalt("", ""); !errors.Is(err, ErrRefused) {
		t.Fatalf("halt over a cut-short record: %v", err)
	}
	if err := r.ForkStart("", ""); err != nil || r.ForkHalted() != nil {
		t.Fatalf("start over a cut-short record: %v\n%s", err, out)
	}
	if st := forkRunState(t, s, a); st != Working {
		t.Fatalf("start touched a run the halt never stopped: %s", st)
	}
}

// The console's agent start goes through PlannerStart: 422 with the halt's words while halted.
func TestForkHaltRefusesConsoleAgentStart(t *testing.T) {
	c := newConsoleRig(t)
	sess := c.login()
	s := c.r.Store.(*SQLite)
	if err := s.ForkSetHold(ForkHoldRow{Scope: HoldScopeFactory, ID: HoldScopeFactory, Hold: HoldHalted, Reason: "zz-test", Since: s.now(), By: forkOwner}); err != nil {
		t.Fatal(err)
	}
	form := url.Values{forkSetFieldCSRF: {csrfToken(sess)}, forkFieldWho: {PlannerName}, forkFieldOp: {"start"}, forkFieldConfirm: {forkFieldYes}}
	w := c.post(forkAgentsPost, form, sess)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), forkHaltText) {
		t.Fatalf("console planner start while halted: %d %s", w.Code, w.Body.String())
	}
	if err := s.ForkClearHold(HoldScopeFactory, HoldScopeFactory); err != nil {
		t.Fatal(err)
	}
	if w := c.post(forkAgentsPost, form, sess); strings.Contains(w.Body.String(), forkHaltText) {
		t.Fatalf("console planner start after start: %d %s", w.Code, w.Body.String())
	}
}
