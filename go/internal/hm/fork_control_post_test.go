package hm

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

const forkCtlBadOrigin = "https://evil.example.com"

// controlRig is the console rig with a goal at work: a run with an open PR.
func controlRig(t *testing.T) (*consoleRig, *SQLite, string, string) {
	t.Helper()
	r, s, _ := plannerRunner(t, "") // the Go schema: the goal controls read upstream's goal columns
	r.Tools.GH = func(string, ...string) (int, string, string) { return 0, forkPROpen, "" }
	h, err := r.ObsHandler()
	if err != nil {
		t.Fatal(err)
	}
	c := &consoleRig{t: t, r: r, sq: s, h: h}
	if err := s.SetMeta(forkMetaBoss, forkMetaOff); err != nil { // the test home cannot start a boss session
		t.Fatal(err)
	}
	task := forkWorking(t, s, forkGoalA, forkBranch)
	run, _ := s.Run(task)
	run.PRURL = forkPR
	if err := s.PutRun(run); err != nil {
		t.Fatal(err)
	}
	return c, s, c.login(), task
}

func forkCtlForm(sess string, kv ...string) url.Values {
	f := url.Values{forkFieldCSRF: {csrfToken(sess)}}
	for i := 0; i+1 < len(kv); i += 2 {
		f.Set(kv[i], kv[i+1])
	}
	return f
}

// Each route sits behind upstream's checks: signed out 401, wrong token 403, cross-origin 403; nothing changes.
func TestForkControlPostRefusals(t *testing.T) {
	c, s, sess, task := controlRig(t)
	routes := map[string]url.Values{
		forkCtlHalt:  forkCtlForm(sess, forkFieldConfirm, forkFieldYes),
		forkCtlStart: forkCtlForm(sess),
		forkCtlGoal:  forkCtlForm(sess, forkCtlGoalField, forkGoalA, forkCtlAction, forkGoalStopAct, forkFieldConfirm, forkFieldYes),
	}
	for route, form := range routes {
		if w := c.do(http.MethodPost, route, form, "", map[string]string{forkTestOrigin: consoleOrigin}); w.Code != http.StatusUnauthorized {
			t.Errorf("%s signed out: %d", route, w.Code)
		}
		bad := url.Values{}
		for k, v := range form {
			bad[k] = v
		}
		bad.Set(forkFieldCSRF, "zz-wrong")
		if w := c.do(http.MethodPost, route, bad, sess, map[string]string{forkTestOrigin: consoleOrigin}); w.Code != http.StatusForbidden {
			t.Errorf("%s wrong token: %d", route, w.Code)
		}
		if w := c.do(http.MethodPost, route, form, sess, map[string]string{forkTestOrigin: forkCtlBadOrigin}); w.Code != http.StatusForbidden {
			t.Errorf("%s cross-origin: %d", route, w.Code)
		}
	}
	for _, f := range []url.Values{
		forkCtlForm(sess, forkCtlGoalField, "zz-nogoal", forkCtlAction, forkGoalPauseAct),
		forkCtlForm(sess, forkCtlGoalField, forkGoalA, forkCtlAction, "zz-explode"),
		forkCtlForm(sess, forkCtlReason, strings.Repeat("x", forkCtlReasonMax+1)),
	} {
		route := forkCtlGoal
		if f.Get(forkCtlGoalField) == "" {
			route = forkCtlHalt
		}
		if w, _ := c.postJSON(route, f, sess); w.Code != http.StatusBadRequest {
			t.Errorf("%s %v: %d, want 400", route, f, w.Code)
		}
	}
	if h, _ := s.ForkHolds(); len(h) != 0 || forkRunState(t, s, task) != Working {
		t.Fatalf("a refused post changed something: holds %v, run %s", h, forkRunState(t, s, task))
	}
}

// Halt and goal stop answer a confirm (sessions, open PRs) first; with confirm=yes they run, answer the flash, and record
// the console's actor.
func TestForkControlPostConfirmAndRun(t *testing.T) {
	c, s, sess, task := controlRig(t)
	w, out := c.postJSON(forkCtlGoal, forkCtlForm(sess, forkCtlGoalField, forkGoalA, forkCtlAction, forkGoalStopAct), sess)
	conf, _ := out[forkPostConfirm].(map[string]any)
	body, _ := json.Marshal(conf)
	if w.Code != http.StatusOK || conf == nil || !strings.Contains(string(body), task) || !strings.Contains(string(body), forkPR) {
		t.Fatalf("goal stop confirm: %d %s", w.Code, w.Body.String())
	}
	if forkRunState(t, s, task) != Working {
		t.Fatal("the confirm step stopped the run")
	}

	_, out = c.postJSON(forkCtlHalt, forkCtlForm(sess), sess)
	if conf, _ := out[forkPostConfirm].(map[string]any); conf == nil || !strings.Contains(conf["text"].(string), "1 running session") || conf["danger"] != true || conf["action"] != forkCtlHalt {
		t.Fatalf("halt confirm: %v", out)
	}
	w, out = c.postJSON(forkCtlHalt, forkCtlForm(sess, forkFieldConfirm, forkFieldYes, forkFieldBack, "/tasks"), sess)
	if w.Code != http.StatusOK || out[forkPostOK] != true || out[forkPostFlash] != forkCtlFlashText[forkCtlFlashHalt] ||
		out[forkPostLocation] != "/tasks" || strings.Contains(strings.Join(w.Header().Values("Set-Cookie"), ";"), forkCtlFlashName) {
		t.Fatalf("halt: %d %v %v", w.Code, out, w.Header().Values("Set-Cookie"))
	}
	h := c.r.ForkHalted()
	if h == nil || h.By != consoleBy || forkRunState(t, s, task) == Working {
		t.Fatalf("halt not recorded as %s: %+v, run %s", consoleBy, h, forkRunState(t, s, task))
	}
	if n := len(c.changes()); n != 1 {
		t.Fatalf("audit rows: %d, want 1", n)
	}

	// the envelope carries the halt on every page
	var env map[string]any
	if err := json.Unmarshal(forkScreenEnvelope(t, c.h, obsPathTasks), &env); err != nil {
		t.Fatal(err)
	}
	ctl, _ := env["derived"].(map[string]any)[forkDerivedControl].(map[string]any)
	if halt, _ := ctl["halt"].(map[string]any); halt == nil || halt["by"] != consoleBy {
		t.Fatalf("derived.control: %v", ctl)
	}

	w, out = c.postJSON(forkCtlStart, forkCtlForm(sess), sess)
	if w.Code != http.StatusOK || out[forkPostFlash] != forkCtlFlashText[forkCtlFlashStart] || c.r.ForkHalted() != nil {
		t.Fatalf("start: %d %v", w.Code, out)
	}
	_, out = c.postJSON(forkCtlGoal, forkCtlForm(sess, forkCtlGoalField, forkGoalA, forkCtlAction, forkGoalPauseAct, forkFieldConfirm, forkFieldYes), sess)
	if hold, _ := s.ForkHold(HoldScopeGoal, forkGoalA); hold == nil || hold.By != consoleBy || !strings.Contains(out[forkPostFlash].(string), forkGoalA) {
		t.Fatalf("goal pause: %v %+v", out, hold)
	}
}

// The flash is a listed code: anything else, or request text in the goal part, gives no sentence.
func TestForkControlFlashCodes(t *testing.T) {
	if text, bad := forkCtlFlashOf(forkCtlFlashFailed); text != forkCtlStepsFailed || !bad {
		t.Fatalf("failed: %q %v", text, bad)
	}
	if text, bad := forkCtlFlashOf(forkGoalPauseAct + forkCtlFlashSep + forkGoalA); !strings.Contains(text, forkGoalA) || bad {
		t.Fatalf("pause: %q %v", text, bad)
	}
	for _, code := range []string{"zz-unknown", forkGoalPauseAct, forkGoalPauseAct + forkCtlFlashSep + "<b>x</b>", forkCtlFlashHalt + forkCtlFlashSep + forkGoalA} {
		if text, _ := forkCtlFlashOf(code); text != "" {
			t.Errorf("%q gave %q", code, text)
		}
	}
}
