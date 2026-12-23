package hm

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Waits, totals, findings, phases and the goal scope (HM-117), on flowFixture plus goal G-2. Ported from main's
// tests/test_web_flow_api.py (class TestWaitsAndRework) and tests/test_web_flow_findings.py; each test names its
// source. Not ported, with the reason:
//   - test_unstaffed_review_*: the Go runner's gate runs inside the runner, no reviewer or QA is staffed.
//   - test_unattributed_*, test_goal_overhead_*: cost findings, wave 3 (HM-118).
//   - test_reviewer_and_qa_are_separate_nodes_*: the runner has one gate box.

const (
	flowTestGoal        = "G-2"
	flowTestFixtureGoal = "G-1"
	flowTestGoalFixture = "flow-runner-goal.json"
	flowTestSlow        = "box-a/T-5"
	flowTestNoStart     = "box-a/T-4"
	flowTestJustFast    = "box-a/T-6"
)

// flowMetricsFixture adds goal G-2: T-4 whose session has no start line, T-5 that waited 30 minutes for its session,
// T-6 that waited 599 seconds.
func flowMetricsFixture(t *testing.T) *obsServer {
	t.Helper()
	r, s := flowFixture(t)
	at := func(d time.Duration) string { return flowTestNow.Add(-d).Format(time.RFC3339) }
	writeEvents(t, r.Log.Path,
		ev(at(90*time.Minute), flowEvDispatched, "T-4", flowTestGoal, "www", "", "", nil),
		ev(at(80*time.Minute), flowEvEnded, "T-4", flowTestGoal, "www", "s-4", flowRoleTask, nil),
		ev(at(80*time.Minute), flowEvMerged, "T-4", flowTestGoal, "www", "", "", nil),
		ev(at(70*time.Minute), flowEvDispatched, "T-5", flowTestGoal, "www", "", "", nil),
		ev(at(40*time.Minute), flowEvStarted, "T-5", flowTestGoal, "www", "s-5", flowRoleTask, nil),
		ev(at(39*time.Minute), flowEvBlocked, "T-5", flowTestGoal, "www", "s-5", flowRoleTask, nil),
		ev(at(30*time.Minute), flowEvDispatched, "T-6", flowTestGoal, "www", "", "", nil),
		ev(at(30*time.Minute-599*time.Second), flowEvStarted, "T-6", flowTestGoal, "www", "s-6", flowRoleTask, nil))
	return s
}

func flowFindings(f *ForkFlow, kind string) []forkFlowFinding {
	var out []forkFlowFinding
	for _, x := range f.Findings {
		if x.Kind == kind {
			out = append(out, x)
		}
	}
	return out
}

// test_web_flow_api TestWaitsAndRework: test_wait_edges_come_from_real_timestamps, test_open_waits_count_until_now.
func TestForkFlowWaits(t *testing.T) {
	s := flowMetricsFixture(t)
	f := flowTaskOf(t, s, flowTestMerged)
	for id, want := range map[string]int64{FlowEdgeDispatch: 60, FlowEdgeToCI: 600, FlowEdgeMerge: 300} {
		if e := flowEdge(f, id); e.WaitS == nil || *e.WaitS != want || e.Pending {
			t.Errorf("%s: %+v, want %d s and closed", id, e, want)
		}
	}
	if n := len(flowEdge(f, FlowEdgeToCI).Waits); n != 2 {
		t.Errorf("two gate passes are two CI waits: %d", n)
	}
	f = flowTaskOf(t, s, flowTestRunning) // gate passed 60 minutes ago, no CI result yet
	e := flowEdge(f, FlowEdgeToCI)
	if e.WaitS == nil || *e.WaitS != 3600 || !e.Pending || e.Severity != FlowSevBad || !e.Waits[0].Open {
		t.Errorf("open CI wait: %+v", e)
	}
	f = flowTaskOf(t, s, flowTestHeld) // held 20 minutes ago, not approved
	if e := flowEdge(f, FlowEdgeHold); e.WaitS == nil || *e.WaitS != 1200 || e.Severity != FlowSevWarn {
		t.Errorf("held wait: %+v", e)
	}
}

// test_web_flow_findings: test_wait_severity_thresholds (main's _wait_sev).
func TestForkFlowWaitSeverity(t *testing.T) {
	for s, want := range map[int64]string{599: FlowSevOK, FlowWaitWarnS: FlowSevWarn, FlowWaitBadS - 1: FlowSevWarn, FlowWaitBadS: FlowSevBad} {
		if got := forkFlowWaitSev(&s); got != want {
			t.Errorf("%d s: %s, want %s", s, got, want)
		}
	}
	if forkFlowWaitSev(nil) != FlowSevOK {
		t.Error("an unknown wait is not a warning")
	}
}

// test_web_flow_api: test_totals_count_rejections_and_messages, test_missing_start_is_unknown;
// test_web_flow_findings: test_missing_start_finding.
func TestForkFlowTotalsAndUnknown(t *testing.T) {
	s := flowMetricsFixture(t)
	f := flowTaskOf(t, s, flowTestMerged)
	if f.Totals.Rejections != 3 || f.Totals.AgentS == nil || f.ElapsedS == nil {
		t.Errorf("T-1 totals: %+v elapsed %v, want 3 rejections (two blocks, one reject)", f.Totals, f.ElapsedS)
	}
	if m := flowTaskOf(t, s, flowTestRunning).Totals.Messages; m != 1 {
		t.Errorf("messages: %d, want the one prompt", m)
	}
	f = flowTaskOf(t, s, flowTestNoStart)
	if f.Totals.AgentS != nil || flowNode(f, FlowNodeSession).WorkS != nil {
		t.Errorf("a session without a start is unknown, not zero: %v %v", f.Totals.AgentS, flowNode(f, FlowNodeSession).WorkS)
	}
	if w := flowEdge(f, FlowEdgeDispatch).Waits; len(w) != 1 || w[0].WaitS != nil {
		t.Errorf("dispatch wait: %+v", w)
	}
	if got := flowFindings(f, FlowFindMissingStart); len(got) != 1 || got[0].Target.ID != FlowNodeSession {
		t.Errorf("missing start finding: %+v", got)
	}
}

// test_web_flow_findings: test_long_wait_warn, test_long_wait_below_threshold, test_rejections_per_role.
func TestForkFlowFindings(t *testing.T) {
	s := flowMetricsFixture(t)
	got := flowFindings(flowTaskOf(t, s, flowTestSlow), FlowFindLongWait)
	if len(got) != 1 || got[0].Severity != FlowSevWarn || got[0].Target.ID != FlowEdgeDispatch || got[0].ID == "" || got[0].Title == "" ||
		!strings.Contains(got[0].Text, "30m 00s") {
		t.Errorf("long wait: %+v", got)
	}
	if got := flowFindings(flowTaskOf(t, s, flowTestJustFast), FlowFindLongWait); len(got) != 0 {
		t.Errorf("599 s is no finding: %+v", got)
	}
	rej := flowFindings(flowTaskOf(t, s, flowTestMerged), FlowFindRejections)
	if len(rej) != 2 || rej[0].Target.ID != FlowEdgeBlocked || rej[1].Target.ID != FlowNodeJudge ||
		!strings.Contains(rej[0].Text, "2 rejections") || !strings.Contains(rej[1].Text, "all resolved") {
		t.Errorf("rejections: %+v", rej)
	}
	open := flowFindings(flowTaskOf(t, s, flowTestSlow), FlowFindRejections)
	if len(open) != 1 || open[0].Severity != FlowSevBad || !strings.Contains(open[0].Text, "1 still open (T-5)") {
		t.Errorf("open rejection: %+v", open)
	}
}

// test_web_flow_findings: test_task_phases_in_order, test_goal_phases_per_task.
func TestForkFlowPhases(t *testing.T) {
	s := flowMetricsFixture(t)
	ph := flowTaskOf(t, s, flowTestMerged).Phases
	var titles []string
	for i, p := range ph {
		titles = append(titles, p.Title)
		if p.ID != flowPhaseID+itoa(i+1) || len(p.EventIDs) == 0 {
			t.Errorf("phase %d: %+v", i, p)
		}
	}
	c := func(n int) string { return fmt.Sprintf(flowPhaseCoding, n) }
	want := []string{flowPhaseDispatch, c(1), c(2), c(3), fmt.Sprintf(flowPhaseReview, 1), c(4), fmt.Sprintf(flowPhaseReview, 2), flowPhaseMerge}
	if strings.Join(titles, "|") != strings.Join(want, "|") {
		t.Errorf("phases: %v\nwant %v", titles, want)
	}
	g, _, _ := s.ForkFlowGoal(flowTestGoal, flowTestNow)
	titles = nil
	for _, p := range g.Phases {
		titles = append(titles, p.Title)
	}
	if strings.Join(titles, "|") != strings.Join([]string{"T-4", "T-5", "T-6"}, "|") {
		t.Errorf("goal phases: %v, one per task in order of first activity", titles)
	}
}

// test_web_flow_api: test_goal_scope_folds_tasks, test_unknown_goal_404.
func TestForkFlowGoal(t *testing.T) {
	s := flowMetricsFixture(t)
	g, code, msg := s.ForkFlowGoal(flowTestGoal, flowTestNow)
	if g == nil {
		t.Fatalf("%d %s", code, msg)
	}
	var parts []*ForkFlow
	for _, k := range []string{flowTestNoStart, flowTestSlow, flowTestJustFast} {
		parts = append(parts, flowTaskOf(t, s, k))
	}
	events, rej := 0, 0
	for _, p := range parts {
		events += len(p.Events)
		rej += p.Totals.Rejections
	}
	if g.Scope != ForkFlowScopeGoal || len(g.Events) != events || g.Totals.Rejections != rej || rej == 0 {
		t.Errorf("goal: scope %s, %d events (want %d), %d rejections (want %d)", g.Scope, len(g.Events), events, g.Totals.Rejections, rej)
	}
	for i := 1; i < len(g.Events); i++ {
		if a, b := g.Events[i-1].TS, g.Events[i].TS; a != nil && b != nil && *a > *b {
			t.Fatalf("events out of time order at %d", i)
		}
	}
	for _, l := range g.Lanes {
		if l.ID == FlowNodeSession && len(l.Rows) != 3 {
			t.Errorf("session lane: %d rows, want one per task", len(l.Rows))
		}
	}
	if c := flowEdge(g, FlowEdgeDispatch); len(c.Waits) != 3 || c.Counts.Forward != 3 {
		t.Errorf("dispatch arrow: %+v", c)
	}
	if st := flowNode(g, FlowNodeSession).State; st != FlowStateLive {
		t.Errorf("session box: %s, want live (T-5 and T-6 run)", st)
	}
	if w := forkDo(t, s, http.MethodGet, ForkFlowGoalPath+"?"+forkFlowGoalQuery+"=G-404"); w.Code != http.StatusNotFound {
		t.Errorf("unknown goal: %d", w.Code)
	}
	if w := forkDo(t, s, http.MethodGet, ForkFlowGoalPath); w.Code != http.StatusBadRequest {
		t.Errorf("no goal: %d", w.Code)
	}
	if w := forkDo(t, s, http.MethodGet, ForkFlowGoalPath+"?"+forkFlowGoalQuery+"="+flowTestGoal); w.Code != http.StatusOK {
		t.Errorf("goal route: %d", w.Code)
	}
}

// The goal payload the React tests read: goal G-1 of flowFixture (three tasks).
func TestForkFlowGoalFixture(t *testing.T) {
	_, s := flowFixture(t)
	g, code, msg := s.ForkFlowGoal(flowTestFixtureGoal, flowTestNow)
	if g == nil {
		t.Fatalf("%d %s", code, msg)
	}
	b, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	flowSaveFixture(t, flowTestGoalFixture, b)
}

// test_web_flow_findings: test_no_rejection_no_finding, test_stage_with_start_not_reported. A task that was never
// rejected and whose session started has neither finding.
func TestForkFlowFindingsAbsent(t *testing.T) {
	s := flowMetricsFixture(t)
	f := flowTaskOf(t, s, flowTestJustFast)
	if got := flowFindings(f, FlowFindRejections); len(got) != 0 {
		t.Errorf("rejections without a rejection: %+v", got)
	}
	if got := flowFindings(f, FlowFindMissingStart); len(got) != 0 {
		t.Errorf("missing start with a start: %+v", got)
	}
}

// test_web_flow_findings: test_findings_sorted_bad_first_then_by_size.
func TestForkFlowFindingsOrder(t *testing.T) {
	s := flowMetricsFixture(t)
	for _, key := range []string{flowTestSlow, flowTestMerged} {
		out := forkFlowFindings(flowTaskOf(t, s, key))
		for i := 1; i < len(out); i++ {
			a, b := flowSevRank[out[i-1].Severity], flowSevRank[out[i].Severity]
			if a < b || (a == b && out[i-1].size < out[i].size) {
				t.Errorf("%s: finding %d (%s %v) before %d (%s %v)", key, i-1, out[i-1].Severity, out[i-1].size, i, out[i].Severity, out[i].size)
			}
		}
	}
	if out := forkFlowFindings(flowTaskOf(t, s, flowTestSlow)); len(out) < 2 || out[0].Severity != FlowSevBad {
		t.Errorf("T-5: the open rejection (bad) comes before the long wait (warn): %+v", out)
	}
}

// test_web_flow_api: test_reviewer_span_with_a_fail_verdict_is_a_fail_span, for the runner's one gate: the build span
// a gate block sends back is a fail span; a task never sent back has none.
func TestForkFlowFailSpan(t *testing.T) {
	s := flowMetricsFixture(t)
	fails := func(key string) int {
		n := 0
		for _, l := range flowTaskOf(t, s, key).Lanes {
			for _, r := range l.Rows {
				for _, sp := range r.Spans {
					if l.ID == FlowNodeSession && sp.Kind == FlowSpanFail {
						n++
					}
				}
			}
		}
		return n
	}
	if n := fails(flowTestMerged); n == 0 {
		t.Error("T-1 was blocked twice by the gate: no fail span on the session lane")
	}
	if n := fails(flowTestJustFast); n != 0 {
		t.Errorf("T-6 was never sent back: %d fail spans", n)
	}
}
