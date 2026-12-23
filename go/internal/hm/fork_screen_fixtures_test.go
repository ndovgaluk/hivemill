package hm

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// The React screen tests (web/app/src/__tests__/screens) read envelopes the server really writes: this test saves
// them from upstream's work fixture (workRunner: goal G-1 in the DB, the summary logs) and fails when the server's
// answer drifts from the saved file. Rewrite them with FORK_SCREEN_FIXTURES_UPDATE=1.
const (
	forkFixtureDir    = "../../../web/app/src/fixtures"
	forkFixtureUpdate = "FORK_SCREEN_FIXTURES_UPDATE"
	// forkFixtureClock stands for the times the fixture writes at the real clock (the usage read, a blocker's since).
	forkFixtureClock  = "2026-01-02T12:00:00Z"
	forkFixtureWindow = time.Minute
)

// forkFixtureStable replaces every timestamp near the real clock with forkFixtureClock, so a saved fixture compares.
func forkFixtureStable(v any, real time.Time) any {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			x[k] = forkFixtureStable(e, real)
		}
	case []any:
		for i, e := range x {
			x[i] = forkFixtureStable(e, real)
		}
	case string:
		if ts, err := time.Parse(time.RFC3339, x); err == nil && ts.Sub(real).Abs() < forkFixtureWindow {
			return forkFixtureClock
		}
	}
	return v
}

var forkScreenFixtures = map[string]string{
	obsKindTasks:   "/tasks",
	obsKindGoals:   "/goals",
	obsKindGoal:    "/goal?g=G-1",
	obsKindProject: "/project?p=www",
}

// forkTaskFixtures are the task and session pages, from forkTaskRunner.
var forkTaskFixtures = map[string]string{
	"task":           "/task?k=box-a%2FT-5",
	"task-history":   "/task?k=box-a%2FT-5&view=history",
	"task-asks":      "/task?k=box-a%2FT-1&view=history",
	"task-foreign":   "/task?k=box-b%2FT-7&view=history",
	"session":        "/session?s=s-task-5",
	"session-tools":  "/session?s=s-task-5&view=tools",
	"session-nofile": "/session?s=s-j3",
}

// forkTaskTranscript is a short Claude Code transcript: a message, text, two tool calls (one failed) and a reply.
const forkTaskTranscript = `{"type":"user","timestamp":"2026-01-02T10:05:00Z","message":{"role":"user","content":"Make the queue drain in order"}}
{"type":"assistant","timestamp":"2026-01-02T10:05:02Z","message":{"role":"assistant","content":[{"type":"text","text":"Reading the queue first."},{"type":"tool_use","id":"tu1","name":"Read","input":{"file_path":"/repo/queue.go"}}]}}
{"type":"user","timestamp":"2026-01-02T10:05:03Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"tu1","content":"package queue"}]}}
{"type":"assistant","timestamp":"2026-01-02T10:06:00Z","message":{"role":"assistant","content":[{"type":"tool_use","id":"tu2","name":"Bash","input":{"command":"go test ./..."}}]}}
{"type":"user","timestamp":"2026-01-02T10:06:09Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"tu2","is_error":true,"content":"FAIL queue_test.go"}]}}
{"type":"assistant","timestamp":"2026-01-02T10:07:00Z","message":{"role":"assistant","content":[{"type":"text","text":"The empty queue case fails; fixing it."}]}}
`

// forkTaskRunner is the summary fixture plus T-5's run (upstream's TestTaskPageLayout events, a prompt, a priced
// session with a transcript) and T-7 from another machine's log (TestTaskPageOfAnotherMachinesTask).
func forkTaskRunner(t *testing.T) (*Runner, time.Time) {
	t.Helper()
	now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	r, s := summaryRunnerAt(t, now)
	if _, err := s.db.Exec(`INSERT INTO tasks(id,goal_id,title,spec,status,acceptance) VALUES('T-5','G-001','Queue drains in order','spec','failed','1. x. cmd:true => exit 0')`); err != nil {
		t.Fatal(err)
	}
	at := func(minAgo int) string { return now.Add(-time.Duration(minAgo) * time.Minute).Format(time.RFC3339) }
	prompts := filepath.Join(r.Env.StateDir(), "prompts", "T-5")
	if err := os.MkdirAll(prompts, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prompts, "001-first.txt"), []byte("Make the queue drain in order. Keep <order> stable."), 0o600); err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("the check fails on an empty queue; ", 12)
	writeEvents(t, r.Log.Path,
		ev(at(119), "session.started", "T-5", "G-1", "www", "s-task-5", "task", nil),
		ev(at(118), "prompt.sent", "T-5", "G-1", "www", "s-task-5", "task", map[string]any{"kind": "first", "path": "prompts/T-5/001-first.txt"}),
		cost(ev(at(55), "session.ended", "T-5", "G-1", "www", "s-task-5", "task", nil), 1.25, 12000, 3400),
		ev(at(50), "task.dispatched", "T-5", "G-1", "www", "", "", nil),
		ev(at(10), "gate.blocked", "T-5", "G-1", "www", "s-task-5", "task", map[string]any{"problems": []any{long}}))
	dir := filepath.Join(r.Env.UserHome, ".claude", "projects", "proj")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "s-task-5.jsonl"), []byte(forkTaskTranscript), 0o644); err != nil {
		t.Fatal(err)
	}
	var evs []Event
	for _, e := range []Event{
		ev(at(30), "task.dispatched", "T-7", "G-9", "api", "", "", nil),
		ev(at(30), "prompt.sent", "T-7", "G-9", "api", "", "task", map[string]any{"kind": "first", "path": "prompts/T-7/001-first.txt"}),
	} {
		e.Machine = "box-b"
		evs = append(evs, e)
	}
	writeEvents(t, filepath.Join(r.Env.ObsDir(), "box-b", "events.jsonl"), evs...)
	return r, now
}

func forkScreenEnvelope(t *testing.T, h http.Handler, route string, sess ...string) []byte {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, forkTwin(route), nil)
	if len(sess) > 0 { // signed in: a settings page is read at its own address, where the session cookie is sent
		req = httptest.NewRequest(http.MethodGet, route, nil)
		req.Header.Set("Accept", forkJSONType)
		req.AddCookie(&http.Cookie{Name: consoleCookie, Value: sess[0]})
	}
	req.Host = forkTestHost
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("%s: %d %.300s", route, w.Code, w.Body.String())
	}
	var v any
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	b, err := json.MarshalIndent(forkFixtureStable(v, time.Now()), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if len(sess) > 0 { // the form token is drawn per session
		b = bytes.ReplaceAll(b, []byte(csrfToken(sess[0])), []byte(forkFixtureCSRF))
	}
	return append(b, '\n')
}

// forkOverviewFixtures are Home's tabs, the board (plain, all stages, a task's panel), machines, limits and the hub
// page, from upstream's summary runner with one peer factory (TestHubPageOnAFactoryAndAlone).
var forkOverviewFixtures = map[string]string{
	"home":         "/",
	"home-act":     "/?tab=activity",
	"home-results": "/?tab=results",
	"board":        "/board",
	"board-all":    "/board?view=all",
	"board-panel":  "/board?t=box-a%2FT-4",
	"machines":     "/machines",
	"limits":       "/limits",
	"hub":          "/all",
}

// The temp home and the runner id a fresh home draws differ per run: the saved envelopes name placeholders.
var (
	forkFixtureHome   = regexp.MustCompile(`/[^"]*?/TestForkScreenFixtures[^/"]*/[0-9]+`)
	forkFixtureRunner = regexp.MustCompile(`r-[0-9a-f]{12}`)
)

const (
	forkFixtureCSRF       = "csrf-fixture" // stands for the session's form token
	forkFixtureHomeText   = "/home/user/trial"
	forkFixtureRunnerText = "r-000000000000"
)

// forkPeerURL stands for the peer test server's random address in the saved envelopes.
const forkPeerURL = "http://peer.example"

// forkInsightsFixtures are the Flow (overview and timing), Quality, Spend (two groupings) and Changelog (two
// groupings) pages, from forkInsightsRunner.
var forkInsightsFixtures = map[string]string{
	"flow":           "/flow",
	"flow-timing":    "/flow?view=timing&sort=total&dir=asc",
	"quality":        "/quality",
	"spend":          "/spend",
	"spend-task":     "/spend?by=task",
	"changelog":      "/changelog",
	"changelog-goal": "/changelog?group=goal",
}

// forkInsightsRunner is upstream's obs fixture (obsFixture: two machines' logs over nine days) at the day after its
// newest event, so the logs need no date shift and the saved envelopes keep their days.
func forkInsightsRunner(t *testing.T) (*Runner, time.Time) {
	t.Helper()
	r, _ := testRunner(t, "")
	emptyObsTranscripts(t, r)
	r.Log.Machine = "box-a"
	box := filepath.Join("box-b", "events.jsonl")
	for name, dst := range map[string]string{"events.jsonl": r.Log.Path, box: filepath.Join(r.Env.ObsDir(), box)} {
		b, err := os.ReadFile(filepath.Join("testdata", "obs_fixture", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return r, time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
}

// forkSettingsFixtures are every settings page signed in; forkSettingsOutFixtures the same pages signed out (read only,
// the sign-in hint), from upstream's test runner with its project on and one secret stored.
var forkSettingsFixtures = map[string]string{}

var forkSettingsOutFixtures = map[string]string{}

func init() {
	for _, tab := range []string{"limits", "projects", "agents", "models", "review", "machines", "skills", "mcp", "search",
		"audit", "guardrails", "keys", "notifications"} {
		forkSettingsFixtures["settings-"+tab] = forkSetPath + tab
		forkSettingsOutFixtures["settings-"+tab+"-out"] = forkSetPath + tab
	}
	forkSettingsFixtures["settings-search-q"] = "/settings/search?q=stuck"
	forkSettingsFixtures["settings-fork"] = forkSettingsPath
	forkSettingsOutFixtures["settings-fork-out"] = forkSettingsPath
	forkSettingsFixtures["settings-files"] = forkFilesPath     // HM-173
	forkSettingsFixtures["settings-builtin"] = forkBuiltinPath // HM-174
}

const (
	forkFixtureAda   = "ada"
	forkFixtureUsers = "settings-users"
)

// forkSettingsRunner is upstream's test runner with project www on and one secret set, at a fixed clock.
func forkSettingsRunner(t *testing.T) (*Runner, time.Time) {
	t.Helper()
	r, _ := testRunner(t, "")
	r.Log.Machine = "box-a" // not the host's own name: the fixtures are tracked files
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	if err := r.Store.SetCfg("projects", "www"); err != nil {
		t.Fatal(err)
	}
	if err := SetSecret(r.Env, forkTestEnvName, forkTestEnvValue, now); err != nil {
		t.Fatal(err)
	}
	// The keys page shows the secret file's mtime: pin it to the fixture clock so the envelope does not follow the wall clock.
	p, err := fileStore{dir: SecretDir(r.Env.UserHome)}.path(forkTestEnvName)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, now, now); err != nil {
		t.Fatal(err)
	}
	return r, now
}

func TestForkScreenFixtures(t *testing.T) {
	// Pages write some times in the machine's zone (localWhen, the envelope's tz offset): fix it so CI in UTC and a desk agree.
	saved := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = saved })
	t.Run("settings", func(t *testing.T) {
		r, now := forkSettingsRunner(t)
		forkCheckFixtures(t, r, now, forkSettingsOutFixtures, "")
		forkCheckFixtures(t, r, now, forkSettingsFixtures, "", true)
	})
	t.Run("users", func(t *testing.T) { // HM-181: ada super admin, bob admin and disabled; signed in by the owner's link
		r, now := forkSettingsRunner(t)
		for _, u := range [][2]string{{forkFixtureAda, ForkRoleSuper}, {forkUsersBob, ForkRoleAdmin}} {
			if err := ForkUserAdd(r.Env, u[0], u[1], forkUsersBobPass, now); err != nil {
				t.Fatal(err)
			}
		}
		_ = forkUsersUpdate(ConsoleDir(r.Env), func(us *[]forkUser) bool { (*us)[forkFindUser(*us, forkUsersBob)].Disabled = true; return true })
		forkCheckFixtures(t, r, now, map[string]string{forkFixtureUsers: forkUsersPath}, "", true)
	})
	t.Run("work", func(t *testing.T) {
		r, now := workRunner(t)
		forkCheckFixtures(t, r, now, forkScreenFixtures, "")
	})
	t.Run("task", func(t *testing.T) {
		r, now := forkTaskRunner(t)
		forkCheckFixtures(t, r, now, forkTaskFixtures, "")
	})
	t.Run("insights", func(t *testing.T) {
		r, now := forkInsightsRunner(t)
		forkCheckFixtures(t, r, now, forkInsightsFixtures, "")
	})
	t.Run("overview", func(t *testing.T) {
		now := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
		peer := peerServer(t, "Pilot", nil, func(sum *Summary) { sum.Now = now })
		r, s := summaryRunnerAt(t, now)
		if err := s.SetCfg("obs_peers", peer.URL); err != nil {
			t.Fatal(err)
		}
		forkCheckFixtures(t, r, now, forkOverviewFixtures, peer.URL)
	})
}

func forkCheckFixtures(t *testing.T, r *Runner, now time.Time, routes map[string]string, peer string, signed ...bool) {
	hh, err := r.ObsHandler()
	if err != nil {
		t.Fatal(err)
	}
	hh.(*obsServer).now = func() time.Time { return now }
	var sess []string
	if len(signed) > 0 && signed[0] {
		sess = append(sess, forkFixtureLogin(t, r, hh, now))
	}
	hh.(*obsServer).warmUsages() // the transcript read runs in the background: wait for it, or cost cells vary by run
	waitUsageRefresh(t, hh.(*obsServer))
	if hub := hh.(*obsServer).hub; hub != nil { // the hub page never waits for a peer: ask once, then wait for the answer
		hub.now = func() time.Time { return now }
		forkScreenEnvelope(t, hh, "/all")
		hub.wait()
	}
	for _, route := range routes { // a page may start its own background read (spend's polling estimate): start them all, then wait
		forkScreenEnvelope(t, hh, route, sess...)
	}
	waitPollingReads(t, hh.(*obsServer))
	waitUsageRefresh(t, hh.(*obsServer))
	for kind, route := range routes {
		got := forkScreenEnvelope(t, hh, route, sess...)
		if peer != "" {
			got = bytes.ReplaceAll(got, []byte(peer), []byte(forkPeerURL))
		}
		got = forkFixtureHome.ReplaceAll(got, []byte(forkFixtureHomeText))
		got = forkFixtureRunner.ReplaceAll(got, []byte(forkFixtureRunnerText))
		path := filepath.Join(filepath.FromSlash(forkFixtureDir), kind+".json")
		if os.Getenv(forkFixtureUpdate) != "" {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, got, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%v: run with %s=1", err, forkFixtureUpdate)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s: the server's envelope differs from %s: run with %s=1 and check the screen tests", route, path, forkFixtureUpdate)
		}
	}
}

// forkFixtureLogin signs in through a fresh one-time link at the fixture clock and returns the session cookie's value.
func forkFixtureLogin(t *testing.T, r *Runner, h http.Handler, now time.Time) string {
	t.Helper()
	tok, err := ConsoleLogin(r.Env, now)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/settings/login?t="+url.QueryEscape(tok), nil)
	req.Host = forkTestHost
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	for _, ck := range w.Result().Cookies() {
		if ck.Name == consoleCookie {
			return ck.Value
		}
	}
	t.Fatalf("fixture login: %d, no session cookie", w.Code)
	return ""
}
