package hm

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// Fixture data (flowMetricsFixture), not a real run: the merged task waits 60 s for its session, 600 s in two CI
// waits and 300 s for the merge.
func TestRankFlowWaitsSumsEachArrowLongestFirst(t *testing.T) {
	f := flowTaskOf(t, flowMetricsFixture(t), flowTestMerged)
	raw, err := json.Marshal(f) // the command's path: the payload as served, read back
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := PrintFlowWaitRank(bytes.NewReader(raw), &out, true, FlowWaitFilter{}); err != nil {
		t.Fatal(err)
	}
	var ranks []FlowWaitRank
	if err := json.Unmarshal(out.Bytes(), &ranks); err != nil {
		t.Fatal(err)
	}
	if len(ranks) < 3 || ranks[0].Edge != FlowEdgeToCI || ranks[0].Waits != 2 || ranks[1].Edge != FlowEdgeMerge || ranks[1].WaitS != 300 {
		t.Fatalf("ranking: %+v", ranks)
	}
	var ci int64
	for _, w := range flowEdge(f, FlowEdgeToCI).Waits {
		ci += *w.WaitS
	}
	if ranks[0].WaitS != ci || ci < 600 {
		t.Errorf("CI sum %d, want both waits (%d)", ranks[0].WaitS, ci)
	}
	if f.ElapsedS == nil || ranks[0].Share != float64(ci)/float64(*f.ElapsedS) {
		t.Errorf("share %v of %v", ranks[0].Share, f.ElapsedS)
	}
	out.Reset()
	if err := PrintFlowWaitRank(bytes.NewReader(raw), &out, false, FlowWaitFilter{}); err != nil || !strings.Contains(out.String(), "secs") {
		t.Errorf("table: %v %q", err, out.String())
	}
	if err := PrintFlowWaitRank(strings.NewReader("{"), &out, false, FlowWaitFilter{}); err == nil {
		t.Error("a broken payload must fail")
	}
}

func TestFlowWaitFilter(t *testing.T) {
	f := flowTaskOf(t, flowMetricsFixture(t), flowTestMerged)
	raw, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	run := func(asJSON bool, flt FlowWaitFilter) string {
		var out bytes.Buffer
		if err := PrintFlowWaitRank(bytes.NewReader(raw), &out, asJSON, flt); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	edges := func(flt FlowWaitFilter) []string {
		var ranks []FlowWaitRank
		if err := json.Unmarshal([]byte(run(true, flt)), &ranks); err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, r := range ranks {
			ids = append(ids, r.Edge)
		}
		return ids
	}
	all := edges(FlowWaitFilter{})
	if len(all) < 3 || all[0] != FlowEdgeToCI || all[1] != FlowEdgeMerge {
		t.Fatalf("unfiltered: %v", all)
	}
	if got := edges(FlowWaitFilter{Top: 1}); len(got) != 1 || got[0] != FlowEdgeToCI {
		t.Errorf("top 1: %v", got)
	}
	if got := edges(FlowWaitFilter{MinS: 301}); slices.Contains(got, FlowEdgeMerge) || len(got) == 0 || got[0] != FlowEdgeToCI {
		t.Errorf("min 301: %v", got)
	}
	if got := edges(FlowWaitFilter{Top: 1, MinS: 301}); len(got) != 1 || got[0] != FlowEdgeToCI {
		t.Errorf("both: %v", got)
	}
	if got := edges(FlowWaitFilter{Top: 100}); !slices.Equal(got, all) {
		t.Errorf("top above the count: %v", got)
	}
	if run(false, FlowWaitFilter{}) != run(false, FlowWaitFilter{Top: 0, MinS: 0}) || strings.Count(run(false, FlowWaitFilter{Top: 1}), "\n") != 2 {
		t.Error("table filter")
	}
}
