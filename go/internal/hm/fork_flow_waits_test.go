package hm

import (
	"reflect"
	"testing"
)

func TestForkFlowWaitReasons(t *testing.T) {
	n := func(v int64) *int64 { return &v }
	s := func(v string) *string { return &v }
	const pr = "https://github.com/example/app/pull/3"
	span := func(a, b int64) forkFlowSpan { return forkFlowSpan{StartS: n(a), EndS: n(b), Kind: FlowSpanWait} }
	f := &ForkFlow{
		Nodes: []forkFlowNodeOut{{ID: FlowNodeWait}},
		Edges: []forkFlowEdgeOut{
			{ID: FlowEdgeDispatch, Label: "dispatch", Waits: []forkFlowWait{{TaskID: "T-2", StartS: n(0), EndS: n(50)}}},
			{ID: FlowEdgeToJudge, Label: "to judge", Waits: []forkFlowWait{{TaskID: "T-1", StartS: n(100), EndS: n(200)}}},
		},
		Lanes: []forkFlowLaneOut{{ID: FlowNodeWait, Rows: []forkFlowRow{{Spans: []forkFlowSpan{span(10, 40), span(120, 150), span(300, 400), span(500, 600)}}}}},
	}
	f.Nodes[0].CurrentS, f.Nodes[0].Note = n(100), s(flowWaitCI)
	f.Nodes[0].Links = []forkFlowLink{{Label: flowLinkPR + " T-1", URL: pr}}
	forkFlowWaitReasons(f, map[string]string{"T-1": pr, "T-2": pr})
	sp := f.Lanes[0].Rows[0].Spans
	got := [][2]any{}
	for _, x := range sp {
		got = append(got, [2]any{*x.Note, x.Links})
	}
	want := [][2]any{
		{"dispatch: T-2", []forkFlowLink{}}, // queued: no PR link
		{"to judge: T-1", []forkFlowLink{{Label: flowLinkPR + " T-1", URL: pr}}},
		{flowWaitUnknown, []forkFlowLink{}},
		{flowWaitCI, []forkFlowLink{{Label: flowLinkPR + " T-1", URL: pr}}}, // the wait going on now: the box's own reason
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v\nwant %v", got, want)
	}
}
