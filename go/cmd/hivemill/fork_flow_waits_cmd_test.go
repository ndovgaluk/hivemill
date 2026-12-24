package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"factory/go/internal/hm"
)

// flowWaitsPayload has three arrows with 30s, 5s and 120s of waits.
var flowWaitsPayload = `{"scope":"task","id":"T-1","edges":[
{"id":"` + hm.FlowEdgeDispatch + `","label":"dispatch","waits":[{"wait_s":30}]},
{"id":"` + hm.FlowEdgeToGate + `","label":"to gate","waits":[{"wait_s":5}]},
{"id":"` + hm.FlowEdgeToCI + `","label":"to ci","waits":[{"wait_s":100},{"wait_s":20}]}]}`

func runFlowWaitsCmd(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Main(append([]string{forkFlowWaitsWord}, args...), strings.NewReader(flowWaitsPayload), &out, &errb)
	return code, out.String(), errb.String()
}

func flowWaitsEdges(t *testing.T, args ...string) []string {
	t.Helper()
	code, out, errs := runFlowWaitsCmd(t, append(args, "--json", forkFlowWaitsStdin)...)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	var ranks []hm.FlowWaitRank
	if err := json.Unmarshal([]byte(out), &ranks); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, r := range ranks {
		ids = append(ids, r.Edge)
	}
	return ids
}

func eq(a []string, b ...string) bool { return strings.Join(a, ",") == strings.Join(b, ",") }

func TestFlowWaitsCmdNoFlags(t *testing.T) {
	if got := flowWaitsEdges(t); !eq(got, hm.FlowEdgeToCI, hm.FlowEdgeDispatch, hm.FlowEdgeToGate) {
		t.Fatalf("got %v", got)
	}
}

func TestFlowWaitsCmdTop(t *testing.T) {
	if got := flowWaitsEdges(t, "--top", "1"); !eq(got, hm.FlowEdgeToCI) {
		t.Fatalf("json: %v", got)
	}
	_, out, _ := runFlowWaitsCmd(t, "--top", "1", forkFlowWaitsStdin)
	if strings.Contains(out, "dispatch") || !strings.Contains(out, "to ci") {
		t.Fatalf("table:\n%s", out)
	}
}

func TestFlowWaitsCmdMinSeconds(t *testing.T) {
	if got := flowWaitsEdges(t, "--min-seconds", "10"); !eq(got, hm.FlowEdgeToCI, hm.FlowEdgeDispatch) {
		t.Fatalf("json: %v", got)
	}
	_, out, _ := runFlowWaitsCmd(t, "--min-seconds", "10", forkFlowWaitsStdin)
	if strings.Contains(out, "to gate") || !strings.Contains(out, "dispatch") {
		t.Fatalf("table:\n%s", out)
	}
}

func TestFlowWaitsCmdBothFlags(t *testing.T) {
	if got := flowWaitsEdges(t, "--min-seconds", "10", "--top", "1"); !eq(got, hm.FlowEdgeToCI) {
		t.Fatalf("got %v", got)
	}
}

func TestFlowWaitsCmdBadValue(t *testing.T) {
	for _, bad := range [][]string{{"--top", "-1"}, {"--top", "abc"}, {"--min-seconds", "-5"}, {"--min-seconds", "1.5"}} {
		code, _, errs := runFlowWaitsCmd(t, append(bad, forkFlowWaitsStdin)...)
		if code != 2 || !strings.Contains(errs, forkFlowWaitsUsage) {
			t.Errorf("%v: code %d, stderr %q", bad, code, errs)
		}
	}
}
