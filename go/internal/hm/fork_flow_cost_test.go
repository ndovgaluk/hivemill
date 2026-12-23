package hm

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"factory/go/internal/kit/spend"
	"factory/go/internal/tokens"
)

// Tokens and cost per step (HM-118), on flowFixture's transcripts plus the ones below. Ported from main's
// tests/test_web_flow_cost.py; each test names its source. Not ported, with the reason:
//   - test_index_not_ready_says_so: the Go reader reads the transcripts directly, there is no index to wait for.
//   - test_large_log_is_bounded: upstream's reader has no file cap (only a per-line one), and the flow uses it as is.
// main's rule, kept: a request goes to the first step of its session at or after it (flowcost.py bisect_left).

const (
	flowTestUnpriced  = "claude-unpriced-0"
	flowTestFast      = "fast"
	flowTestFastModel = "claude-opus-5-5" // a model with a fast multiplier
	flowTestFixer     = "fixer"           // a role the diagram has no box for
	flowTestCosted    = "box-a/T-7"
)

func flowCost(model string, in, out int64, speed string) float64 {
	c, _ := tokens.Cost(model, tokens.Usage{Input: in, Output: out}, speed)
	return c
}

// flowCostFixture: flowFixture plus T-1's second judge (an empty transcript, so zero), a fixer session on T-1 that no
// box shows, and T-7 with a fast request and one of a model without a price.
func flowCostFixture(t *testing.T) (*Runner, *obsServer) {
	t.Helper()
	r, s := flowFixture(t)
	at := func(minAgo int) string {
		return flowTestNow.Add(-time.Duration(minAgo) * time.Minute).Format(time.RFC3339)
	}
	writeEvents(t, r.Log.Path,
		ev(at(240), flowEvStarted, "T-1", "G-1", "www", "s-1f", flowTestFixer, nil),
		ev(at(239), flowEvEnded, "T-1", "G-1", "www", "s-1f", flowTestFixer, nil),
		ev(at(30), flowEvDispatched, "T-7", "G-3", "www", "", "", nil),
		ev(at(29), flowEvStarted, "T-7", "G-3", "www", "s-7", flowRoleTask, nil),
		ev(at(20), flowEvBlocked, "T-7", "G-3", "www", "s-7", flowRoleTask, nil))
	flowTranscript(t, r, "s-1k")
	flowTranscript(t, r, "s-1f", flowReq{"f1", flowTestModel, at(240), 4000, 900, ""})
	flowTranscript(t, r, "s-7", flowReq{"k1", flowTestFastModel, at(29), 100, 10, flowTestFast},
		flowReq{"k2", flowTestUnpriced, at(25), 100, 10, ""})
	return r, s
}

func flowEventsOf(f *ForkFlow, sid string) []forkFlowEvent {
	var out []forkFlowEvent
	for _, e := range f.Events {
		if e.sid == sid {
			out = append(out, e)
		}
	}
	return out
}

func flowAgent(f *ForkFlow, sid string) forkFlowAgent {
	for _, n := range f.Nodes {
		for _, a := range n.Agents {
			if a.SessionID != nil && *a.SessionID == sid {
				return a
			}
		}
	}
	return forkFlowAgent{}
}

func flowNear(a *float64, b float64) bool { return a != nil && math.Abs(*a-b) < 1e-6 }

// test_step_usage_splits_a_session_between_its_events, test_usage_before_first_event_goes_to_first_event,
// test_tail_after_last_event_is_reported_as_open_remainder, test_two_events_inside_one_request_never_split_it,
// test_step_usage_sums_to_session_total.
func TestForkFlowCostSplit(t *testing.T) {
	r, s := flowCostFixture(t)
	f := flowTaskOf(t, s, flowTestMerged)
	evs := flowEventsOf(f, "s-1") // started 299, blocked 280, blocked 270, passed 260, passed 230, ended 209 (minutes ago)
	in := func(i int) int64 { return evs[i].Tokens.Input }
	if len(evs) != 6 || in(0) != 100 || in(1) != 200 || in(2) != 0 || in(3) != 50 || in(4) != 0 || in(5) != 0 {
		t.Fatalf("split: %d steps, inputs %v", len(evs), func() (x []int64) {
			for _, e := range evs {
				if e.Tokens != nil {
					x = append(x, e.Tokens.Input)
				}
			}
			return
		}())
	}
	if !evs[1].CostExact || !flowNear(evs[1].Cost, flowCost(flowTestModel, 200, 40, "")) || !flowNear(evs[2].Cost, 0) {
		t.Errorf("a request between two steps is charged whole to the later one: %v %v", evs[1].Cost, evs[2].Cost)
	}
	ag := flowAgent(f, "s-1")
	after, ok := ag.AfterLastEvent.(forkFlowAfter)
	if !ok || after.Tokens.Input != 30 || !flowNear(after.Cost, flowCost(flowTestModel, 30, 5, "")) {
		t.Errorf("after the last step: %+v", ag.AfterLastEvent)
	}
	sum := *after.Cost
	for _, e := range evs {
		sum += *e.Cost
	}
	want := spend.SessionCosts(r.forkFlowTranscripts(), []string{"s-1"})["s-1"].Cost
	if !flowNear(ag.Cost, sum) || !flowNear(ag.Cost, want) {
		t.Errorf("steps %v + after, agent %v, SessionCosts %v", sum, *ag.Cost, want)
	}
}

// test_unknown_session_gives_null_not_zero.
func TestForkFlowCostUnknown(t *testing.T) {
	_, s := flowCostFixture(t)
	f := flowTaskOf(t, s, flowTestHeld) // s-3 has no transcript
	for _, e := range flowEventsOf(f, "s-3") {
		if e.Cost != nil || e.Tokens != nil || e.CostNote == nil || *e.CostNote != fmt.Sprintf(flowNoteNoLog, "s-3") || e.CostExact {
			t.Errorf("event %s: %+v", e.ID, e)
		}
	}
	n := flowNode(f, FlowNodeSession)
	if n.Cost != nil || n.CostNote == nil || !strings.Contains(*n.CostNote, "s-3") {
		t.Errorf("session box: %+v", n)
	}
	if f.Totals.Cost != nil || f.Totals.CostNote == nil {
		t.Errorf("totals: %+v", f.Totals)
	}
	for _, e := range f.Events {
		if e.sid == "" && (e.CostNote == nil || *e.CostNote != flowNoteNotSession) {
			t.Errorf("the runner's step %s: %+v", e.ID, e.CostNote)
		}
	}
}

// test_node_and_totals_match_task_usage: totals are the boxes plus the unattributed part, and match SessionCosts.
func TestForkFlowCostTotals(t *testing.T) {
	r, s := flowCostFixture(t)
	f := flowTaskOf(t, s, flowTestMerged)
	box := 0.0
	for _, n := range f.Nodes {
		if n.Cost != nil {
			box += *n.Cost
		}
	}
	tot := f.Totals
	if tot.Cost == nil || tot.UnattributedCost == nil || !flowNear(tot.Cost, box+*tot.UnattributedCost) || *tot.CostAsOf != tokens.PricesAsOf {
		t.Fatalf("totals %+v, boxes %v", tot, box)
	}
	if !flowNear(tot.UnattributedCost, flowCost(flowTestModel, 4000, 900, "")) {
		t.Errorf("unattributed: %v, want the fixer session", *tot.UnattributedCost)
	}
	want := 0.0
	for _, b := range spend.SessionCosts(r.forkFlowTranscripts(), forkFlowSessionIDs(f)) {
		want += b.Cost
	}
	if !flowNear(tot.Cost, want) {
		t.Errorf("total %v, SessionCosts %v", *tot.Cost, want)
	}
	if got := flowFindings(f, FlowFindUnattributed); len(got) != 1 {
		t.Errorf("the fixer's cost is most of the task: %+v", f.Findings)
	}
}

// test_fast_mode_and_model_pricing_use_prices_cost.
func TestForkFlowCostPricing(t *testing.T) {
	_, s := flowCostFixture(t)
	f := flowTaskOf(t, s, flowTestCosted)
	evs := flowEventsOf(f, "s-7") // started (gets the fast request), blocked (gets the unpriced one)
	if len(evs) != 2 || !flowNear(evs[0].Cost, flowCost(flowTestFastModel, 100, 10, flowTestFast)) ||
		flowNear(evs[0].Cost, flowCost(flowTestFastModel, 100, 10, "")) {
		t.Fatalf("fast request: %+v", evs)
	}
	if evs[1].Cost != nil || evs[1].CostNote == nil || *evs[1].CostNote != flowNoteUnpriced || evs[1].Tokens.Input != 100 {
		t.Errorf("unpriced step: %+v", evs[1])
	}
	if f.Totals.Cost != nil {
		t.Errorf("a total with an unpriced request is unknown: %v", *f.Totals.Cost)
	}
}

// test_refresh_of_unchanged_logs_reads_no_bytes, test_payload_carries_cost_fields; an unreadable log gives a note.
func TestForkFlowCostReads(t *testing.T) {
	r, s := flowCostFixture(t)
	flowTaskOf(t, s, flowTestMerged)
	read := spend.DefaultRequests.FilesRead
	flowTaskOf(t, s, flowTestMerged)
	if n := spend.DefaultRequests.FilesRead - read; n != 0 {
		t.Errorf("unchanged transcripts parsed again: %d", n)
	}
	w := forkDo(t, s, "GET", ForkFlowTaskPath+"?"+forkFlowKeyQuery+"=box-a%2FT-1")
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	tot := m["totals"].(map[string]any)
	ev := m["events"].([]any)[1].(map[string]any)
	if tot["cost"] == nil || tot["cost_as_of"] == nil || tot["tokens"] == nil || ev["tokens"] == nil {
		t.Errorf("cost fields: %v / %v", tot, ev)
	}
	p := flowTranscript(t, r, "s-2", flowReq{"q1", flowTestModel, flowTestNow.Format(time.RFC3339), 1, 1, ""})
	if err := os.Chmod(p, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(p, 0o600) })
	for _, e := range flowEventsOf(flowTaskOf(t, s, flowTestRunning), "s-2") {
		if e.CostNote == nil || *e.CostNote != flowNoteUnreadable || e.Cost != nil {
			t.Errorf("unreadable transcript: %+v", e)
		}
	}
}

// test_web_flow_findings: test_unattributed_cost_reported_above_share, test_small_unattributed_not_reported,
// test_goal_overhead_reported_above_share (and silent on a task).
func TestForkFlowCostFindings(t *testing.T) {
	with := func(scope string, total, un, over float64) []forkFlowFinding {
		return forkFlowCostFindings(&ForkFlow{Scope: scope, Totals: forkFlowTotals{Cost: &total, UnattributedCost: &un, OverheadCost: &over}})
	}
	if got := with(ForkFlowScopeTask, 10, 2.5, 0); len(got) != 1 || got[0].Kind != FlowFindUnattributed {
		t.Errorf("25%% unattributed: %+v", got)
	}
	if got := with(ForkFlowScopeTask, 10, 2.49, 0); len(got) != 0 {
		t.Errorf("below the share: %+v", got)
	}
	got := with(ForkFlowScopeGoal, 21.39, 0, 8.11)
	if len(got) != 1 || got[0].Text != "$8.11 of $21.39 is goal overhead (sessions of the goal without a task)" {
		t.Errorf("overhead: %+v", got)
	}
	if got := with(ForkFlowScopeTask, 21.39, 0, 8.11); len(got) != 0 {
		t.Errorf("a task has no overhead finding: %+v", got)
	}
	if flowMoney(1234.5) != "$1,234.50" {
		t.Errorf("money: %s", flowMoney(1234.5))
	}
}

// The measurement for the work comment (not a pass/fail check): FORK_FLOW_TIMING=1 builds T-1's payload with a large
// transcript, cold and warm.
func TestForkFlowCostTiming(t *testing.T) {
	if os.Getenv("FORK_FLOW_TIMING") == "" {
		t.Skip("set FORK_FLOW_TIMING=1 to measure")
	}
	r, s := flowCostFixture(t)
	const n = 20000
	reqs := make([]flowReq, n)
	base := flowTestNow.Add(-300 * time.Minute)
	for i := range reqs {
		reqs[i] = flowReq{fmt.Sprintf("big%d", i), flowTestModel, base.Add(time.Duration(i) * 500 * time.Millisecond).Format(time.RFC3339Nano), 1000, 200, ""}
	}
	p := flowTranscript(t, r, "s-1", reqs...)
	st, _ := os.Stat(p)
	old := spend.DefaultRequests
	t.Cleanup(func() { spend.DefaultRequests = old })
	spend.DefaultRequests = &spend.RequestCache{}
	t0 := time.Now()
	flowTaskOf(t, s, flowTestMerged)
	cold := time.Since(t0)
	t0 = time.Now()
	flowTaskOf(t, s, flowTestMerged)
	warm := time.Since(t0)
	t.Logf("T-1 payload, %d requests in a %d byte transcript: cold %v, warm %v", n, st.Size(), cold, warm)
}
