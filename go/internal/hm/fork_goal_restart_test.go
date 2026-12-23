package hm

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

const forkRestartPR = "https://github.com/zz-test/www/pull/9"

// forkCloseGH fakes gh for CloseTaskPR: branch has an open PR 9 until it is closed; closes counts the closes.
func forkCloseGH(branch string, closes *int) func(string, ...string) (int, string, string) {
	closed := false
	return func(_ string, args ...string) (int, string, string) {
		switch {
		case args[0] == "api" && closed:
			return 0, fakeTransitionJSON("CLOSED", 1), ""
		case args[0] == "api":
			return 0, fakeTransitionJSON("OPEN", 0), ""
		case args[1] == "list":
			return 0, forkRestartPR + "\n", ""
		case args[1] == "view":
			p := openPRof(9, branch)
			if closed {
				p.State, p.ClosedAt = "CLOSED", nowISO()
			}
			b, _ := json.Marshal(p)
			return 0, string(b), ""
		case args[1] == "close":
			closed = true
			*closes++
		}
		return 0, "", ""
	}
}

// TestForkGoalRestart: refused with merged work and changing nothing (must reject); without it the old goal is
// cancelled, its PR closed with the branch kept, and a new goal with the same text is filed, both linked by events.
func TestForkGoalRestart(t *testing.T) {
	r, s, _ := plannerRunner(t, "")
	var out bytes.Buffer
	r.Out = &out
	old, err := s.Goal(forkGoalA)
	if err != nil {
		t.Fatal(err)
	}
	a := forkWorking(t, s, forkGoalA, forkBranch)
	if err := s.TaskPR(a, forkRestartPR, ""); err != nil {
		t.Fatal(err)
	}
	done := refileAdd(t, s, "zz-test merged", "todo", "[]")
	setStatus(t, s, done, forkTaskDone)

	if _, err := r.ForkGoalRestart(forkGoalA, "", ""); !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), done) {
		t.Fatalf("restart with merged work: %v", err)
	}
	if st := forkGoalStatus(t, s, forkGoalA); st != old.Status {
		t.Fatalf("a refused restart changed the goal to %s", st)
	}
	if st := forkRunState(t, s, a); st != Working {
		t.Fatalf("a refused restart stopped the run: %s", st)
	}

	setStatus(t, s, done, forkTaskCancelled)
	closes := 0
	r.Tools.GH = forkCloseGH(forkBranch, &closes)
	id, err := r.ForkGoalRestart(forkGoalA, forkReasonTxt, "")
	if err != nil {
		t.Fatalf("restart: %v\n%s", err, out.String())
	}
	if st := forkGoalStatus(t, s, forkGoalA); st != navGoalCancelled {
		t.Fatalf("old goal is %s", st)
	}
	if closes != 1 || !strings.Contains(out.String(), forkRestartPR+" closed (branch kept)") {
		t.Fatalf("%d close(s), output %s", closes, out.String())
	}
	g, err := s.Goal(id)
	if err != nil || id == forkGoalA || g.Title != old.Title || g.Intent != old.Intent || g.Criteria != old.Criteria ||
		g.Project != old.Project || g.Priority != old.Priority || g.Status != navGoalActive {
		t.Fatalf("new goal %s %+v %v, old %+v", id, g, err, old)
	}
	for _, c := range []struct{ ev, goal, key, want string }{{EvGoalRestarted, forkGoalA, "new", id}, {EvGoalRestartOf, id, "old", forkGoalA}} {
		evs := eventsOf(t, r, c.ev)
		if len(evs) != 1 || evs[0].GoalID != c.goal || evs[0].Data[c.key] != c.want {
			t.Fatalf("%s events %+v", c.ev, evs)
		}
	}
	if _, err := r.ForkGoalRestart(forkGoalA, "", ""); !errors.Is(err, ErrRefused) {
		t.Fatalf("restart of a cancelled goal: %v", err)
	}
}

// TestForkGoalRestartPost: the console's restart asks first, naming the PR it closes; confirmed with merged work it is
// 409 and changes nothing; confirmed without, the new goal exists and the flash names the old one.
func TestForkGoalRestartPost(t *testing.T) {
	c, s, sess, task := controlRig(t)
	w, out := c.postJSON(forkCtlGoal, forkCtlForm(sess, forkCtlGoalField, forkGoalA, forkCtlAction, forkRestartAct), sess)
	conf, _ := out[forkPostConfirm].(map[string]any)
	body, _ := json.Marshal(conf)
	if w.Code != http.StatusOK || conf == nil || !strings.Contains(string(body), forkPR) || !strings.Contains(string(body), forkCtlPRClosed) {
		t.Fatalf("restart confirm: %d %s", w.Code, w.Body.String())
	}
	done := refileAdd(t, s, "zz-test merged", "todo", "[]")
	setStatus(t, s, done, forkTaskDone)
	yes := forkCtlForm(sess, forkCtlGoalField, forkGoalA, forkCtlAction, forkRestartAct, forkFieldConfirm, forkFieldYes)
	if w, _ := c.postJSON(forkCtlGoal, yes, sess); w.Code != http.StatusConflict || forkRunState(t, s, task) != Working {
		t.Fatalf("restart with merged work: %d, run %s", w.Code, forkRunState(t, s, task))
	}
	setStatus(t, s, done, forkTaskCancelled)
	c.r.Tools.GH = forkCloseGH(forkBranch, new(int))
	if w, out := c.postJSON(forkCtlGoal, yes, sess); w.Code != http.StatusOK || out[forkPostOK] != true || !strings.Contains(out[forkPostFlash].(string), forkGoalA) {
		t.Fatalf("restart: %d %v", w.Code, out)
	}
	if evs := eventsOf(t, c.r, EvGoalRestarted); len(evs) != 1 {
		t.Fatalf("restart events %+v", evs)
	}
}
