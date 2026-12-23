package hm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// The JSON answers of console posts (fork_post_json.go), through the real handler: the checks and the writes are
// upstream's; only the answer's form changes.

const (
	forkTestOrigin   = "Origin"
	forkTestAccept   = "Accept"
	forkTestCapGroup = "capacity"
	forkTestCapKey   = "max_concurrent"
	forkTestWaitKey  = "max_waiting"
	forkTestRetryKey = "retry_max"
)

// postJSON is a same-origin form POST that asks for JSON.
func (c *consoleRig) postJSON(target string, form url.Values, sess string, hdr ...map[string]string) (*httptest.ResponseRecorder, map[string]any) {
	c.t.Helper()
	h := map[string]string{forkTestOrigin: consoleOrigin, forkTestAccept: forkJSONType}
	for _, m := range hdr {
		for k, v := range m {
			h[k] = v
		}
	}
	w := c.do(http.MethodPost, target, form, sess, h)
	if ct := w.Header().Get("Content-Type"); ct != forkJSONType {
		c.t.Fatalf("%s: content type %q, want JSON: %s", target, ct, w.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		c.t.Fatalf("%s: %v: %s", target, err, w.Body.String())
	}
	return w, out
}

func forkCapForm(sess, v string) url.Values {
	return url.Values{forkFieldCSRF: {csrfToken(sess)}, "group": {forkTestCapGroup}, forkTestCapKey: {v}, forkTestWaitKey: {Defaults[forkTestWaitKey]}}
}

func TestForkPostJSONSuccess(t *testing.T) {
	c := newConsoleRig(t)
	sess := c.login()
	w, out := c.postJSON("/settings/limits", forkCapForm(sess, "1"), sess)
	if w.Code != http.StatusOK || out[forkPostOK] != true || out[forkPostLocation] != "/settings/limits?saved=1#lim-capacity" ||
		out[forkPostFlash] != savedLine("1") || w.Header().Get("Location") != "" {
		t.Fatalf("save: %d %v", w.Code, out)
	}
	if got := c.r.Store.Cfg(forkTestCapKey); got != "1" {
		t.Fatalf("%s = %q, want 1", forkTestCapKey, got)
	}
	if n := len(c.changes()); n != 1 {
		t.Fatalf("console.change events: %d, want 1: the audit is upstream's", n)
	}
	// A flash cookie page: the words are upstream's, and the cookie is still set for the next page.
	form := url.Values{forkFieldCSRF: {csrfToken(sess)}, "op": {"set"}, "name": {forkTestEnvName}, "value": {forkTestEnvValue}}
	w, out = c.postJSON("/settings/keys", form, sess)
	if out[forkPostOK] != true || !strings.HasPrefix(out[forkPostFlash].(string), "Saved the secret "+forkTestEnvName+".") ||
		strings.Contains(w.Body.String(), forkTestEnvValue) {
		t.Fatalf("secret save: %v", out)
	}
	set := false
	for _, ck := range w.Result().Cookies() {
		set = set || ck.Name == setFlashCookie && ck.Value != ""
	}
	if !set {
		t.Error("the flash cookie is not set for the next page")
	}
}

func TestForkPostJSONValidation(t *testing.T) {
	c := newConsoleRig(t)
	sess := c.login()
	before := c.r.Store.Cfg(forkTestRetryKey)
	w, out := c.postJSON("/settings/limits", url.Values{forkFieldCSRF: {csrfToken(sess)}, forkTestRetryKey: {"9"}}, sess)
	if w.Code != http.StatusUnprocessableEntity || out[forkPostOK] != false || out[forkPostStatus] != float64(http.StatusUnprocessableEntity) ||
		out[forkPostError] != forkPostInvalid {
		t.Fatalf("raising %s: %d %v", forkTestRetryKey, w.Code, out)
	}
	if c.r.Store.Cfg(forkTestRetryKey) != before || len(c.changes()) != 0 {
		t.Fatal("a refused value was stored")
	}
	// The re-rendered page's envelope carries the entered value and the field's error.
	page, _ := json.Marshal(out[forkPostPage])
	var env struct {
		Signed bool
		Page   struct{ Console consoleView }
	}
	if err := json.Unmarshal(page, &env); err != nil {
		t.Fatal(err)
	}
	var row *consoleRow
	for _, g := range env.Page.Console.Groups {
		for i := range g.Rows {
			if g.Rows[i].Key == forkTestRetryKey {
				row = &g.Rows[i]
			}
		}
	}
	if !env.Signed || row == nil || row.Value != "9" || !strings.Contains(row.Err, "only tightens") {
		t.Fatalf("page envelope: signed %v row %+v", env.Signed, row)
	}
}

func TestForkPostJSONConfirm(t *testing.T) {
	c := newConsoleRig(t)
	sess := c.login()
	form := url.Values{forkFieldCSRF: {csrfToken(sess)}, "role": {"task"}, "model": {"claude-opus-5-5"}, "effort": {Defaults["effort"]}}
	w, out := c.postJSON("/settings/agents", form, sess)
	cf, _ := out[forkPostConfirm].(map[string]any)
	if w.Code != http.StatusOK || out[forkPostOK] != false || cf == nil || cf["title"] != "Change 1 agent setting?" || cf["action"] != "/settings/agents" {
		t.Fatalf("first post: %d %v", w.Code, out)
	}
	if c.r.Store.Cfg("model") != Defaults["model"] || len(c.changes()) != 0 {
		t.Fatal("the confirm step saved the change")
	}
	// The app posts the confirm's fields again with its token.
	again := url.Values{forkFieldCSRF: {csrfToken(sess)}}
	for k, v := range cf["fields"].(map[string]any) {
		again.Set(k, v.(string))
	}
	if again.Get(forkFieldConfirm) != forkFieldYes {
		t.Fatalf("confirm fields: %v", again)
	}
	w, out = c.postJSON("/settings/agents", again, sess)
	if out[forkPostOK] != true || out[forkPostLocation] != "/settings/agents#agent-task" || c.r.Store.Cfg("model") != "claude-opus-5-5" {
		t.Fatalf("confirmed: %d %v model %q", w.Code, out, c.r.Store.Cfg("model"))
	}
}

func TestForkPostJSONRefusals(t *testing.T) {
	c := newConsoleRig(t)
	sess := c.login()
	for name, tc := range map[string]struct {
		form url.Values
		sess string
		hdr  map[string]string
		code int
	}{
		"no session":     {forkCapForm("x", "1"), "", nil, http.StatusUnauthorized},
		"wrong token":    {url.Values{forkFieldCSRF: {csrfToken("other")}, forkTestCapKey: {"1"}}, sess, nil, http.StatusForbidden},
		"cross origin":   {forkCapForm(sess, "1"), sess, map[string]string{forkTestOrigin: "http://evil.example"}, http.StatusForbidden},
		"cross site":     {forkCapForm(sess, "1"), sess, map[string]string{"Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		"reserved key":   {url.Values{forkFieldCSRF: {csrfToken(sess)}, "weekly_budget_usd": {"1"}, forkTestCapKey: {"1"}}, sess, nil, http.StatusForbidden},
		"no such action": {url.Values{forkFieldCSRF: {csrfToken(sess)}}, sess, nil, http.StatusNotFound},
	} {
		target := "/settings/limits"
		if name == "no such action" {
			target = "/act/anything"
		}
		w, out := c.postJSON(target, tc.form, tc.sess, tc.hdr)
		if w.Code != tc.code || out[forkPostOK] != false || out[forkPostStatus] != float64(tc.code) || out[forkPostError] == "" {
			t.Errorf("%s: %d %v, want %d", name, w.Code, out, tc.code)
		}
	}
	// A JSON body is not a form: the token is not found, so it is refused.
	req := httptest.NewRequest(http.MethodPost, "/settings/limits", strings.NewReader(`{"csrf":"`+csrfToken(sess)+`","max_concurrent":"1"}`))
	req.Host, req.RemoteAddr = "127.0.0.1:7461", "192.0.2.7:51000"
	req.Header.Set("Content-Type", forkJSONType)
	req.Header.Set(forkTestOrigin, consoleOrigin)
	req.Header.Set(forkTestAccept, forkJSONType)
	req.AddCookie(&http.Cookie{Name: consoleCookie, Value: sess})
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden || w.Header().Get("Content-Type") != forkJSONType {
		t.Errorf("JSON body: %d %s", w.Code, w.Body.String())
	}
	if c.r.Store.Cfg(forkTestCapKey) == "1" || c.r.Store.Cfg("weekly_budget_usd") == "1" || len(c.changes()) != 0 {
		t.Fatal("a refused post changed the config")
	}
}

func TestForkPostFormUnchanged(t *testing.T) {
	c := newConsoleRig(t)
	sess := c.login()
	w := c.post("/settings/limits", forkCapForm(sess, "1"), sess)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/settings/limits?saved=1#lim-capacity" {
		t.Fatalf("form save: %d %q", w.Code, w.Header().Get("Location"))
	}
	w = c.post("/settings/limits", url.Values{forkFieldCSRF: {csrfToken(sess)}, forkTestRetryKey: {"9"}}, sess)
	if w.Code != http.StatusUnprocessableEntity || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("form refusal: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	w = c.post("/settings/agents", url.Values{forkFieldCSRF: {csrfToken(sess)}, "role": {"task"}, "model": {"claude-opus-5-5"}, "effort": {Defaults["effort"]}}, sess)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Change 1 agent setting?") {
		t.Fatalf("form confirm: %d", w.Code)
	}
	if w := c.post("/settings/limits", url.Values{forkTestCapKey: {"2"}}, ""); w.Code != http.StatusUnauthorized ||
		!strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") {
		t.Fatalf("form 401: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
}
