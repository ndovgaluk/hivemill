package hm

import (
	"factory/go/internal/kit/spend"
	"fmt"
	"math"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"
)

// The flow's numbers (docs/fork-flow.md "Numbers and findings", HM-117): waits on the arrows, totals, findings and
// phases, and the goal scope. Ports of main's web/flow.py (_wait_sev, the waits) and web/flow_findings.py (the
// detectors whose inputs the Go runner records, the phases).

const (
	flowNoteNoStart = "no session start recorded"

	ForkFlowGoalPath   = "/api/fork/v1/flow/goal"
	forkFlowGoalQuery  = "g"
	ForkFlowScopeGoal  = "goal"
	flowErrNoGoal      = "no goal "
	flowErrBadGoal     = "a goal id is needed"
	flowTargetNode     = "node"
	flowTargetEdge     = "edge"
	flowFindingID      = "F"
	flowPhaseID        = "p"
	flowSummaryNames   = 3
	flowDefaultSize    = 0.5
	flowWaitLaneRowSep = ": "
)

// Detector kinds (main's flow_findings.Kind; unstaffed_review, unattributed_cost and goal_overhead are not here).
const (
	FlowFindLongWait     = "long_wait"
	FlowFindRejections   = "rejections"
	FlowFindMissingStart = "missing_start"
)

var flowFindTitles = map[string]string{FlowFindLongWait: "Long wait", FlowFindRejections: "Rejections",
	FlowFindMissingStart: "Missing start"}

// Phase titles: main's PhaseTitle, with Dispatch for main's Spec (the Go runner has no spec stage).
const (
	flowPhaseSetup    = "Goal setup"
	flowPhaseWrapUp   = "Wrap-up"
	flowPhaseDispatch = "Dispatch"
	flowPhaseCoding   = "Coding attempt %d"
	flowPhaseReview   = "Review and QA attempt %d"
	flowPhaseMerge    = "Merge"
)

type forkFlowTarget struct {
	Kind string `json:"kind"`
	ID   string `json:"id"`
}

type forkFlowFinding struct {
	ID       string         `json:"id"`
	Kind     string         `json:"kind"`
	Severity string         `json:"severity"`
	Title    string         `json:"title"`
	Text     string         `json:"text"`
	Target   forkFlowTarget `json:"target"`
	Node     *string        `json:"node"`
	size     float64
}

type forkFlowSpanRef struct {
	Lane  string `json:"lane"`
	Row   string `json:"row"`
	Index int    `json:"index"`
}

type forkFlowPhase struct {
	ID       string            `json:"id"`
	Title    string            `json:"title"`
	Summary  string            `json:"summary"`
	EventIDs []string          `json:"event_ids"`
	SpanRefs []forkFlowSpanRef `json:"span_refs"`
}

// forkFlowWaitSev is main's _wait_sev.
func forkFlowWaitSev(s *int64) string {
	switch {
	case s == nil:
		return FlowSevOK
	case *s >= int64(biUI(biFlowWaitBadS)):
		return FlowSevBad
	case *s >= int64(biUI(biFlowWaitWarnS)):
		return FlowSevWarn
	}
	return FlowSevOK
}

// forkFlowWaitMax is an arrow's wait (the longest known one) and its severity.
func forkFlowWaitMax(ws []forkFlowWait) (*int64, string) {
	var m *int64
	for _, w := range ws {
		if w.WaitS != nil && (m == nil || *w.WaitS > *m) {
			m = w.WaitS
		}
	}
	return m, forkFlowWaitSev(m)
}

func forkFlowWaitOpen(ws []forkFlowWait) bool {
	return slices.ContainsFunc(ws, func(w forkFlowWait) bool { return w.Open })
}

// forkFlowWaits are the waits of one task per arrow, from real timestamps; an open wait counts until now:
// dispatch until the task's session starts (ps), gate passed until the CI result (gc: red, the judge starts, or the
// merge), the judge's merge verdict until the merge (jm), held until approved or the end (ch).
func forkFlowWaits(task string, steps []TraceStep, ts []time.Time, sessions []flowSession, off func(time.Time) *int64,
	terminal bool, now time.Time) map[string][]forkFlowWait {
	out := map[string][]forkFlowWait{}
	add := func(edge string, a, b time.Time, open bool, note string) {
		w := forkFlowWait{TaskID: task, StartS: off(a), Open: open, Note: strPtr(note)}
		if !a.IsZero() && !b.IsZero() && !b.Before(a) {
			w.WaitS, w.EndS = flowPtr(int64(b.Sub(a).Seconds())), off(b)
		}
		out[edge] = append(out[edge], w)
	}
	var starts []time.Time
	noStart := false
	for _, x := range sessions {
		if x.role != flowRoleTask {
			continue
		}
		if x.start.IsZero() {
			noStart = true
		} else {
			starts = append(starts, x.start)
		}
	}
	// the first later step that ends a wait begun at step i; -1: none yet
	next := func(i int, ends func(TraceStep) bool) int {
		for j := i + 1; j < len(steps); j++ {
			if ends(steps[j]) {
				return j
			}
		}
		return -1
	}
	judgeStart := func(st TraceStep) bool { return st.Kind == flowEvStarted && st.Role == flowRoleJudge }
	for i, st := range steps {
		var edge string
		var ends func(TraceStep) bool
		switch {
		case st.Kind == flowEvDispatched:
			until := time.Time{}
			if j := next(i, func(x TraceStep) bool { return x.Kind == flowEvDispatched }); j >= 0 {
				until = ts[j]
			}
			var first time.Time
			for _, s := range starts {
				if !s.Before(ts[i]) && (until.IsZero() || s.Before(until)) && (first.IsZero() || s.Before(first)) {
					first = s
				}
			}
			switch {
			case !first.IsZero():
				add(FlowEdgeDispatch, ts[i], first, false, "")
			case noStart:
				add(FlowEdgeDispatch, ts[i], time.Time{}, false, flowNoteNoStart)
			case !terminal && until.IsZero():
				add(FlowEdgeDispatch, ts[i], now, true, "")
			}
			continue
		case st.Kind == flowEvPassed:
			edge = FlowEdgeToCI
			ends = func(x TraceStep) bool { return x.Kind == flowEvRed || judgeStart(x) || x.Kind == flowEvMerged }
		case st.Kind == flowEvVerdict && !judgeRejected(st):
			edge = FlowEdgeMerge
			ends = func(x TraceStep) bool { return x.Kind == flowEvMerged }
		case st.Kind == flowEvHeld:
			edge = FlowEdgeHold
			ends = func(x TraceStep) bool { return x.Kind == flowEvApproved || terminalEvents[x.Kind] }
		default:
			continue
		}
		if j := next(i, ends); j >= 0 {
			add(edge, ts[i], ts[j], false, "")
		} else if !terminal {
			add(edge, ts[i], now, true, "")
		}
	}
	return out
}

// fmtFlowS is main's fmt_s: 45s, 2m 05s, 1h 05m.
func fmtFlowS(s int64) string {
	switch {
	case s >= 3600:
		return fmt.Sprintf("%dh %02dm", s/3600, s%3600/60)
	case s >= 60:
		return fmt.Sprintf("%dm %02ds", s/60, s%60)
	}
	return fmt.Sprintf("%ds", s)
}

func flowPlural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func flowEdgeOf(f *ForkFlow, id string) *forkFlowEdgeOut {
	for i := range f.Edges {
		if f.Edges[i].ID == id {
			return &f.Edges[i]
		}
	}
	return nil
}

func flowNodeLabel(f *ForkFlow, id string) string {
	for _, n := range f.Nodes {
		if n.ID == id {
			return n.Label
		}
	}
	return id
}

// forkFlowFindings runs the detectors on a built payload: worst first, then the larger effect.
func forkFlowFindings(f *ForkFlow) []forkFlowFinding {
	share := func(part int64) (float64, bool) {
		if f.ElapsedS == nil || *f.ElapsedS == 0 {
			return flowDefaultSize, false
		}
		return float64(part) / float64(*f.ElapsedS), true
	}
	var out []forkFlowFinding
	// long_wait: the longest wait before a session started
	if e := flowEdgeOf(f, FlowEdgeDispatch); e != nil {
		var w *forkFlowWait
		for i := range e.Waits {
			if x := &e.Waits[i]; x.WaitS != nil && (w == nil || *x.WaitS > *w.WaitS) {
				w = x
			}
		}
		if w != nil && *w.WaitS >= int64(biUI(biFlowWaitWarnS)) {
			text := fmt.Sprintf("%s waited %s before its session started", w.TaskID, fmtFlowS(*w.WaitS))
			if w.Open {
				text += " (still waiting)"
			}
			sz, ok := share(*w.WaitS)
			if ok && sz <= 1 {
				text += fmt.Sprintf(", %d%% of elapsed", int(math.Round(sz*100)))
			}
			out = append(out, forkFlowFinding{Kind: FlowFindLongWait, Severity: forkFlowWaitSev(w.WaitS), Text: text,
				Target: forkFlowTarget{flowTargetEdge, FlowEdgeDispatch}, Node: flowPtr(FlowNodeSession), size: sz})
		}
		// missing_start: a session without a recorded start, so its time is unknown
		for _, w := range e.Waits {
			if w.WaitS == nil && w.Note != nil && *w.Note == flowNoteNoStart {
				out = append(out, forkFlowFinding{Kind: FlowFindMissingStart, Severity: FlowSevWarn,
					Text:   w.TaskID + ": no session start was recorded, so its session time is unknown",
					Target: forkFlowTarget{flowTargetNode, FlowNodeSession}, Node: flowPtr(FlowNodeSession), size: flowDefaultSize})
			}
		}
	}
	// rejections: one per box that rejected (the gate, the judge), on that box
	merged := map[string]bool{}
	var order []string
	count := map[string]int{}
	for _, e := range f.Events {
		if e.Edge != nil && *e.Edge == FlowEdgeMerge && e.TaskID != nil {
			merged[*e.TaskID] = true
		}
		if e.Kind == FlowKindVerdict && e.Severity == FlowSevBad && e.FromNode != nil {
			if count[*e.FromNode] == 0 {
				order = append(order, *e.FromNode)
			}
			count[*e.FromNode]++
		}
	}
	for _, node := range order {
		last := map[string]string{}
		for _, e := range f.Events { // in time order: the box's last verdict per task wins
			if e.Kind == FlowKindVerdict && e.FromNode != nil && *e.FromNode == node && e.TaskID != nil {
				last[*e.TaskID] = e.Severity
			}
		}
		var still []string
		for task, sev := range last {
			if sev == FlowSevBad && !merged[task] {
				still = append(still, task)
			}
		}
		sort.Strings(still)
		n := count[node]
		text := flowPlural(n, "rejection") + " by " + flowNodeLabel(f, node) + ", all resolved"
		sev := FlowSevWarn
		if len(still) > 0 {
			text = fmt.Sprintf("%s by %s, %d still open (%s)", flowPlural(n, "rejection"), flowNodeLabel(f, node), len(still),
				strings.Join(still, ", "))
			sev = FlowSevBad
		}
		target := forkFlowTarget{flowTargetNode, node}
		if node == FlowNodeGate {
			target = forkFlowTarget{flowTargetEdge, FlowEdgeBlocked}
		}
		out = append(out, forkFlowFinding{Kind: FlowFindRejections, Severity: sev, Text: text, Target: target,
			Node: flowPtr(node), size: float64(n)})
	}
	out = append(out, forkFlowCostFindings(f)...)
	sort.SliceStable(out, func(i, j int) bool {
		if a, b := flowSevRank[out[i].Severity], flowSevRank[out[j].Severity]; a != b {
			return a > b
		}
		return out[i].size > out[j].size
	})
	for i := range out {
		out[i].ID, out[i].Title = flowFindingID+fmt.Sprint(i+1), flowFindTitles[out[i].Kind]
	}
	if out == nil {
		out = []forkFlowFinding{}
	}
	return out
}

// flowSummary is main's _summary: who acted, then what.
func flowSummary(evs []forkFlowEvent) string {
	var who []string
	msgs, verdicts, rej, status := 0, 0, 0, 0
	for _, e := range evs {
		name := ""
		if e.From != nil {
			name = *e.From
		} else if e.FromNode != nil {
			name = *e.FromNode
		}
		if name != "" && !slices.Contains(who, name) {
			who = append(who, name)
		}
		switch e.Kind {
		case FlowKindMsg:
			msgs++
		case FlowKindVerdict:
			verdicts++
			if e.Severity == FlowSevBad {
				rej++
			}
		case FlowKindStatus:
			status++
		}
	}
	named := who[:min(len(who), flowSummaryNames)]
	names := ""
	switch {
	case len(who) > flowSummaryNames:
		names = fmt.Sprintf("%s and %d more", strings.Join(named, ", "), len(who)-flowSummaryNames)
	case len(named) > 1:
		names = strings.Join(named[:len(named)-1], ", ") + " and " + named[len(named)-1]
	case len(named) == 1:
		names = named[0]
	}
	var parts []string
	if msgs > 0 {
		parts = append(parts, flowPlural(msgs, "message"))
	}
	if verdicts > 0 {
		p := flowPlural(verdicts, "verdict")
		if rej > 0 {
			p += fmt.Sprintf(" (%d rejected)", rej)
		}
		parts = append(parts, p)
	}
	if status > 0 {
		parts = append(parts, flowPlural(status, "status update"))
	}
	if names == "" {
		return strings.Join(parts, ", ") + "."
	}
	return names + ": " + strings.Join(parts, ", ") + "."
}

type flowGroup struct {
	title string
	evs   []forkFlowEvent
	task  *string // nil: any task's spans; the goal's setup and wrap-up name no task (flowNoTask)
}

var flowNoTask = flowPtr("")

// flowPhaseList is main's _phase_list: empty groups are left out; a phase's spans start inside its time range.
func flowPhaseList(f *ForkFlow, groups []flowGroup) []forkFlowPhase {
	out := []forkFlowPhase{}
	for _, g := range groups {
		if len(g.evs) == 0 {
			continue
		}
		var lo, hi *int64
		ids := []string{}
		for _, e := range g.evs {
			ids = append(ids, e.ID)
			if e.TS != nil {
				if lo == nil || *e.TS < *lo {
					lo = e.TS
				}
				if hi == nil || *e.TS > *hi {
					hi = e.TS
				}
			}
		}
		refs := []forkFlowSpanRef{}
		for _, l := range f.Lanes {
			if l.ID == FlowNodeWait || lo == nil { // a wait is not a session
				continue
			}
			for _, r := range l.Rows {
				task := ""
				if r.TaskID != nil {
					task = *r.TaskID
				}
				if g.task != nil && task != *g.task {
					continue
				}
				for i, sp := range r.Spans {
					if sp.StartS != nil && *lo <= *sp.StartS && *sp.StartS <= *hi {
						refs = append(refs, forkFlowSpanRef{Lane: l.ID, Row: r.Name, Index: i})
					}
				}
			}
		}
		out = append(out, forkFlowPhase{ID: flowPhaseID + fmt.Sprint(len(out)+1), Title: g.title, Summary: flowSummary(g.evs),
			EventIDs: ids, SpanRefs: refs})
	}
	return out
}

// forkFlowTaskPhases: Dispatch, Coding attempt N (each stretch of the session's work), Review and QA attempt N (each
// gate pass), Merge; every event lands in the phase whose mark is the last at or before it.
func forkFlowTaskPhases(f *ForkFlow) []forkFlowPhase {
	type mark struct {
		at    int64
		title string
	}
	marks := []mark{{math.MinInt64, flowPhaseDispatch}}
	coding := slices.Clone(f.coding)
	slices.Sort(coding)
	for i, s := range coding {
		marks = append(marks, mark{s, fmt.Sprintf(flowPhaseCoding, i+1)})
	}
	n, merge := 0, int64(math.MaxInt64)
	for _, e := range f.Events {
		if e.Edge == nil || e.TS == nil {
			continue
		}
		switch *e.Edge {
		case FlowEdgeToCI:
			n++
			marks = append(marks, mark{*e.TS, fmt.Sprintf(flowPhaseReview, n)})
		case FlowEdgeMerge:
			merge = min(merge, *e.TS)
		}
	}
	if merge != math.MaxInt64 {
		marks = append(marks, mark{merge, flowPhaseMerge})
	}
	sort.SliceStable(marks, func(i, j int) bool { return marks[i].at < marks[j].at })
	groups := make([]flowGroup, len(marks))
	for i, m := range marks {
		groups[i] = flowGroup{title: m.title}
	}
	for _, e := range f.Events {
		i := 0
		if e.TS != nil {
			i = max(0, sort.Search(len(marks), func(k int) bool { return marks[k].at > *e.TS })-1)
		}
		groups[i].evs = append(groups[i].evs, e)
	}
	return flowPhaseList(f, groups)
}

// forkFlowGoalPhases: Goal setup, one phase per task in order of first activity, Wrap-up (main's _goal_phases).
func forkFlowGoalPhases(f *ForkFlow, titles map[string]string) []forkFlowPhase {
	first, last := map[string]int64{}, map[string]int64{}
	for _, e := range f.Events {
		if e.TaskID == nil || e.TS == nil {
			continue
		}
		t := *e.TaskID
		if v, ok := first[t]; !ok || *e.TS < v {
			first[t] = *e.TS
		}
		if v, ok := last[t]; !ok || *e.TS > v {
			last[t] = *e.TS
		}
	}
	order := make([]string, 0, len(first))
	for t := range first {
		order = append(order, t)
	}
	sort.Slice(order, func(i, j int) bool {
		if first[order[i]] != first[order[j]] {
			return first[order[i]] < first[order[j]]
		}
		return order[i] < order[j]
	})
	groups := []flowGroup{{title: flowPhaseSetup, task: flowNoTask}}
	for _, t := range order {
		title := t
		if titles[t] != "" {
			title += flowWaitLaneRowSep + titles[t]
		}
		groups = append(groups, flowGroup{title: title, task: flowPtr(t)})
	}
	groups = append(groups, flowGroup{title: flowPhaseWrapUp, task: flowNoTask})
	for _, e := range f.Events { // every goal event names its task: the Go runner records no goal-level steps
		i := 0
		if e.TaskID != nil {
			if k := slices.Index(order, *e.TaskID); k >= 0 {
				i = k + 1
			}
		}
		groups[i].evs = append(groups[i].evs, e)
	}
	return flowPhaseList(f, groups)
}

// flowGoalState folds the tasks' states of one box: live, then fail, then done, then pending, else idle.
func flowGoalState(states []string) string {
	for _, want := range []string{FlowStateLive, FlowStateFail, FlowStateDone, FlowStatePending} {
		if slices.Contains(states, want) {
			return want
		}
	}
	return FlowStateIdle
}

func flowShift(p *int64, by int64) *int64 {
	if p == nil {
		return nil
	}
	return flowPtr(*p + by)
}

// ForkFlowGoal is the flow of a goal: the payloads of its tasks of this factory folded into one. Boxes take the
// folded state and the summed time, arrows the summed counts and every wait, lanes one row per task's row, events of
// all tasks in time order, totals summed; the Waiting box is computed over every session of the goal.
func (s *obsServer) ForkFlowGoal(goal string, now time.Time) (*ForkFlow, int, string) {
	o, _, err := s.load(ObsFilter{})
	if err != nil {
		return nil, http.StatusInternalServerError, err.Error()
	}
	var tasks []*ObsTask
	for _, t := range o.Tasks {
		if t.Goal == goal && t.Origin == s.r.Machine() {
			tasks = append(tasks, t)
		}
	}
	if len(tasks) == 0 {
		return nil, http.StatusNotFound, flowErrNoGoal + goal
	}
	rd := s.redactor()
	titles := map[string]string{}
	var parts []*ForkFlow
	for _, t := range tasks {
		tr := rd.trace(s.traceV1(o, t))
		status := t.Row.Outcome
		if x, err := s.r.Store.Task(t.Task); err == nil && x != nil {
			status = x.Status
		}
		titles[t.Task] = tr.Title
		p := forkFlowBuild(o, t, tr, status, s.forkFlowShowText(rd), now)
		reqs, bad := spend.DefaultRequests.SessionRequests(s.r.forkFlowTranscripts(), forkFlowSessionIDs(p))
		forkFlowCost(p, reqs, bad)
		s.forkFlowEngine(p, t.Goal, t.Task) // HM-145: an engine run's diagram
		parts = append(parts, p)
	}
	g := forkFlowFold(goal, parts, now)
	if p := parts[0]; p.Workflow.Kind != ForkFlowKindRunner || p.Workflow.Note != nil { // the engine's diagram, or why not
		g.Workflow, g.Children, g.Layout, g.Groups = p.Workflow, p.Children, p.Layout, p.Groups
	}
	prOf := map[string]string{}
	for _, p := range parts {
		prOf[p.task] = p.pr
	}
	forkFlowWaitReasons(g, prOf)
	// goal overhead: this factory's sessions of the goal that belong to no task
	var over []string
	for id, x := range o.Sessions {
		if x.TaskKey == "" && x.Origin == s.r.Machine() && slices.ContainsFunc(x.Events, func(e Event) bool { return e.GoalID == goal }) {
			over = append(over, id)
		}
	}
	if len(over) > 0 {
		reqs, bad := spend.DefaultRequests.SessionRequests(s.r.forkFlowTranscripts(), over)
		var a flowAcc
		known := len(bad) == 0
		for _, id := range over {
			if reqs[id] == nil {
				known = false
			}
			for _, r := range reqs[id] {
				a.add(r)
			}
		}
		if c := a.costOf(); known && c != nil {
			g.Totals.OverheadCost = c
			if g.Totals.Cost != nil {
				g.Totals.Cost = flowPtr(math.Round((*g.Totals.Cost+*c)*1e6) / 1e6)
			}
		}
	} else {
		g.Totals.OverheadCost = flowPtr(0.0)
	}
	g.Findings = forkFlowFindings(g)
	if x, err := s.r.Store.Goal(goal); err == nil && x != nil {
		g.Title, g.Status = rd.title(x.Title), x.Status
	}
	g.Phases = forkFlowGoalPhases(g, titles)
	return g, http.StatusOK, ""
}

// forkFlowFold folds task payloads into the goal's.
func forkFlowFold(goal string, parts []*ForkFlow, now time.Time) *ForkFlow {
	var start time.Time
	for _, p := range parts {
		if st := localTime(p.Start); !st.IsZero() && (start.IsZero() || st.Before(start)) {
			start = st
		}
	}
	sort.SliceStable(parts, func(i, j int) bool { return localTime(parts[i].Start).Before(localTime(parts[j].Start)) })
	def := forkFlowDef(ForkFlowKindRunner)
	g := &ForkFlow{Scope: ForkFlowScopeGoal, ID: goal, GoalID: flowPtr(goal), Title: goal, Now: now.Format(time.RFC3339),
		ShowText: true, Groups: []forkFlowGroupOut{}, Findings: []forkFlowFinding{}, Children: []any{},
		Totals: forkFlowTotals{CostNote: flowPtr(flowCostNote)}, Workflow: forkFlowWorkflow{Kind: ForkFlowKindRunner},
		Layout: forkFlowGeometry(def), terminal: true}
	if !start.IsZero() {
		g.Start = start.Format(time.RFC3339)
	}
	states := map[string][]string{}
	var events []forkFlowEvent
	var agentS int64
	agentKnown := false
	end := start
	for pi, p := range parts {
		by := int64(0)
		if st := localTime(p.Start); !st.IsZero() && !start.IsZero() {
			by = int64(st.Sub(start).Seconds())
		}
		g.ShowText = g.ShowText && p.ShowText
		g.terminal = g.terminal && p.terminal
		g.sessions = append(g.sessions, p.sessions...)
		if pi == 0 {
			g.Totals.Cost, g.Totals.Tokens, g.Totals.UnattributedCost = p.Totals.Cost, p.Totals.Tokens, p.Totals.UnattributedCost
			g.Totals.CostNote, g.Totals.CostAsOf = p.Totals.CostNote, p.Totals.CostAsOf
		} else {
			if p.Totals.Cost == nil || g.Totals.Cost == nil {
				g.Totals.Cost, g.Totals.Tokens = nil, nil
			} else {
				g.Totals.Cost, g.Totals.Tokens = flowSumCost(g.Totals.Cost, p.Totals.Cost), flowSumTokens(g.Totals.Tokens, p.Totals.Tokens)
			}
			g.Totals.UnattributedCost = flowSumCost(g.Totals.UnattributedCost, p.Totals.UnattributedCost)
			g.Totals.CostNote = flowJoinNotes(g.Totals.CostNote, p.Totals.CostNote)
		}
		g.Totals.Rejections += p.Totals.Rejections
		g.Totals.Messages += p.Totals.Messages
		if p.Totals.AgentS != nil {
			agentS, agentKnown = agentS+*p.Totals.AgentS, true
		}
		if p.ElapsedS != nil {
			if e := localTime(p.Start).Add(time.Duration(*p.ElapsedS) * time.Second); e.After(end) {
				end = e
			}
		}
		for i, n := range p.Nodes {
			states[n.ID] = append(states[n.ID], n.State)
			if pi == 0 {
				g.Nodes = append(g.Nodes, n)
				g.Nodes[i].Agents = append([]forkFlowAgent{}, n.Agents...)
				g.Nodes[i].Links = append([]forkFlowLink{}, n.Links...)
				continue
			}
			x := &g.Nodes[i]
			x.Cost, x.Tokens = flowSumCost(x.Cost, n.Cost), flowSumTokens(x.Tokens, n.Tokens)
			x.CostNote = flowJoinNotes(x.CostNote, n.CostNote)
			x.Agents = append(x.Agents, n.Agents...)
			x.Links = append(x.Links, n.Links...)
			if n.WorkS != nil {
				x.WorkS = flowPtr(*n.WorkS + func() int64 {
					if x.WorkS == nil {
						return 0
					}
					return *x.WorkS
				}())
			}
		}
		for i, e := range p.Edges {
			ws := make([]forkFlowWait, len(e.Waits))
			for k, w := range e.Waits {
				w.StartS, w.EndS = flowShift(w.StartS, by), flowShift(w.EndS, by)
				ws[k] = w
			}
			if pi == 0 {
				e.Waits = ws
				g.Edges = append(g.Edges, e)
				continue
			}
			x := &g.Edges[i]
			x.Counts.Forward += e.Counts.Forward
			x.Counts.Back += e.Counts.Back
			x.Waits = append(x.Waits, ws...)
			x.Pending = x.Pending && e.Pending // the goal is past an arrow once one of its tasks is
			if flowSevRank[e.Severity] > flowSevRank[x.Severity] {
				x.Severity = e.Severity
			}
		}
		for i, l := range p.Lanes {
			if pi == 0 {
				g.Lanes = append(g.Lanes, forkFlowLaneOut{ID: l.ID, Node: l.Node, Label: l.Label, Rows: []forkFlowRow{}})
			}
			if l.ID == FlowNodeWait {
				continue
			}
			for _, r := range l.Rows {
				spans := make([]forkFlowSpan, len(r.Spans))
				for k, sp := range r.Spans {
					sp.StartS, sp.EndS = flowShift(sp.StartS, by), flowShift(sp.EndS, by)
					spans[k] = sp
				}
				r.Spans = spans
				g.Lanes[i].Rows = append(g.Lanes[i].Rows, r)
			}
		}
		for _, e := range p.Events {
			e.TS = flowShift(e.TS, by)
			events = append(events, e)
		}
	}
	for i := range g.Nodes {
		g.Nodes[i].State = flowGoalState(states[g.Nodes[i].ID])
	}
	for i := range g.Edges {
		g.Edges[i].WaitS, _ = forkFlowWaitMax(g.Edges[i].Waits)
		if !g.Edges[i].Pending {
			g.Edges[i].Pending = forkFlowWaitOpen(g.Edges[i].Waits)
		}
	}
	sort.SliceStable(events, func(i, j int) bool {
		a, b := events[i].TS, events[j].TS
		return a != nil && (b == nil || *a < *b)
	})
	old := make([][2]string, len(events))
	for i := range events {
		old[i] = [2]string{"", events[i].ID}
		if events[i].TaskID != nil {
			old[i][0] = *events[i].TaskID
		}
		if events[i].Incident == nil { // an engine incident keeps its W{id} key (main's Key.INCIDENT)
			events[i].ID = flowKeyEvent + fmt.Sprint(i+1)
			events[i].Key = events[i].ID
		}
	}
	forkFlowRenumberRejections(events, old)
	g.Events = events
	if g.Events == nil {
		g.Events = []forkFlowEvent{}
	}
	if agentKnown {
		g.Totals.AgentS = flowPtr(agentS)
	}
	if g.terminal {
		now = end
	}
	if !start.IsZero() && !now.Before(start) {
		g.ElapsedS = flowPtr(int64(now.Sub(start).Seconds()))
	}
	// the Waiting box and lane over every session of the goal
	total, current, gaps := forkFlowGaps(g.sessions, g.terminal, now)
	anyRunning := slices.ContainsFunc(g.sessions, func(x flowSession) bool { return x.running })
	for i := range g.Nodes {
		if n := &g.Nodes[i]; n.ID == FlowNodeWait {
			n.WorkS, n.CurrentS = total, nil
			n.State = FlowStateIdle
			if !g.terminal && !anyRunning && len(g.sessions) > 0 {
				n.State, n.CurrentS = FlowStateLive, current
			} else {
				n.Note, n.Links = nil, []forkFlowLink{}
			}
		}
	}
	for i := range g.Lanes {
		if g.Lanes[i].ID != FlowNodeWait || len(gaps) == 0 {
			continue
		}
		var spans []forkFlowSpan
		for _, gp := range gaps {
			spans = append(spans, forkFlowSpan{StartS: flowPtr(int64(gp[0].Sub(start).Seconds())),
				EndS: flowPtr(int64(gp[1].Sub(start).Seconds())), Kind: FlowSpanWait})
		}
		g.Lanes[i].Rows = []forkFlowRow{{Name: flowWaitRow, Spans: spans}}
	}
	return g
}

// flowSumCost adds two known costs; an unknown one is left out (the note says which).
func flowSumCost(a, b *float64) *float64 {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	return flowPtr(math.Round((*a+*b)*1e6) / 1e6)
}

func flowSumTokens(a, b *forkFlowTokens) *forkFlowTokens {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	return &forkFlowTokens{Input: a.Input + b.Input, Output: a.Output + b.Output, CacheRead: a.CacheRead + b.CacheRead,
		CacheWrite: a.CacheWrite + b.CacheWrite}
}

func flowJoinNotes(a, b *string) *string {
	switch {
	case a == nil:
		return b
	case b == nil || *a == *b:
		return a
	}
	return flowPtr(*a + "; " + *b)
}
