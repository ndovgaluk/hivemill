package hm

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"time"
)

// A goal run by the story-run engine (HM-145, main's web/flow.py read_run, _engine_state, _node_note and the
// incidents): its flow uses the engine diagram of its workflow and CI mode. The runner payload is built as for any
// task, then folded onto the engine diagram: boxes and arrows the two share keep their states, counts and events;
// the runner's session becomes the Builder, its planner the Engine; the child reviewers' sessions fill the Reviewer
// (child) box; the run, its children and its incidents come from workflow.db, opened read-only and never created.

const (
	flowNoteDBUnreadable = "workflow.db unreadable"
	flowKeyIncident      = "W"
	flowTableIncidents   = "incidents"
	flowNoteRun          = "run "
	flowNoteHandMerge    = "by hand on GitHub"
	flowTitleHandMerge   = "merged by hand on GitHub (outside the factory gate)"
	flowOriginChosen     = "chosen"
	flowOriginGiven      = "given"
)

var (
	flowRunLive      = []string{WorkflowRunStarting, WorkflowRunBuilding, WorkflowRunBuilt, WorkflowRunMerging, WorkflowRunGating, WorkflowRunLanding, WorkflowRunLinking, WorkflowRunReporting, WorkflowRunClosing, WorkflowRunAnnouncing}
	flowRunFailed    = []string{WorkflowRunFailed, WorkflowRunBlocked}
	flowRunPastTests = []string{WorkflowRunLanding, WorkflowRunLinking, WorkflowRunReporting, WorkflowRunClosing, WorkflowRunAnnouncing, WorkflowRunDone}
	flowChildFixing  = []string{WorkflowChildFixing, WorkflowChildStuck}
	flowChildDone    = []string{WorkflowChildReviewed, WorkflowChildReported, WorkflowChildDone}
	flowIncidentSev  = map[string]string{WorkflowKindRejection: FlowSevBad, WorkflowKindFailure: FlowSevBad,
		WorkflowKindEscalation: FlowSevBad, WorkflowKindWarning: FlowSevWarn}
	flowOrigins = map[string]string{WorkflowEventChosen: flowOriginChosen, WorkflowEventGiven: flowOriginGiven}
	// the runner diagram's boxes and arrows that are others on the engine's
	flowEngineNode = map[string]string{FlowNodeSession: FlowNodeBuilder, FlowNodePlanner: FlowNodeEngine, FlowNodeHeld: FlowNodeCI}
	flowEngineEdge = map[string]string{FlowEdgeDispatch: FlowEdgeKickoff, FlowEdgeToGate: FlowEdgePRGate, FlowEdgeHold: ""}
)

type forkFlowChild struct {
	Key    string `json:"key"`
	Story  string `json:"story"`
	State  string `json:"state"`
	Rounds int    `json:"rounds"`
}

type forkFlowIncident struct {
	Kind    string  `json:"kind"`
	Cause   string  `json:"cause"`
	Summary string  `json:"summary"`
	Child   *string `json:"child"`
	Round   *int    `json:"round"`
}

type flowIncidentRow struct {
	id                          int
	child                       sql.NullString
	kind, cause, actor, summary string
	round                       sql.NullInt64
	created                     string
}

// flowEngineRun is one run of workflow.db.
type flowEngineRun struct {
	goal, story, kind, task, state, ci, origin string
	children                                   []forkFlowChild
	incidents                                  []flowIncidentRow
}

// forkFlowReadRun is the engine run of goal (or whose task is task). No workflow.db or no run: nil, "" (the runner
// diagram). A file that cannot be read, or of another user_version: nil and the note the header shows.
func forkFlowReadRun(stateDir, goal, task string) (*flowEngineRun, string) {
	path := filepath.Join(stateDir, WorkflowStateFile)
	if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() {
		return nil, ""
	}
	q := url.Values{}
	q.Set("mode", "ro")
	q.Add("_pragma", "query_only(1)")
	db, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Path: path, RawQuery: q.Encode()}).String())
	if err != nil {
		return nil, flowNoteDBUnreadable + ": " + err.Error()
	}
	defer db.Close()
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return nil, flowNoteDBUnreadable + ": " + err.Error()
	}
	if version != WorkflowStateVersion {
		return nil, fmt.Sprintf("%s: user_version %d, expected %d", flowNoteDBUnreadable, version, WorkflowStateVersion)
	}
	r := &flowEngineRun{}
	var t, ci sql.NullString
	err = db.QueryRow(`SELECT goal_id, story_key, workflow, task_id, state, ci FROM runs WHERE goal_id=? OR (?<>'' AND task_id=?)
		ORDER BY goal_id=? DESC LIMIT 1`, goal, task, task, goal).Scan(&r.goal, &r.story, &r.kind, &t, &r.state, &ci)
	if err == sql.ErrNoRows {
		return nil, ""
	}
	if err != nil {
		return nil, flowNoteDBUnreadable + ": " + err.Error()
	}
	r.task, r.ci = t.String, ci.String
	if !slices.Contains(ForkFlowEngineKinds, r.kind) {
		r.kind = WorkflowHuge // an unknown name: the fullest diagram
	}
	if !slices.Contains(ForkFlowEngineCI, r.ci) {
		r.ci = WorkflowCIGitHub
	}
	rows, err := db.Query(`SELECT c.child_key, c.story_key, c.state, c.rounds FROM children c LEFT JOIN run_stories s
		ON s.goal_id=c.goal_id AND s.story_key=c.story_key WHERE c.goal_id=? ORDER BY COALESCE(s.position, 0), c.position, c.child_key`, r.goal)
	if err != nil {
		return nil, flowNoteDBUnreadable + ": " + err.Error()
	}
	for rows.Next() {
		var c forkFlowChild
		if err := rows.Scan(&c.Key, &c.Story, &c.State, &c.Rounds); err == nil {
			r.children = append(r.children, c)
		}
	}
	rows.Close()
	rows, err = db.Query(`SELECT id, child_key, kind, cause, COALESCE(actor, ''), round, summary, created FROM incidents
		WHERE goal_id=? ORDER BY id`, r.goal)
	if err != nil {
		return nil, flowNoteDBUnreadable + ": " + err.Error()
	}
	for rows.Next() {
		var i flowIncidentRow
		if err := rows.Scan(&i.id, &i.child, &i.kind, &i.cause, &i.actor, &i.round, &i.summary, &i.created); err == nil {
			r.incidents = append(r.incidents, i)
		}
	}
	rows.Close()
	return r, ""
}

// forkFlowEngine folds f (the runner payload of a task) onto the engine diagram when its goal is an engine run.
func (s *obsServer) forkFlowEngine(f *ForkFlow, goal, task string) {
	run, note := forkFlowReadRun(s.r.Env.StateDir(), goal, task)
	if run == nil {
		f.Workflow.Note = strPtr(note)
		return
	}
	if st, err := s.r.forkSQLite(); err == nil {
		run.origin = flowOrigins[st.ForkLastAction(WorkflowEventEntity, run.goal, WorkflowEventChosen, WorkflowEventGiven)]
	}
	forkFlowOnEngine(f, run)
	f.Workflow.TsrURL = forkTsrDerived(s.r.Store).WebURL
}

const forkDerivedStoryRun = "story_run"

// forkStoryRunView is derived.story_run on a goal page whose goal is an engine run (HM-146): the Goal screen's card.
type forkStoryRunView struct {
	Story     string `json:"story"`
	Workflow  string `json:"workflow"`
	CI        string `json:"ci"`
	CIText    string `json:"ci_text"`
	State     string `json:"state"`
	Children  int    `json:"children"`
	Reviewed  int    `json:"reviewed"`
	Incidents int    `json:"open_incidents"` // since the owner's last resume, the cut the engine counts from
}

func (r *Runner) forkStoryRunDerived(p *obsPage) *forkStoryRunView {
	if p.GoalPg == nil { // the goal page (its kind is "goals", the section)
		return nil
	}
	run, _ := forkFlowReadRun(r.Env.StateDir(), p.GoalPg.ID, "")
	if run == nil {
		return nil
	}
	v := &forkStoryRunView{Story: run.story, Workflow: run.kind, CI: run.ci, CIText: ForkFlowCIText[run.ci], State: run.state,
		Children: len(run.children)}
	for _, c := range run.children {
		if slices.Contains(flowChildDone, c.State) {
			v.Reviewed++
		}
	}
	for _, i := range run.incidents {
		if i.cause == WorkflowCauseOwnerResumed {
			v.Incidents = 0
			continue
		}
		v.Incidents++
	}
	return v
}

func forkFlowOnEngine(f *ForkFlow, run *flowEngineRun) {
	def := forkFlowDef(ForkFlowEngineKey(run.kind, run.ci))
	nodeOf := func(id string) string {
		if n, ok := flowEngineNode[id]; ok {
			return n
		}
		return id
	}
	edgeOf := func(id string) string {
		if e, ok := flowEngineEdge[id]; ok {
			return e
		}
		return id
	}
	start := localTime(f.Start)
	off := func(at time.Time) *int64 {
		if at.IsZero() || start.IsZero() {
			return nil
		}
		return flowPtr(int64(at.Sub(start).Seconds()))
	}
	now := localTime(f.Now)

	// the child reviewers: their sessions, a row each on their lane
	reviewers := map[string]bool{}
	var revAgents []forkFlowAgent
	var revRows []forkFlowRow
	revLive := false
	for _, x := range f.sessions {
		if x.role != WorkflowSessReview {
			continue
		}
		reviewers[x.id] = true
		end, st := x.end, flowStatusEnded
		if x.running {
			end, st, revLive = now, flowStatusRun, true
		}
		var w *int64
		if !x.start.IsZero() && !end.IsZero() && !end.Before(x.start) {
			w = flowPtr(int64(end.Sub(x.start).Seconds()))
		}
		revAgents = append(revAgents, forkFlowAgent{Name: x.id, Status: st, WorkS: w, TaskID: flowPtr(x.task), SessionID: flowPtr(x.id)})
		revRows = append(revRows, forkFlowRow{Name: x.id, TaskID: flowPtr(x.task), Spans: []forkFlowSpan{{StartS: off(x.start), EndS: off(end), Kind: FlowSpanWork}}})
	}

	// hand merge (main HM-65, owner decision F5): the fork's hand-merge step is an amber mark on the merged box; the
	// pr.merged after it draws no judge-to-merged arrow
	for i := range f.Events {
		e := &f.Events[i]
		e.Lane, e.FromNode, e.ToNode = flowMapPtr(e.Lane, nodeOf), flowMapPtr(e.FromNode, nodeOf), flowMapPtr(e.ToNode, nodeOf)
		e.Edge = flowMapPtr(e.Edge, edgeOf)
		if e.Edge == nil {
			e.Dir = nil
		}
		if reviewers[e.sid] {
			e.Lane, e.FromNode = flowPtr(FlowNodeChildReview), flowPtr(FlowNodeChildReview)
		}
	}
	merged := false
	for _, e := range f.Events {
		merged = merged || (e.ToNode != nil && *e.ToNode == FlowNodeMerged)
	}
	merged = merged || run.state == WorkflowRunDone || slices.Contains(flowRunPastTests[1:], run.state)

	// incidents as marks: a child's on the Reviewer (child) lane, the rest on the Engine's
	for _, i := range run.incidents {
		if run.task != "" && run.task != f.task {
			break // the run's incidents go on its story task only, so a goal folds them once
		}
		lane := FlowNodeEngine
		inc := &forkFlowIncident{Kind: i.kind, Cause: i.cause, Summary: i.summary}
		if i.child.Valid && i.child.String != "" {
			lane, inc.Child = FlowNodeChildReview, flowPtr(i.child.String)
		}
		if i.round.Valid {
			inc.Round = flowPtr(int(i.round.Int64))
		}
		sev, ok := flowIncidentSev[i.kind]
		if !ok {
			sev = FlowSevWarn
		}
		key := flowKeyIncident + strconv.Itoa(i.id)
		f.Events = append(f.Events, forkFlowEvent{ID: key, Key: key, Ref: forkFlowRef{Table: flowTableIncidents, RowID: i.id},
			TaskID: strPtr(run.task), GoalID: strPtr(run.goal), TS: off(localTime(i.created)), At: i.created, Lane: flowPtr(lane),
			From: strPtr(or(i.actor, FlowNodeEngine)), FromNode: flowPtr(lane), Kind: FlowKindStatus, Severity: sev,
			Title: clip(fmt.Sprintf("%s %s: %s", i.kind, i.cause, i.summary), flowTitleChars), CostNote: flowPtr(flowCostNote), Incident: inc})
	}
	sort.SliceStable(f.Events, func(a, b int) bool {
		x, y := f.Events[a].TS, f.Events[b].TS
		return x != nil && (y == nil || *x < *y)
	})

	// boxes
	old := map[string]forkFlowNodeOut{}
	for _, n := range f.Nodes {
		if id := nodeOf(n.ID); id != n.ID {
			if _, taken := old[id]; taken && n.ID == FlowNodeHeld {
				continue // Held folds into CI, which keeps its own state
			}
			n.ID = id
		}
		old[n.ID] = n
	}
	handMerged := old[FlowNodeMerged].Note != nil && *old[FlowNodeMerged].Note == flowNoteHandMerge
	kids := make([]string, len(run.children))
	rounds, reviewed := 0, 0
	for i, c := range run.children {
		kids[i], rounds = c.State, rounds+c.Rounds
		if slices.Contains(flowChildDone, c.State) {
			reviewed++
		}
	}
	testsFailed := slices.ContainsFunc(run.incidents, func(i flowIncidentRow) bool { return i.cause == WorkflowCauseLocalTestsFailed })
	prOpened := f.pr != "" || slices.ContainsFunc(f.Events, func(e forkFlowEvent) bool { return e.Edge != nil && *e.Edge == FlowEdgePRGate })
	var nodes []forkFlowNodeOut
	state := map[string]string{}
	for _, d := range def.Nodes {
		n, had := old[d.ID]
		if !had {
			n = forkFlowNodeOut{ID: d.ID, State: FlowStateIdle, CostNote: flowPtr(flowCostNote), Links: []forkFlowLink{}, Agents: []forkFlowAgent{}}
		}
		n.ID, n.Label, n.Planned = d.ID, d.Label, d.Planned
		if d.ID != FlowNodeWait {
			n.Note = strPtr(d.Note)
		}
		live := slices.ContainsFunc(n.Agents, func(a forkFlowAgent) bool { return a.Status == flowStatusRun })
		switch d.ID {
		case FlowNodeEngine:
			n.Note = flowPtr(flowNoteRun + run.state)
			n.State = FlowStateIdle
			switch {
			case slices.Contains(flowRunLive, run.state):
				n.State = FlowStateLive
			case slices.Contains(flowRunFailed, run.state):
				n.State = FlowStateFail
			case run.state == WorkflowRunDone:
				n.State = FlowStateDone
			}
		case FlowNodeBuilder:
			if !live && slices.ContainsFunc(kids, func(k string) bool { return k == WorkflowChildBlocked }) {
				n.State = FlowStateFail
			}
		case FlowNodeChildReview:
			n.Agents, n.Links = revAgents, []forkFlowLink{}
			for _, a := range revAgents {
				n.Links = append(n.Links, forkFlowLink{Label: a.Name, URL: flowSessionLink + url.QueryEscape(a.Name)})
			}
			if len(run.children) > 0 {
				n.Note = flowPtr(fmt.Sprintf("%d of %d reviewed, %d fix round%s", reviewed, len(run.children), rounds, map[bool]string{true: "", false: "s"}[rounds == 1]))
			}
			switch {
			case revLive:
				n.State = FlowStateLive
			case slices.ContainsFunc(kids, func(k string) bool { return slices.Contains(flowChildFixing, k) }):
				n.State = FlowStateFail
			case len(revAgents) > 0:
				n.State = FlowStateDone
			default:
				n.State = FlowStatePending
			}
		case FlowNodePR:
			n.State = map[bool]string{true: FlowStateDone, false: FlowStatePending}[prOpened]
		case FlowNodeTests:
			switch {
			case run.state == WorkflowRunGating:
				n.State = FlowStateLive
			case merged || slices.Contains(flowRunPastTests, run.state):
				n.State = FlowStateDone
			case testsFailed:
				n.State = FlowStateFail
			default:
				n.State = FlowStatePending
			}
		case FlowNodeLand:
			switch {
			case merged:
				n.State = FlowStateDone
			case run.state == WorkflowRunLanding:
				n.State = FlowStateLive
			default:
				n.State = FlowStatePending
			}
		case FlowNodeDone:
			n.State = map[bool]string{true: FlowStateDone, false: FlowStatePending}[run.state == WorkflowRunDone]
		}
		if d.ID == FlowNodeMerged && handMerged {
			n.Note = flowPtr(flowNoteHandMerge)
		}
		if d.Planned {
			n.State, n.Agents, n.Links, n.WorkS = FlowStateIdle, []forkFlowAgent{}, []forkFlowLink{}, nil
		}
		state[d.ID] = n.State
		nodes = append(nodes, n)
	}

	// arrows
	oldE := map[string]forkFlowEdgeOut{}
	for _, e := range f.Edges {
		if id := edgeOf(e.ID); id != "" {
			oldE[id] = e
		}
	}
	var edges []forkFlowEdgeOut
	for _, d := range def.Edges {
		e, had := oldE[d.ID]
		if !had {
			e = forkFlowEdgeOut{Waits: []forkFlowWait{}, Pending: true}
			if to := state[d.To[0]]; to == FlowStateLive || to == FlowStateDone || to == FlowStateFail {
				e.Pending = false
			}
		}
		e.ID, e.From, e.To, e.Label, e.Planned = d.ID, d.From, d.To, d.Label, d.Planned
		e.Counts = forkFlowCounts{}
		for _, ev := range f.Events {
			if ev.Edge != nil && *ev.Edge == d.ID && ev.Dir != nil {
				if *ev.Dir == flowDirBack {
					e.Counts.Back++
				} else {
					e.Counts.Forward++
				}
			}
		}
		if d.Planned {
			e.Pending = true
		}
		edges = append(edges, e)
	}

	// lanes
	oldL := map[string][]forkFlowRow{}
	for _, l := range f.Lanes {
		oldL[nodeOf(l.ID)] = append(oldL[nodeOf(l.ID)], l.Rows...)
	}
	oldL[FlowNodeChildReview] = append(oldL[FlowNodeChildReview], revRows...)
	var lanes []forkFlowLaneOut
	for _, l := range def.Lanes {
		lanes = append(lanes, forkFlowLaneOut{ID: l.ID, Node: l.Node, Label: l.Label, Rows: append([]forkFlowRow{}, oldL[l.ID]...)})
	}

	for i := range f.Findings {
		x := &f.Findings[i]
		if x.Target.Kind == flowTargetEdge {
			x.Target.ID = edgeOf(x.Target.ID)
		} else {
			x.Target.ID = nodeOf(x.Target.ID)
		}
		x.Node = flowMapPtr(x.Node, nodeOf)
	}
	for i := range f.Phases {
		for k := range f.Phases[i].SpanRefs {
			f.Phases[i].SpanRefs[k].Lane = nodeOf(f.Phases[i].SpanRefs[k].Lane)
		}
	}
	f.Nodes, f.Edges, f.Lanes, f.Groups = nodes, edges, lanes, []forkFlowGroupOut{}
	f.Layout = forkFlowGeometry(def)
	f.Workflow = forkFlowWorkflow{Kind: run.kind, Origin: strPtr(run.origin), CI: flowPtr(run.ci), CIText: flowPtr(ForkFlowCIText[run.ci]),
		State: flowPtr(run.state), Story: flowPtr(run.story)}
	f.Children = make([]any, len(run.children))
	for i, c := range run.children {
		f.Children[i] = c
	}
}

func flowMapPtr(p *string, m func(string) string) *string {
	if p == nil {
		return nil
	}
	return strPtr(m(*p))
}
