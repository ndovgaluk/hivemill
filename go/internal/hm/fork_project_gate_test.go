package hm

import (
	"errors"
	"net/http"
	"strings"
	"testing"
)

const forkPGProject = "www" // plannerRunner's project

func TestForkProjectCIGateSet(t *testing.T) {
	r, s, _ := plannerRunner(t, "")
	for _, m := range []string{ForkCIGateLocal, ForkCIGatePR, ForkCIGateFollow} {
		if _, err := r.ForkSetProjectCIGate(forkPGProject, m, forkOwner); err != nil {
			t.Fatal(m, err)
		}
		var got string
		if err := s.db.QueryRow(`SELECT ci_gate FROM projects WHERE id=?`, forkPGProject).Scan(&got); err != nil || got != m {
			t.Fatalf("%q: read back %q %v", m, got, err)
		}
		// a run dispatched after the change reads the new mode
		if none, err := r.ciMode(forkPGProject); err != nil || none != (m == ForkCIGateLocal) {
			t.Errorf("%q: ciMode %v %v", m, none, err)
		}
	}
	for _, c := range [][2]string{{forkPGProject, "zz-local"}, {"zz-noproject", ForkCIGatePR}} { // must reject
		if _, err := r.ForkSetProjectCIGate(c[0], c[1], forkOwner); !errors.Is(err, ErrRefused) {
			t.Errorf("%v: %v", c, err)
		}
	}
}

// The console write sits behind upstream's sign-in and token checks; a signed one sets the mode and audits it.
func TestForkProjectGatePost(t *testing.T) {
	c, _, sess, _ := controlRig(t)
	form := forkCtlForm(sess, forkPGFieldProject, forkPGProject, forkPGFieldMode, ForkCIGateLocal)
	if w := c.do(http.MethodPost, forkCtlProjectGate, form, "", map[string]string{forkTestOrigin: consoleOrigin}); w.Code != http.StatusUnauthorized {
		t.Errorf("signed out: %d", w.Code)
	}
	bad := forkCtlForm(sess, forkPGFieldProject, forkPGProject, forkPGFieldMode, ForkCIGateLocal)
	bad.Set(forkFieldCSRF, "zz-wrong")
	if w := c.do(http.MethodPost, forkCtlProjectGate, bad, sess, map[string]string{forkTestOrigin: consoleOrigin}); w.Code != http.StatusForbidden {
		t.Errorf("wrong token: %d", w.Code)
	}
	if none, _ := c.r.ciMode(forkPGProject); none {
		t.Fatal("a refused post changed the mode")
	}
	if w, _ := c.postJSON(forkCtlProjectGate, forkCtlForm(sess, forkPGFieldProject, forkPGProject, forkPGFieldMode, "zz-bad"), sess); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("bad mode: %d", w.Code)
	}
	w, body := c.postJSON(forkCtlProjectGate, form, sess) // must accept
	if w.Code != http.StatusOK || body["ok"] != true {
		t.Fatalf("signed: %d %v", w.Code, body)
	}
	if none, _ := c.r.ciMode(forkPGProject); !none {
		t.Error("signed post did not set local mode")
	}
	ev := eventsOf(t, c.r, forkEvConsoleChange)
	if len(ev) != 1 || !strings.Contains(eventSummary(ev[0]), forkPGProject) {
		t.Errorf("audit: %+v", ev)
	}
}

func TestForkGateTrace(t *testing.T) {
	for _, c := range []struct {
		ok   bool
		want string
	}{{true, "merged by hand on GitHub: x"}, {false, "not verified: x"}} {
		got, ok := traceSummary(Event{Event: forkHandMergeEvent, Data: map[string]any{forkHMKeyVerified: c.ok, forkHMKeyWhy: "x"}})
		if !ok || !strings.Contains(got, c.want) {
			t.Errorf("%v: %q %v", c.ok, got, ok)
		}
	}
}

func TestForkGateDerived(t *testing.T) {
	r, s, _ := plannerRunner(t, "")
	run := &Run{Task: "T-0001", Goal: "G-001", Project: forkPGProject, State: Merged}
	page := func(ev ...Event) *obsPage {
		return &obsPage{Kind: obsKindTask, Task: &ObsTask{Key: "zz-key", Task: run.Task}, Events: ev}
	}
	if v := r.forkGateDerived(&obsPage{Kind: obsKindTasks}); v != nil {
		t.Fatalf("not a task page: %+v", v)
	}
	for _, c := range []struct {
		gate *GateRecord
		want string
	}{
		{nil, ForkReviewUnknownYet},
		{&GateRecord{Checks: map[string]string{forkReviewCheck: forkReviewSkipped}}, ForkReviewNotNeeded},
		{&GateRecord{Checks: map[string]string{forkReviewCheck: "/code-review ran in this round"}}, ForkReviewRequired},
	} {
		run.LastGate = c.gate
		if err := s.PutRun(run); err != nil {
			t.Fatal(err)
		}
		if v := r.forkGateDerived(page()); v.Review != c.want || v.HandMerge != nil {
			t.Errorf("gate %+v: %+v", c.gate, v)
		}
	}
	v := r.forkGateDerived(page(Event{Event: forkHandMergeEvent, Data: map[string]any{forkHMKeyVerified: false, forkHMKeyWhy: "zz why"}}))
	if v.HandMerge == nil || v.HandMerge.Verified || v.HandMerge.Why != "zz why" {
		t.Errorf("hand merge: %+v", v.HandMerge)
	}
}
