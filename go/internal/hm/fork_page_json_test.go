package hm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

const (
	forkTestSecretName  = "FORK_TEST_KEY"
	forkTestSecretValue = "fork-secret-value-4711"
	forkBadRange        = "?from=wrong&to=2026-02-01"
)

// forkTwin is the twin address of a page route and query.
func forkTwin(route string) string { return forkPagePrefix + route }

func forkDo(t *testing.T, h http.Handler, method, target string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	req.Host = forkTestHost
	for _, c := range cookies {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

// forkEnvelope reads a twin answer: JSON content type and a body that decodes.
func forkEnvelope(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	if ct := w.Header().Get("Content-Type"); ct != forkJSONType {
		t.Fatalf("content type %q, body %.200s", ct, w.Body.String())
	}
	var env map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("body does not decode: %v: %.200s", err, w.Body.String())
	}
	return env
}

// forkDig walks decoded JSON by object keys and array indexes; nil when a step is missing.
func forkDig(v any, path ...any) any {
	for _, p := range path {
		switch k := p.(type) {
		case string:
			m, _ := v.(map[string]any)
			v = m[k]
		case int:
			a, _ := v.([]any)
			if k >= len(a) {
				return nil
			}
			v = a[k]
		}
	}
	return v
}

func TestForkPageJSONEveryPage(t *testing.T) {
	h := obsFixtureHandler(t)
	routes := forkPageRoutes()
	if len(routes) < 20 {
		t.Fatalf("only %d page routes: %v", len(routes), routes)
	}
	for _, r := range routes {
		w := forkDo(t, h, http.MethodGet, forkTwin(r))
		env := forkEnvelope(t, w)
		if loc, _ := forkDig(env, forkRedirectKey).(string); w.Code == http.StatusSeeOther {
			// a page that answers a redirect (/goal without g) points at another page's twin
			if !strings.HasPrefix(loc, forkPagePrefix+forkPathRoot) || w.Header().Get("Location") != loc {
				t.Errorf("%s: redirect to %q", r, loc)
			}
			continue
		}
		if forkDig(env, "api") != float64(ForkPageAPI) || forkDig(env, "kind") == "" || forkDig(env, "kind") == nil ||
			forkDig(env, "page") == nil || forkDig(env, "derived") == nil {
			t.Errorf("%s: %d, envelope %.300s", r, w.Code, w.Body.String())
		}
		if forkDig(env, "path") != r {
			t.Errorf("%s: path %v", r, forkDig(env, "path"))
		}
	}
	// the views behind a query hold other structs (panel, run view, investigation, agents table, timing): all encode
	for _, q := range []string{"/board?t=box-a/T-107", "/task?k=box-a/T-107", "/task?k=box-a/T-107&view=investigate",
		"/task?k=box-a/T-107&view=history", "/machines?agents=all", "/flow?view=timing", "/spend?by=task", "/tasks?view=investigate",
		"/changelog?group=goal", "/quality?group=goal", "/?tab=look", "/?tab=results", "/project?p=demo-app"} {
		w := forkDo(t, h, http.MethodGet, forkTwin(q))
		if env := forkEnvelope(t, w); w.Code != http.StatusOK || forkDig(env, "page") == nil {
			t.Errorf("%s: %d %.200s", q, w.Code, w.Body.String())
		}
	}
	// HEAD answers the headers only
	if w := forkDo(t, h, http.MethodHead, forkTwin("/tasks")); w.Code != http.StatusOK || w.Body.Len() != 0 ||
		w.Header().Get("Content-Type") != forkJSONType {
		t.Errorf("HEAD: %d %q %d bytes", w.Code, w.Header().Get("Content-Type"), w.Body.Len())
	}
	// the page itself is unchanged: still HTML
	if ct := forkDo(t, h, http.MethodGet, "/tasks").Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("/tasks answers %q", ct)
	}
}

func TestForkPageJSONMatchesPage(t *testing.T) {
	h := obsFixtureHandler(t)
	twin := func(route string) map[string]any {
		t.Helper()
		w := forkDo(t, h, http.MethodGet, forkTwin(route))
		if w.Code != http.StatusOK {
			t.Fatalf("%s: %d %.300s", route, w.Code, w.Body.String())
		}
		return forkEnvelope(t, w)
	}
	inPage := func(route, want string) {
		t.Helper()
		if want == "" {
			t.Fatalf("%s: nothing to look for", route)
		}
		if body := forkDo(t, h, http.MethodGet, route).Body.String(); !strings.Contains(body, want) {
			t.Errorf("%s: %q is in the JSON but not on the page", route, want)
		}
	}
	tasks := twin("/tasks")
	// TaskRow carries JSON tags: the twin keeps upstream's encoding of a tagged struct as it is
	key, _ := forkDig(tasks, "page", "TasksPg", "Groups", 0, "Rows", 0, "key").(string)
	id, _ := forkDig(tasks, "page", "TasksPg", "Groups", 0, "Rows", 0, "task").(string)
	inPage("/tasks", id)

	goals := twin("/goals?show=all")
	gid, _ := forkDig(goals, "page", "GoalsPg", "Open", 0, "id").(string)
	if gid == "" {
		gid, _ = forkDig(goals, "page", "GoalsPg", "Done", 0, "id").(string)
	}
	goalQ := "/goal?g=" + url.QueryEscape(gid)
	// GoalRow is embedded and tagged, so its fields sit on GoalPg itself; the fixture's goals have no title
	got0, _ := forkDig(twin(goalQ), "page", "GoalPg", "id").(string)
	if got0 != gid {
		t.Errorf("goal twin holds %q, want %q", got0, gid)
	}
	inPage(goalQ, gid)

	task := twin("/task?k=" + url.QueryEscape(key))
	sid, _ := forkDig(task, "page", "Sessions", 0, "id").(string)
	sessQ := "/session?s=" + url.QueryEscape(sid)
	got, _ := forkDig(twin(sessQ), "page", "Session", "id").(string)
	if got != sid {
		t.Errorf("session twin holds %q, want %q", got, sid)
	}
	inPage(sessQ, sid)

	lim := twin("/settings/limits")
	setting, _ := forkDig(lim, "page", "Console", "Groups", 0, "Rows", 0, "Key").(string)
	inPage("/settings/limits", setting)
	if forkDig(lim, "nav", "primary", 0, "Label") == nil {
		t.Errorf("no primary navigation: %v", forkDig(lim, "nav"))
	}
}

func TestForkPageJSONStatus(t *testing.T) {
	h := obsFixtureHandler(t)
	// accept: a page's own status comes through, as JSON
	if w := forkDo(t, h, http.MethodGet, "/tasks"+forkBadRange); w.Code != http.StatusBadRequest {
		t.Fatalf("the page itself answers %d for a bad range", w.Code)
	}
	if w := forkDo(t, h, http.MethodGet, forkTwin("/tasks"+forkBadRange)); w.Code != http.StatusBadRequest {
		t.Errorf("bad range: %d", w.Code)
	} else if env := forkEnvelope(t, w); forkDig(env, "page", "RangeErr") == "" {
		t.Errorf("bad range: no RangeErr in %.300s", w.Body.String())
	}
	// reject: whatever is not a page is a 404 "not a page", and never reaches the route behind the prefix
	for _, p := range []string{"/nope", "", "/api/obs/v1/summary", "/assets/obs/app.css", "/act/answer", "/settings/login?t=x",
		"/settings/logout", "/settings"} {
		w := forkDo(t, h, http.MethodGet, forkTwin(p))
		if env := forkEnvelope(t, w); w.Code != http.StatusNotFound || forkDig(env, forkErrorKey) != forkNotAPage {
			t.Errorf("%q: %d %.200s", p, w.Code, w.Body.String())
		}
	}
	// reject: a write through the twin is refused before any console code runs
	for _, p := range []string{"/settings/limits", "/act/answer", "/tasks"} {
		if w := forkDo(t, h, http.MethodPost, forkTwin(p)); w.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST %s: %d", p, w.Code)
		}
	}
	// a path that only starts like the prefix is not a twin
	if w := forkDo(t, h, http.MethodGet, forkPagePrefix+"x/tasks"); w.Header().Get("Content-Type") == forkJSONType {
		t.Errorf("prefix look-alike answered JSON: %d", w.Code)
	}
}

func TestForkPageJSONSecrets(t *testing.T) {
	c := newConsoleRig(t)
	if err := SetSecret(c.r.Env, forkTestSecretName, forkTestSecretValue, time.Now()); err != nil {
		t.Fatal(err)
	}
	keys := forkTwin("/settings/keys")
	out := forkDo(t, c.h, http.MethodGet, keys)
	env := forkEnvelope(t, out)
	if forkDig(env, "signed") != false || forkDig(env, "csrf") != nil {
		t.Errorf("signed out: signed %v, csrf %v", forkDig(env, "signed"), forkDig(env, "csrf"))
	}
	sess := c.login()
	sessCookie := &http.Cookie{Name: consoleCookie, Value: sess}
	formCookie := &http.Cookie{Name: consoleFormCookie, Value: csrfToken(sess)}
	page := c.do(http.MethodGet, "/settings/keys", nil, sess, nil).Body.String()
	for name, ck := range map[string]*http.Cookie{"session cookie": sessCookie, "form cookie": formCookie} {
		w := forkDo(t, c.h, http.MethodGet, keys, ck)
		body := w.Body.String()
		env := forkEnvelope(t, w)
		if forkDig(env, "signed") != true || forkDig(env, "csrf") != csrfToken(sess) {
			t.Errorf("%s: signed %v, csrf %v", name, forkDig(env, "signed"), forkDig(env, "csrf"))
		}
		if strings.Contains(body, forkTestSecretValue) {
			t.Errorf("%s: the secret's value is in the JSON", name)
		}
		// the form cookie alone signs the envelope, not upstream's settings view (it reads the session cookie)
		if ck == sessCookie && (!strings.Contains(body, forkTestSecretName) || !strings.Contains(page, forkTestSecretName)) {
			t.Errorf("%s: the secret's name is missing (page has it: %v)", name, strings.Contains(page, forkTestSecretName))
		}
	}
	if strings.Contains(page, forkTestSecretValue) {
		t.Fatal("the HTML page shows the secret's value")
	}
	// reject: a made-up form token does not sign in
	bad := &http.Cookie{Name: consoleFormCookie, Value: strings.Repeat("0", 64)}
	if env := forkEnvelope(t, forkDo(t, c.h, http.MethodGet, keys, bad)); forkDig(env, "signed") != false {
		t.Errorf("a made-up form token signed in")
	}
}

// TestForkSettingsJSONAtOwnAddress: a settings page asked for JSON at its own address answers the envelope and sees
// the session cookie; without the Accept header, or for a page outside /settings, the HTML stays.
func TestForkSettingsJSONAtOwnAddress(t *testing.T) {
	c := newConsoleRig(t)
	sess := c.login()
	accept := map[string]string{"Accept": forkJSONType}
	w := c.do(http.MethodGet, "/settings/limits", nil, sess, accept)
	env := forkEnvelope(t, w)
	if w.Code != http.StatusOK || forkDig(env, "page", "Console", "Signed") != true || forkDig(env, "signed") != true ||
		forkDig(env, "csrf") != csrfToken(sess) {
		t.Errorf("signed settings JSON: %d, Console.Signed %v, signed %v", w.Code, forkDig(env, "page", "Console", "Signed"), forkDig(env, "signed"))
	}
	if ct := c.do(http.MethodGet, "/settings/limits", nil, sess, nil).Header().Get("Content-Type"); ct == forkJSONType {
		t.Error("no Accept header: the page answered JSON")
	}
	for _, p := range []string{"/tasks", "/settings/login?t=x"} {
		if ct := c.do(http.MethodGet, p, nil, "", accept).Header().Get("Content-Type"); ct == forkJSONType {
			t.Errorf("%s with Accept JSON answered JSON", p)
		}
	}
	// a redirect at the own address stays there: fetch follows it with the same Accept header
	if w := c.do(http.MethodGet, "/settings/limits?sort=x", nil, "", accept); w.Code != http.StatusOK {
		t.Errorf("limits with a query: %d", w.Code)
	}
}

// TestForkSessionCookieReachesAct: the session cookie is set for /settings and for /act, so upstream's /act posts see
// the session; every other page sees only the form cookie (path /).
func TestForkSessionCookieReachesAct(t *testing.T) {
	c := newConsoleRig(t)
	tok, err := ConsoleLogin(c.r.Env, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	w := c.do(http.MethodGet, "/settings/login?t="+url.QueryEscape(tok), nil, "", nil)
	paths := map[string][]string{}
	for _, ck := range w.Result().Cookies() {
		paths[ck.Name] = append(paths[ck.Name], ck.Path)
	}
	if got := strings.Join(paths[consoleCookie], " "); got != forkSettings+" /act" {
		t.Errorf("session cookie paths %q", got)
	}
	if got := strings.Join(paths[consoleFormCookie], " "); got != forkPathRoot {
		t.Errorf("form cookie paths %q", got)
	}
}

// TestForkJSONEncodeFailure: a value JSON cannot hold answers 500 {"error":"encode"}, never half a body.
func TestForkJSONEncodeFailure(t *testing.T) {
	w := httptest.NewRecorder()
	forkJSON(w, httptest.NewRequest(http.MethodGet, forkTwin("/tasks"), nil), http.StatusOK, map[string]any{"c": make(chan int)})
	if env := forkEnvelope(t, w); w.Code != http.StatusInternalServerError || forkDig(env, forkErrorKey) != "encode" {
		t.Errorf("%d %s", w.Code, w.Body.String())
	}
}
