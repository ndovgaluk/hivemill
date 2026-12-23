package hm

import (
	"reflect"
	"strconv"
	"testing"
)

// Two judge rejections with a merge after them, a gate block that a later gate pass resolves, the rework prompt 10
// minutes after the first rejection, a PR address and a non-PR address.
func TestForkFlowRejections(t *testing.T) {
	const pr = "https://github.com/example/app/pull/7"
	steps := []TraceStep{
		{TS: "2026-12-01T10:00:00Z", Kind: flowEvBlocked, Summary: "gate blocked: 1 cmd exit 1"},
		{TS: "2026-12-01T10:05:00Z", Kind: flowEvPrompt, Role: flowRoleTask, Summary: "prompt"},
		{TS: "2026-12-01T10:20:00Z", Kind: flowEvPassed, Summary: "gate passed"},
		{TS: "2026-12-01T11:00:00Z", Kind: flowEvVerdict, Summary: "judge REJECT: criterion 2 has no test", Links: TraceLinks{PR: "not a pr"}},
		{TS: "2026-12-01T11:10:00Z", Kind: flowEvPrompt, Role: flowRoleTask, Summary: "prompt"},
		{TS: "2026-12-01T12:00:00Z", Kind: flowEvVerdict, Summary: "judge REJECT"},
		{TS: "2026-12-01T13:00:00Z", Kind: flowEvVerdict, Summary: "judge MERGE: all met"},
	}
	events := make([]forkFlowEvent, len(steps))
	for i := range events {
		events[i].ID = flowKeyEvent + strconv.Itoa(i+1)
		events[i].Kind, events[i].Severity = FlowKindStatus, FlowSevOK
		if steps[i].Kind == flowEvPassed || steps[i].Kind == flowEvVerdict {
			events[i].Kind = FlowKindVerdict
		}
	}
	forkFlowRejections(events, steps, "T-1", "Title", pr)
	got := map[int]*forkFlowRejection{}
	for i, e := range events {
		if e.Rejection != nil {
			got[i] = e.Rejection
		}
	}
	p := func(s string) *string { return &s }
	n := func(v int64) *int64 { return &v }
	want := map[int]*forkFlowRejection{
		0: {Source: FlowRejectGate, Cause: p("1 cmd exit 1"), TaskID: "T-1", TaskTitle: "Title", PRURL: p(pr), Round: 1, Rounds: 3, ReworkStartS: n(300), ResolvedBy: p("E3")},
		3: {Source: FlowRejectJudge, Cause: p("criterion 2 has no test"), TaskID: "T-1", TaskTitle: "Title", PRURL: p(pr), Round: 2, Rounds: 3, ReworkStartS: n(600), ResolvedBy: p("E7")},
		5: {Source: FlowRejectJudge, TaskID: "T-1", TaskTitle: "Title", PRURL: p(pr), Round: 3, Rounds: 3, ResolvedBy: p("E7")},
	}
	if !reflect.DeepEqual(got, want) {
		for i := range want {
			t.Errorf("event %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
	// HM-29: the other verdicts get their detail: full cause, PR, the next step (none after the last)
	if d := events[6].Detail; d == nil || *d.Cause != "all met" || *d.PRURL != pr || d.Next != nil {
		t.Fatalf("merge detail %+v", d)
	}
	if d := events[2].Detail; d == nil || d.Cause != nil || *d.Next != "E4" || events[1].Detail != nil {
		t.Fatalf("gate pass detail %+v, prompt detail %+v", d, events[1].Detail)
	}
	// the goal scope renumbers: resolved_by follows its event, or goes null when that event is not in the list
	old := [][2]string{{"T-1", "E1"}, {"T-1", "E3"}}
	two := []forkFlowEvent{{ID: "E10", Rejection: got[0]}, {ID: "E11"}}
	forkFlowRenumberRejections(two, old)
	if r := two[0].Rejection; r.ResolvedBy == nil || *r.ResolvedBy != "E11" || *got[0].ResolvedBy != "E3" {
		t.Fatalf("renumbered resolved_by %v (the task's own copy %v)", r.ResolvedBy, *got[0].ResolvedBy)
	}
}
