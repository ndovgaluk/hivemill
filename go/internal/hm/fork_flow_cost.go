package hm

import (
	"fmt"
	"math"
	"path/filepath"
	"sort"
	"strings"

	"factory/go/internal/kit/spend"
	"factory/go/internal/tokens"
)

// Tokens and cost per step (docs/fork-flow.md "Tokens and cost", HM-118), a port of main's web/flowcost.py fill. The
// requests come from spend.RequestCache.SessionRequests: upstream's transcript parsing and prices, one request at a
// time. Rule (main's): a request goes to the first step of its session at or after its time, so a step is charged
// what its session did since its previous step; requests after the session's last step are its after_last_event.
// A request is one line with one time, so it is never split. Unknown stays null with a note, never 0.

const (
	FlowFindUnattributed = "unattributed_cost"
	FlowFindOverhead     = "goal_overhead"

	flowNoteNoLog      = "no session log found for %s"
	flowNoteUnreadable = "session log could not be read"
	flowNoteUnpriced   = "a model in this step has no price"
	flowNoteNotSession = "not a step of a session"
	flowNotePartial    = "unknown for: %s"
)

func init() {
	flowFindTitles[FlowFindUnattributed] = "Unattributed cost"
	flowFindTitles[FlowFindOverhead] = "Goal overhead"
}

// flowAcc is the usage of one step, one session or one box.
type flowAcc struct {
	tok      forkFlowTokens
	cost     float64
	unpriced bool
}

func (a *flowAcc) add(r spend.PricedRequest) {
	a.tok.Input += r.Usage.Input
	a.tok.Output += r.Usage.Output
	a.tok.CacheRead += r.Usage.CacheRead
	a.tok.CacheWrite += r.Usage.CacheWrite5m + r.Usage.CacheWrite1h
	a.cost += r.Cost
	if !r.Priced && r.Usage != (tokens.Usage{}) {
		a.unpriced = true
	}
}

func (a *flowAcc) merge(b flowAcc) {
	a.tok.Input += b.tok.Input
	a.tok.Output += b.tok.Output
	a.tok.CacheRead += b.tok.CacheRead
	a.tok.CacheWrite += b.tok.CacheWrite
	a.cost += b.cost
	a.unpriced = a.unpriced || b.unpriced
}

func (a flowAcc) costOf() *float64 {
	if a.unpriced {
		return nil
	}
	return flowPtr(math.Round(a.cost*1e6) / 1e6)
}

func (a flowAcc) tokens() *forkFlowTokens { t := a.tok; return &t }

// forkFlowAfter is an agent's usage after its session's last step (types.ts Agent.after_last_event).
type forkFlowAfter struct {
	Tokens *forkFlowTokens `json:"tokens"`
	Cost   *float64        `json:"cost"`
}

// forkFlowTranscripts is the transcript root of this factory's sessions.
func (r *Runner) forkFlowTranscripts() string {
	return filepath.Join(r.Env.UserHome, ".claude", "projects")
}

// forkFlowSessionIDs is the ids of the payload's sessions.
func forkFlowSessionIDs(f *ForkFlow) []string {
	ids := make([]string, 0, len(f.sessions))
	for _, x := range f.sessions {
		ids = append(ids, x.id)
	}
	return ids
}

// forkFlowCost fills tokens and cost on the events, agents, boxes and totals of a task payload; the findings are
// computed again with the cost known.
func forkFlowCost(f *ForkFlow, reqs map[string][]spend.PricedRequest, bad map[string]bool) {
	byEvent := map[string][]int{}
	for i := range f.Events {
		if sid := f.Events[i].sid; sid != "" {
			byEvent[sid] = append(byEvent[sid], i)
		}
	}
	onBox := map[string]bool{}
	sessionAcc := map[string]*flowAcc{} // every session with a known usage
	problem := func(sid string) string {
		switch {
		case bad[sid]:
			return flowNoteUnreadable
		case reqs[sid] == nil:
			return fmt.Sprintf(flowNoteNoLog, sid)
		}
		return ""
	}
	for ni := range f.Nodes {
		n := &f.Nodes[ni]
		var box flowAcc
		known := 0
		var unknown []string
		for ai := range n.Agents {
			ag := &n.Agents[ai]
			sid := ""
			if ag.SessionID != nil {
				sid = *ag.SessionID
			}
			onBox[sid] = true
			if note := problem(sid); note != "" {
				for _, i := range byEvent[sid] {
					f.Events[i].Tokens, f.Events[i].Cost, f.Events[i].CostNote, f.Events[i].CostExact = nil, nil, flowPtr(note), false
				}
				ag.Cost, ag.AfterLastEvent = nil, nil
				unknown = append(unknown, sid)
				continue
			}
			steps := byEvent[sid]
			at := make([]int64, len(steps))
			for k, i := range steps {
				at[k] = localTime(f.Events[i].At).Unix()
			}
			acc := make([]flowAcc, len(steps))
			var after, total flowAcc
			for _, r := range reqs[sid] {
				k := sort.Search(len(at), func(k int) bool { return at[k] >= r.At.Unix() })
				if k == len(at) {
					after.add(r)
				} else {
					acc[k].add(r)
				}
			}
			for k, i := range steps {
				e := &f.Events[i]
				e.Tokens, e.Cost, e.CostExact, e.CostNote = acc[k].tokens(), acc[k].costOf(), acc[k].costOf() != nil, nil
				if e.Cost == nil {
					e.CostNote = flowPtr(flowNoteUnpriced)
				}
				total.merge(acc[k])
			}
			total.merge(after)
			sessionAcc[sid] = &total
			ag.Cost = total.costOf()
			ag.AfterLastEvent = forkFlowAfter{Tokens: after.tokens(), Cost: after.costOf()}
			if ag.Cost == nil {
				unknown = append(unknown, sid)
				continue
			}
			box.merge(total)
			known++
		}
		n.CostNote = nil
		if len(unknown) > 0 {
			n.CostNote = flowPtr(fmt.Sprintf(flowNotePartial, strings.Join(unknown, ", ")))
		}
		n.Tokens, n.Cost = nil, nil
		if known > 0 {
			n.Tokens, n.Cost = box.tokens(), box.costOf()
		}
	}
	for i := range f.Events {
		if e := &f.Events[i]; e.sid == "" || !onBox[e.sid] {
			e.Tokens, e.Cost, e.CostNote, e.CostExact = nil, nil, flowPtr(flowNoteNotSession), false
		}
	}
	// totals: every session of the task; the ones on no box are the unattributed part
	var all, off flowAcc
	var unknown []string
	for _, x := range f.sessions {
		a := sessionAcc[x.id]
		if a == nil && problem(x.id) == "" { // a session on no box: priced here
			a = &flowAcc{}
			for _, r := range reqs[x.id] {
				a.add(r)
			}
		}
		if a == nil || a.unpriced {
			unknown = append(unknown, x.id)
			continue
		}
		all.merge(*a)
		if !onBox[x.id] {
			off.merge(*a)
		}
	}
	t := &f.Totals
	t.CostAsOf = flowPtr(tokens.PricesAsOf)
	t.CostNote, t.Tokens, t.Cost = nil, nil, nil
	t.UnattributedCost = off.costOf()
	if len(unknown) > 0 {
		t.CostNote = flowPtr(fmt.Sprintf(flowNotePartial, strings.Join(unknown, ", ")))
	} else {
		t.Tokens, t.Cost = all.tokens(), all.costOf()
	}
	f.Findings = forkFlowFindings(f)
}

// flowMoney is main's money(): $1,234.50.
func flowMoney(c float64) string {
	s := fmt.Sprintf("%.2f", c)
	whole, frac, _ := strings.Cut(s, ".")
	var b strings.Builder
	for i, ch := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(ch)
	}
	return "$" + b.String() + "." + frac
}

// forkFlowCostFindings are main's unattributed and overhead detectors.
func forkFlowCostFindings(f *ForkFlow) []forkFlowFinding {
	t := f.Totals
	var out []forkFlowFinding
	share := func(part *float64) (float64, bool) {
		if part == nil || t.Cost == nil || *t.Cost == 0 {
			return 0, false
		}
		v := *part / *t.Cost
		return v, v >= biUIFloat(biFlowCostShareWarn)
	}
	if v, ok := share(t.UnattributedCost); ok {
		out = append(out, forkFlowFinding{Kind: FlowFindUnattributed, Severity: FlowSevWarn,
			Text:   fmt.Sprintf("%s of %s is not attributed to any session on the diagram", flowMoney(*t.UnattributedCost), flowMoney(*t.Cost)),
			Target: forkFlowTarget{flowTargetNode, FlowNodePlanner}, Node: flowPtr(FlowNodePlanner), size: v})
	}
	if v, ok := share(t.OverheadCost); ok && f.Scope == ForkFlowScopeGoal {
		out = append(out, forkFlowFinding{Kind: FlowFindOverhead, Severity: FlowSevWarn,
			Text:   fmt.Sprintf("%s of %s is goal overhead (sessions of the goal without a task)", flowMoney(*t.OverheadCost), flowMoney(*t.Cost)),
			Target: forkFlowTarget{flowTargetNode, FlowNodeBoss}, Node: flowPtr(FlowNodeBoss), size: v})
	}
	return out
}
