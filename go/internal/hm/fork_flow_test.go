package hm

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The flow payload of one task (HM-116). Ported from main's tests/test_web_flow_api.py and test_web_flow_workflow.py
// where they apply; each test names its source. Not ported, with the reason:
//   - test_web_flow_api goal scope, children, totals, cost and tokens: later waves (HM-117, HM-118).
//   - test_web_flow_api messages and verdicts rowids: the Go runner has no messages or verdicts tables; events are
//     numbered by their place in the task's trace.
//   - test_web_flow_workflow engine kinds (simple, medium, huge) and CI modes: fork_flow_engine_test.go (HM-145).

const (
	flowTestFixture  = "flow-runner-task.json"
	flowTestPrompt   = "Make the queue drain in order."
	flowTestRunning  = "box-a/T-2"
	flowTestMerged   = "box-a/T-1"
	flowTestHeld     = "box-a/T-3"
	flowTestTermsKey = "scrub_terms_file"
	flowTestModel    = "claude-sonnet-5-5"
	flowTestProject  = "proj"
)

var flowTestNow = time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)

// flowFixture is a runner with three tasks: T-1 blocked twice, rejected once and merged; T-2 blocked twice and still
// running in CI with a prompt; T-3 red in CI and held. T-9 is another factory's.
func flowFixture(t *testing.T) (*Runner, *obsServer) {
	t.Helper()
	r, _ := testRunner(t, "")
	emptyObsTranscripts(t, r)
	r.Log.Machine = "box-a"
	at := func(minAgo int) string {
		return flowTestNow.Add(-time.Duration(minAgo) * time.Minute).Format(time.RFC3339)
	}
	prompts := filepath.Join(r.Env.StateDir(), "prompts", "T-2")
	if err := os.MkdirAll(prompts, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prompts, "001-first.txt"), []byte(flowTestPrompt), 0o600); err != nil {
		t.Fatal(err)
	}
	pr := map[string]any{"pr": "https://github.com/example/demo/pull/11"}
	writeEvents(t, r.Log.Path,
		ev(at(300), flowEvDispatched, "T-1", "G-1", "www", "", "", nil),
		ev(at(299), flowEvStarted, "T-1", "G-1", "www", "s-1", flowRoleTask, nil),
		ev(at(280), flowEvBlocked, "T-1", "G-1", "www", "s-1", flowRoleTask, map[string]any{"problems": []any{"no tests"}}),
		ev(at(270), flowEvBlocked, "T-1", "G-1", "www", "s-1", flowRoleTask, map[string]any{"problems": []any{"no tests"}}),
		ev(at(260), flowEvPassed, "T-1", "G-1", "www", "s-1", flowRoleTask, pr),
		ev(at(250), flowEvStarted, "T-1", "G-1", "www", "s-1j", flowRoleJudge, nil),
		ev(at(245), flowEvVerdict, "T-1", "G-1", "www", "s-1j", flowRoleJudge, map[string]any{"verdict": "REJECT"}),
		ev(at(244), flowEvEnded, "T-1", "G-1", "www", "s-1j", flowRoleJudge, nil),
		ev(at(230), flowEvPassed, "T-1", "G-1", "www", "s-1", flowRoleTask, pr),
		ev(at(220), flowEvStarted, "T-1", "G-1", "www", "s-1k", flowRoleJudge, nil),
		ev(at(215), flowEvVerdict, "T-1", "G-1", "www", "s-1k", flowRoleJudge, map[string]any{"verdict": flowVerdictMerge}),
		ev(at(214), flowEvEnded, "T-1", "G-1", "www", "s-1k", flowRoleJudge, nil),
		ev(at(210), flowEvMerged, "T-1", "G-1", "www", "", "", pr),
		ev(at(209), flowEvEnded, "T-1", "G-1", "www", "s-1", flowRoleTask, nil),

		ev(at(100), flowEvDispatched, "T-2", "G-1", "www", "", "", nil),
		ev(at(99), flowEvStarted, "T-2", "G-1", "www", "s-2", flowRoleTask, nil),
		ev(at(99), flowEvPrompt, "T-2", "G-1", "www", "s-2", flowRoleTask, map[string]any{"kind": "first", "path": "prompts/T-2/001-first.txt"}),
		ev(at(80), flowEvBlocked, "T-2", "G-1", "www", "s-2", flowRoleTask, nil),
		ev(at(70), flowEvBlocked, "T-2", "G-1", "www", "s-2", flowRoleTask, nil),
		ev(at(60), flowEvPassed, "T-2", "G-1", "www", "s-2", flowRoleTask, pr),

		ev(at(50), flowEvDispatched, "T-3", "G-1", "www", "", "", nil),
		ev(at(49), flowEvStarted, "T-3", "G-1", "www", "s-3", flowRoleTask, nil),
		ev(at(40), flowEvPassed, "T-3", "G-1", "www", "s-3", flowRoleTask, pr),
		ev(at(30), flowEvRed, "T-3", "G-1", "www", "", "", pr),
		ev(at(20), flowEvHeld, "T-3", "G-1", "www", "", "", map[string]any{"why": "red twice"}),
		ev(at(19), flowEvEnded, "T-3", "G-1", "www", "s-3", flowRoleTask, nil))
	foreign := ev(at(30), flowEvDispatched, "T-9", "G-9", "api", "", "", nil)
	foreign.Machine = "box-b"
	writeEvents(t, filepath.Join(r.Env.ObsDir(), "box-b", "events.jsonl"), foreign)
	// transcripts: T-1's session around its steps and after its last one, its judge, T-2's running session
	flowTranscript(t, r, "s-1", flowReq{"r1", flowTestModel, at(300), 100, 20, ""}, flowReq{"r2", flowTestModel, at(290), 200, 40, ""},
		flowReq{"r3", flowTestModel, at(265), 50, 10, ""}, flowReq{"r4", flowTestModel, at(205), 30, 5, ""})
	flowTranscript(t, r, "s-1j", flowReq{"j1", flowTestModel, at(248), 80, 30, ""})
	flowTranscript(t, r, "s-2", flowReq{"q1", flowTestModel, at(95), 60, 10, ""})
	h, err := r.ObsHandler()
	if err != nil {
		t.Fatal(err)
	}
	s := h.(*obsServer)
	s.now = func() time.Time { return flowTestNow }
	return r, s
}

// flowReq is one model request of a test transcript.
type flowReq struct {
	id, model, at string
	in, out       int64
	speed         string
}

// flowTranscript writes a session's transcript under the runner's temp home (never a real one).
func flowTranscript(t *testing.T, r *Runner, sid string, reqs ...flowReq) string {
	t.Helper()
	dir := filepath.Join(r.forkFlowTranscripts(), flowTestProject)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	for _, q := range reqs {
		usage := map[string]any{"input_tokens": q.in, "output_tokens": q.out, "cache_read_input_tokens": 0, "cache_creation_input_tokens": 0}
		if q.speed != "" {
			usage["speed"] = q.speed
		}
		line, _ := json.Marshal(map[string]any{"type": "assistant", "timestamp": q.at, "requestId": "rq-" + q.id,
			"message": map[string]any{"id": q.id, "model": q.model, "usage": usage}})
		b.Write(append(line, '\n'))
	}
	p := filepath.Join(dir, sid+".jsonl")
	if err := os.WriteFile(p, b.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func flowTaskOf(t *testing.T, s *obsServer, key string) *ForkFlow {
	t.Helper()
	f, code, msg := s.ForkFlowTask(key, flowTestNow)
	if f == nil {
		t.Fatalf("%s: %d %s", key, code, msg)
	}
	return f
}

func flowNode(f *ForkFlow, id string) forkFlowNodeOut {
	for _, n := range f.Nodes {
		if n.ID == id {
			return n
		}
	}
	return forkFlowNodeOut{}
}

func flowEdge(f *ForkFlow, id string) forkFlowEdgeOut {
	for _, e := range f.Edges {
		if e.ID == id {
			return e
		}
	}
	return forkFlowEdgeOut{}
}

func flowLaneSpans(f *ForkFlow, id string) int {
	n := 0
	for _, l := range f.Lanes {
		if l.ID == id {
			for _, r := range l.Rows {
				n += len(r.Spans)
			}
		}
	}
	return n
}

// test_web_flow_api: test_task_payload_has_contract_keys; the fixture for wave 4 is written from the same payload.
func TestForkFlowContract(t *testing.T) {
	_, s := flowFixture(t)
	b, err := json.MarshalIndent(flowTaskOf(t, s, flowTestRunning), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	_ = json.Unmarshal(b, &m)
	for _, k := range []string{"scope", "id", "goal_id", "title", "status", "start", "now", "elapsed_s", "show_text", "totals",
		"nodes", "groups", "edges", "lanes", "events", "findings", "phases", "workflow", "children", "layout"} {
		if _, ok := m[k]; !ok {
			t.Errorf("payload has no %q", k)
		}
	}
	if m["scope"] != ForkFlowScopeTask || m["workflow"].(map[string]any)["kind"] != ForkFlowKindRunner {
		t.Fatalf("scope and workflow: %v %v", m["scope"], m["workflow"])
	}
	flowSaveFixture(t, flowTestFixture, b)
}

// flowSaveFixture writes a payload the React tests read (FORK_SCREEN_FIXTURES_UPDATE=1) or fails when it drifted.
func flowSaveFixture(t *testing.T, name string, b []byte) {
	t.Helper()
	path := filepath.Join(forkFixtureDir, name)
	b = append(b, '\n')
	if os.Getenv(forkFixtureUpdate) != "" {
		if err := os.WriteFile(path, b, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if saved, err := os.ReadFile(path); err != nil || !bytes.Equal(saved, b) {
		t.Fatalf("%s drifted from the server's payload (%v): rewrite it with %s=1", path, err, forkFixtureUpdate)
	}
}

// test_web_flow_api: test_rework_counts_back_edges, test_judge_reject_marks_edge, test_merged_task_done.
func TestForkFlowMergedAfterRework(t *testing.T) {
	_, s := flowFixture(t)
	f := flowTaskOf(t, s, flowTestMerged)
	if c := flowEdge(f, FlowEdgeBlocked).Counts; c.Back != 2 || c.Forward != 0 {
		t.Errorf("blocked arrow: %+v, want two back", c)
	}
	if e := flowEdge(f, FlowEdgeReject); e.Counts.Back != 1 || e.Severity != FlowSevBad {
		t.Errorf("reject arrow: %+v", e)
	}
	for _, id := range []string{FlowNodeMerged, FlowNodeDone, FlowNodeJudge, FlowNodePlanner} {
		if st := flowNode(f, id).State; st != FlowStateDone {
			t.Errorf("%s: %s, want done", id, st)
		}
	}
	if flowEdge(f, FlowEdgeMerge).Pending || flowEdge(f, FlowEdgeClose).Pending {
		t.Error("a merged task has no pending merge or close arrow")
	}
	if n := len(flowNode(f, FlowNodeJudge).Agents); n != 2 {
		t.Errorf("judge agents: %d, want both judge sessions", n)
	}
}

// test_web_flow_api: test_live_session_single_working_box, test_rework_spans; test_web_flow_workflow: test_layout_covers_nodes.
func TestForkFlowRunning(t *testing.T) {
	_, s := flowFixture(t)
	f := flowTaskOf(t, s, flowTestRunning)
	live := []string{}
	for _, n := range f.Nodes {
		if n.State == FlowStateLive {
			live = append(live, n.ID)
		}
	}
	if len(live) != 1 || live[0] != FlowNodeSession {
		t.Errorf("live boxes: %v, want the session only", live)
	}
	if n := flowLaneSpans(f, FlowNodeSession); n != 3 {
		t.Errorf("session lane: %d spans, want three stretches of work (two blocked)", n)
	}
	if c := flowEdge(f, FlowEdgeBlocked).Counts.Back; c != 2 {
		t.Errorf("blocked back: %d", c)
	}
	if !flowEdge(f, FlowEdgeToJudge).Pending || flowNode(f, FlowNodeJudge).State != FlowStatePending {
		t.Error("the judge has not run yet")
	}
	for _, n := range f.Nodes {
		if _, ok := f.Layout.Boxes[n.ID]; !ok {
			t.Errorf("no layout for box %s", n.ID)
		}
	}
	for _, e := range f.Edges {
		if r := f.Layout.Edges[e.ID]; len(r.Points) < 2 {
			t.Errorf("no route for arrow %s", e.ID)
		}
	}
	var prompt *forkFlowEvent
	for i := range f.Events {
		if f.Events[i].IsInstruction {
			prompt = &f.Events[i]
		}
	}
	if prompt == nil || prompt.BodyHTML == nil || !strings.Contains(*prompt.BodyHTML, flowTestPrompt) || !f.ShowText {
		t.Fatalf("the prompt is an instruction with its text: %+v", prompt)
	}
	// HM-119: the task's prompt rides the dispatch arrow, so the diagram's arrow opens it (main's edge_of)
	if prompt.Edge == nil || *prompt.Edge != FlowEdgeDispatch || prompt.Dir == nil || *prompt.Dir != flowDirForward {
		t.Fatalf("the prompt's arrow: %v %v, want %s forward", prompt.Edge, prompt.Dir, FlowEdgeDispatch)
	}
}

// test_web_flow_api: test_held_run.
func TestForkFlowHeld(t *testing.T) {
	_, s := flowFixture(t)
	f := flowTaskOf(t, s, flowTestHeld)
	if st := flowNode(f, FlowNodeHeld).State; st != FlowStateFail {
		t.Errorf("held box: %s", st)
	}
	if e := flowEdge(f, FlowEdgeHold); e.Counts.Forward != 1 || e.Severity != FlowSevWarn {
		t.Errorf("hold arrow: %+v", e)
	}
	if c := flowEdge(f, FlowEdgeRed).Counts.Back; c != 1 {
		t.Errorf("red arrow: %d", c)
	}
	if w := flowNode(f, FlowNodeWait); w.State != FlowStateLive || w.Note == nil || *w.Note != flowWaitHeld {
		t.Errorf("waiting box: %+v", w)
	}
}

// test_web_flow_api: test_text_hidden_when_not_allowed. An unreadable terms file withholds every prompt text.
func TestForkFlowTextWithheld(t *testing.T) {
	r, s := flowFixture(t)
	if _, err := r.Store.(*SQLite).db.Exec(`INSERT OR REPLACE INTO config(key, value) VALUES(?, ?)`, flowTestTermsKey,
		filepath.Join(t.TempDir(), "missing.txt")); err != nil {
		t.Fatal(err)
	}
	f := flowTaskOf(t, s, flowTestRunning)
	if f.ShowText {
		t.Error("show_text while the terms file cannot be read")
	}
	for _, e := range f.Events {
		if e.BodyHTML != nil {
			t.Errorf("event %s has a body", e.ID)
		}
	}
}

// test_web_flow_api: test_text_on_non_loopback_bind_stays_hidden and test_text_on_loopback_returns_rendered_markdown,
// through the real handler: the same task shows its prompt text on a loopback bind and hides it on a wide one.
func TestForkFlowTextLoopbackOnly(t *testing.T) {
	_, s := flowFixture(t)
	for _, wide := range []bool{false, true} {
		s.wide = wide
		w := forkDo(t, s, http.MethodGet, ForkFlowTaskPath+"?"+forkFlowKeyQuery+"="+strings.ReplaceAll(flowTestRunning, "/", "%2F"))
		var f ForkFlow
		if err := json.Unmarshal(w.Body.Bytes(), &f); w.Code != http.StatusOK || err != nil {
			t.Fatalf("wide %v: %d %v", wide, w.Code, err)
		}
		shown := strings.Contains(w.Body.String(), flowTestPrompt)
		if f.ShowText == wide || shown == wide {
			t.Errorf("wide %v: show_text %v, prompt text in the answer %v", wide, f.ShowText, shown)
		}
	}
}

// test_web_flow_api: test_unknown_task_404, test_bad_key_400; plus the foreign task and HEAD.
func TestForkFlowRoute(t *testing.T) {
	_, s := flowFixture(t)
	for _, c := range []struct {
		method, k string
		code      int
	}{
		{http.MethodGet, "box-a%2FT-1", http.StatusOK},
		{http.MethodHead, "box-a%2FT-1", http.StatusOK},
		{http.MethodGet, "box-a%2FT-404", http.StatusNotFound},
		{http.MethodGet, "box-b%2FT-9", http.StatusNotFound},
		{http.MethodGet, "T-1", http.StatusBadRequest},
		{http.MethodGet, "box-a%2FT-1%2Fx", http.StatusBadRequest},
	} {
		w := forkDo(t, s, c.method, ForkFlowTaskPath+"?"+forkFlowKeyQuery+"="+c.k)
		if w.Code != c.code || !strings.HasPrefix(w.Header().Get("Content-Type"), forkJSONType) {
			t.Errorf("%s %s: %d %s, want %d", c.method, c.k, w.Code, w.Header().Get("Content-Type"), c.code)
		}
		if c.method == http.MethodHead && w.Body.Len() != 0 {
			t.Errorf("HEAD has a body")
		}
	}
	if w := forkDo(t, s, http.MethodGet, ForkFlowTaskPath+"?"+forkFlowKeyQuery+"=box-b%2FT-9"); !strings.Contains(w.Body.String(), flowErrForeign) {
		t.Errorf("foreign note: %s", w.Body.String())
	}
}

// The fork's own pages get the shell in a browser and 404 as before without it.
func TestForkFlowPageShell(t *testing.T) {
	_, s := flowFixture(t)
	if w := forkBrowse(t, s, ForkFlowPage, forkBrowserAccept); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), forkShellRoot) {
		t.Errorf("browser: %d, want the shell", w.Code)
	}
	if w := forkBrowse(t, s, ForkFlowPage, ""); w.Code != http.StatusNotFound {
		t.Errorf("no browser: %d, want 404", w.Code)
	}
}
