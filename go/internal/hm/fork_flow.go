package hm

import (
	"factory/go/internal/kit/spend"
	"html"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The flow payload of one task (docs/fork-flow.md "The payload", HM-116): the JSON of the flow app's types.ts, built
// from upstream's trace of the task (buildTrace through traceV1 and its redaction) and its stage machine
// (stageAfter, stageSpans). Waits, totals, findings and phases (wave 2) and tokens and cost (wave 3) are present with
// zero values. Route: GET /api/fork/v1/flow/task?k={machine}/{task}.

const (
	ForkFlowTaskPath  = "/api/fork/v1/flow/task"
	forkFlowKeyQuery  = "k"
	ForkFlowScopeTask = "task"

	FlowStateDone    = "done"
	FlowStateLive    = "live"
	FlowStateFail    = "fail"
	FlowStateIdle    = "idle"
	FlowStatePending = "pending"

	FlowSevOK   = "ok"
	FlowSevWarn = "warn"
	FlowSevBad  = "bad"

	FlowSpanWork = "work"
	FlowSpanWait = "wait"
	FlowSpanFail = "fail"

	FlowKindMsg     = "msg"
	FlowKindStatus  = "status"
	FlowKindVerdict = "verdict"

	flowTableEvents    = "events"
	flowKeyEvent       = "E"
	flowDirForward     = 1
	flowDirBack        = -1
	flowTitleChars     = 140
	flowCostNote       = "token usage not loaded"
	flowFromRunner     = "runner"
	flowRoleTask       = "task"
	flowRoleJudge      = "judge"
	flowRoleReview     = "review"
	flowWaitRow        = "no session running"
	flowCIRow          = "CI"
	flowWaitCI         = "PR checks"
	flowWaitHeld       = "held for the owner"
	flowWaitUnknown    = "no session running"
	flowWaitQueue      = "session not started"
	flowLinkPR         = "PR"
	flowSessionLink    = "/session?s="
	flowStatusRun      = "running"
	flowStatusEnded    = "ended"
	flowErrBadKey      = "a task key is machine/task"
	flowErrNoTask      = "no task "
	flowErrForeign     = "a task of another factory: its prompts and records are on that machine"
	flowVerdictMerge   = "MERGE"
	flowStatusDoneTask = "done"
	flowOutcomeFail    = "FAIL"
)

// Stages of upstream's stage machine (stageAfter).
const (
	flowStBuild = "build"
	flowStGate  = "gate"
	flowStCI    = "ci"
	flowStJudge = "judge"
	flowStMerge = "merge"
	flowStHeld  = "held"
)

// Upstream event kinds the diagram reads.
const (
	flowEvDispatched = "task.dispatched"
	flowEvStarted    = "session.started"
	flowEvEnded      = "session.ended"
	flowEvPrompt     = "prompt.sent"
	flowEvBlocked    = "gate.blocked"
	flowEvPassed     = "gate.passed"
	flowEvReview     = "review.findings"
	flowEvRed        = "ci.red"
	flowEvVerdict    = "judge.verdict"
	flowEvHeld       = "run.held"
	flowEvMerged     = "pr.merged"
	flowEvApproved   = "run.approved"
	flowEvFailed     = "task.failed"
	flowEvCancelled  = "task.cancelled"
)

type forkFlowTokens struct {
	Input      int64 `json:"input"`
	Output     int64 `json:"output"`
	CacheRead  int64 `json:"cache_read"`
	CacheWrite int64 `json:"cache_write"`
}

type forkFlowTotals struct {
	AgentS           *int64          `json:"agent_s"`
	Tokens           *forkFlowTokens `json:"tokens"`
	Cost             *float64        `json:"cost"`
	CostAsOf         *string         `json:"cost_as_of"`
	CostNote         *string         `json:"cost_note"`
	UnattributedCost *float64        `json:"unattributed_cost"`
	OverheadCost     *float64        `json:"overhead_cost"`
	Rejections       int             `json:"rejections"`
	Messages         int             `json:"messages"`
}

type forkFlowAgent struct {
	Name           string   `json:"name"`
	Status         string   `json:"status"`
	WorkS          *int64   `json:"work_s"`
	Cost           *float64 `json:"cost"`
	TaskID         *string  `json:"task_id"`
	SessionID      *string  `json:"session_id"`
	AfterLastEvent any      `json:"after_last_event"`
}

type forkFlowLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type forkFlowNodeOut struct {
	ID       string          `json:"id"`
	Label    string          `json:"label"`
	State    string          `json:"state"`
	WorkS    *int64          `json:"work_s"`
	Tokens   *forkFlowTokens `json:"tokens"`
	Cost     *float64        `json:"cost"`
	CostNote *string         `json:"cost_note"`
	CurrentS *int64          `json:"current_s"`
	Note     *string         `json:"note"`
	Links    []forkFlowLink  `json:"links"`
	Agents   []forkFlowAgent `json:"agents"`
	Planned  bool            `json:"planned"`
}

type forkFlowWait struct {
	TaskID string  `json:"task_id"`
	WaitS  *int64  `json:"wait_s"`
	StartS *int64  `json:"start_s"`
	EndS   *int64  `json:"end_s"`
	Open   bool    `json:"open"`
	Note   *string `json:"note"`
}

type forkFlowCounts struct {
	Forward int `json:"forward"`
	Back    int `json:"back"`
}

type forkFlowEdgeOut struct {
	ID       string         `json:"id"`
	From     string         `json:"from"`
	To       []string       `json:"to"`
	Label    string         `json:"label"`
	WaitS    *int64         `json:"wait_s"`
	Severity string         `json:"severity"`
	Pending  bool           `json:"pending"`
	Counts   forkFlowCounts `json:"counts"`
	Waits    []forkFlowWait `json:"waits"`
	Planned  bool           `json:"planned"`
}

type forkFlowSpan struct {
	StartS *int64         `json:"start_s"`
	EndS   *int64         `json:"end_s"`
	Kind   string         `json:"kind"`
	Note   *string        `json:"note"`
	Links  []forkFlowLink `json:"links,omitempty"` // HM-20: the Waiting lane's PR links (fork_flow_waits.go)
}

type forkFlowRow struct {
	Name   string         `json:"name"`
	TaskID *string        `json:"task_id"`
	Spans  []forkFlowSpan `json:"spans"`
}

type forkFlowLaneOut struct {
	ID    string        `json:"id"`
	Node  string        `json:"node"`
	Label string        `json:"label"`
	Rows  []forkFlowRow `json:"rows"`
}

type forkFlowRef struct {
	Table string `json:"table"`
	RowID int    `json:"rowid"`
}

type forkFlowEvent struct {
	ID            string             `json:"id"`
	Key           string             `json:"key"`
	Ref           forkFlowRef        `json:"ref"`
	TaskID        *string            `json:"task_id"`
	GoalID        *string            `json:"goal_id"`
	TS            *int64             `json:"t_s"`
	At            string             `json:"ts"`
	Lane          *string            `json:"lane"`
	Row           *string            `json:"row"`
	Edge          *string            `json:"edge"`
	Dir           *int               `json:"dir"`
	From          *string            `json:"from"`
	To            *string            `json:"to"`
	FromNode      *string            `json:"from_node"`
	ToNode        *string            `json:"to_node"`
	Kind          string             `json:"kind"`
	Severity      string             `json:"severity"`
	Title         string             `json:"title"`
	IsInstruction bool               `json:"is_instruction"`
	BodyHTML      *string            `json:"body_html"`
	Tokens        *forkFlowTokens    `json:"tokens"`
	Cost          *float64           `json:"cost"`
	CostNote      *string            `json:"cost_note"`
	CostExact     bool               `json:"cost_exact"`
	Rejection     *forkFlowRejection `json:"rejection"`          // HM-21: why a rejecting step rejected (fork_flow_reject.go)
	Detail        *forkFlowDetail    `json:"detail"`             // HM-29: the facts of any other verdict, warning or failure step
	Incident      *forkFlowIncident  `json:"incident,omitempty"` // HM-145: an engine incident (fork_flow_engine.go)

	sid string // the session that made the step; "" for the runner's own steps
}

type forkFlowGroupOut struct {
	ID    string   `json:"id"`
	Label string   `json:"label"`
	Nodes []string `json:"nodes"`
}

type forkFlowWorkflow struct {
	Kind   string  `json:"kind"`
	Origin *string `json:"origin"`
	CI     *string `json:"ci"`
	CIText *string `json:"ci_text"`
	State  *string `json:"state"`
	Story  *string `json:"story"`
	Note   *string `json:"note"`
	TsrURL string  `json:"tsr_web_url,omitempty"` // HM-146: Taskosaur's web address for the children's chips
}

// ForkFlow is the flow payload (types.ts FlowData).
type ForkFlow struct {
	Scope    string             `json:"scope"`
	ID       string             `json:"id"`
	GoalID   *string            `json:"goal_id"`
	Title    string             `json:"title"`
	Status   string             `json:"status"`
	Start    string             `json:"start"`
	Now      string             `json:"now"`
	ElapsedS *int64             `json:"elapsed_s"`
	ShowText bool               `json:"show_text"`
	Totals   forkFlowTotals     `json:"totals"`
	Nodes    []forkFlowNodeOut  `json:"nodes"`
	Groups   []forkFlowGroupOut `json:"groups"`
	Edges    []forkFlowEdgeOut  `json:"edges"`
	Lanes    []forkFlowLaneOut  `json:"lanes"`
	Events   []forkFlowEvent    `json:"events"`
	Findings []forkFlowFinding  `json:"findings"`
	Phases   []forkFlowPhase    `json:"phases"`
	Workflow forkFlowWorkflow   `json:"workflow"`
	Children []any              `json:"children"`
	Layout   *ForkFlowLayout    `json:"layout"`

	sessions []flowSession // the goal scope folds the tasks' sessions into one Waiting box
	terminal bool
	stage    string
	task, pr string
	coding   []int64 // when each attempt began: the task session's start, then each step sent back to it
}

func flowPtr[T any](v T) *T { return &v }

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

var flowSevRank = map[string]int{FlowSevOK: 0, FlowSevWarn: 1, FlowSevBad: 2}

// forkFlowAPI answers ForkFlowTaskPath (true: the request was this route).
func (s *obsServer) forkFlowAPI(w http.ResponseWriter, req *http.Request) bool {
	if req.URL.Path != ForkFlowTaskPath && req.URL.Path != ForkFlowGoalPath {
		return false
	}
	if req.Method != http.MethodGet && req.Method != http.MethodHead {
		forkJSON(w, req, http.StatusMethodNotAllowed, map[string]string{forkErrorKey: req.Method})
		return true
	}
	if req.URL.Path == ForkFlowGoalPath {
		goal := req.URL.Query().Get(forkFlowGoalQuery)
		if goal == "" {
			forkJSON(w, req, http.StatusBadRequest, map[string]string{forkErrorKey: flowErrBadGoal})
			return true
		}
		f, code, msg := s.ForkFlowGoal(goal, s.now())
		if f == nil {
			forkJSON(w, req, code, map[string]string{forkErrorKey: msg})
			return true
		}
		forkJSON(w, req, http.StatusOK, f)
		return true
	}
	key := req.URL.Query().Get(forkFlowKeyQuery)
	if m, t, ok := strings.Cut(key, "/"); !ok || m == "" || t == "" || strings.Contains(t, "/") {
		forkJSON(w, req, http.StatusBadRequest, map[string]string{forkErrorKey: flowErrBadKey})
		return true
	}
	f, code, msg := s.ForkFlowTask(key, s.now())
	if f == nil {
		forkJSON(w, req, code, map[string]string{forkErrorKey: msg})
		return true
	}
	forkJSON(w, req, http.StatusOK, f)
	return true
}

// ForkFlowTask is the flow of task key; nil with the HTTP code and a reason when there is none to show.
func (s *obsServer) ForkFlowTask(key string, now time.Time) (*ForkFlow, int, string) {
	o, _, err := s.load(ObsFilter{})
	if err != nil {
		return nil, http.StatusInternalServerError, err.Error()
	}
	t := o.Tasks[key]
	if t == nil {
		return nil, http.StatusNotFound, flowErrNoTask + key
	}
	if t.Origin != s.r.Machine() {
		return nil, http.StatusNotFound, flowErrForeign
	}
	rd := s.redactor()
	tr := rd.trace(s.traceV1(o, t))
	status := t.Row.Outcome
	if x, err := s.r.Store.Task(t.Task); err == nil && x != nil {
		status = x.Status
	}
	f := forkFlowBuild(o, t, tr, status, s.forkFlowShowText(rd), now)
	reqs, bad := spend.DefaultRequests.SessionRequests(s.r.forkFlowTranscripts(), forkFlowSessionIDs(f))
	forkFlowCost(f, reqs, bad)
	s.forkFlowEngine(f, t.Goal, t.Task) // HM-145: an engine run's diagram
	return f, http.StatusOK, ""
}

// flowSession is one session of the task, from obs.
type flowSession struct {
	id, role, task string
	start, end     time.Time
	running        bool
}

// forkFlowBuild folds the task's trace into the payload.
// forkFlowShowText says whether prompt texts may leave the server: redaction must allow it and the console must listen
// on loopback only (main's show_text_allowed, HM-119 Q-J1). wide is set for every bind that CheckLoopback refuses,
// an address it cannot read included, so an unknown bind hides the texts.
func (s *obsServer) forkFlowShowText(rd *redactor) bool {
	return rd.mode != redactWithheld && !s.wide
}

func forkFlowBuild(o *Obs, t *ObsTask, tr *TraceV1, status string, showText bool, now time.Time) *ForkFlow {
	def := forkFlowDef(ForkFlowKindRunner)
	start := localTime(t.Start)
	if start.IsZero() && len(tr.Steps) > 0 {
		start = localTime(tr.Steps[0].TS)
	}
	off := func(at time.Time) *int64 {
		if at.IsZero() || start.IsZero() {
			return nil
		}
		return flowPtr(int64(at.Sub(start).Seconds()))
	}
	ts := make([]time.Time, len(tr.Steps))
	for i, st := range tr.Steps {
		ts[i] = localTime(st.TS)
	}
	back := func(st TraceStep) bool { return st.Kind == flowEvBlocked || st.Kind == flowEvRed || judgeRejected(st) }
	walk := stageSpans(tr.Steps, ts, "", now, back)
	terminal := len(tr.Steps) > 0 && walk.Stage == ""

	// sessions of the task, by role: the task's own (Session), the judge's, a review's (Gate)
	var sessions []flowSession
	for _, id := range t.Sessions {
		x := o.Sessions[id]
		if x == nil {
			continue
		}
		fs := flowSession{id: id, role: x.Role, task: t.Task, end: localTime(x.End)}
		for _, e := range x.Events { // obs keeps End only for a line with usage; any session.ended line ends it
			switch e.Event {
			case flowEvEnded:
				fs.end = localTime(e.TS)
			case flowEvStarted: // obs takes a session's first line as its start; without session.started it is unknown
				fs.start = localTime(e.TS)
			}
		}
		fs.running = fs.end.IsZero() && !terminal
		sessions = append(sessions, fs)
	}
	nodeOfRole := func(role string) string {
		switch role {
		case flowRoleJudge:
			return FlowNodeJudge
		case flowRoleReview:
			return FlowNodeGate
		case flowRoleTask, "":
			return FlowNodeSession
		}
		return "" // a role the diagram has no box for: its cost is unattributed
	}
	work := func(x flowSession) *int64 {
		end := x.end
		if x.running {
			end = now
		}
		if x.start.IsZero() || end.IsZero() || end.Before(x.start) {
			return nil
		}
		return flowPtr(int64(end.Sub(x.start).Seconds()))
	}

	// lanes: the session's work spans and the CI and held stretches come from the stage walk; judges and reviews
	// from their sessions; the Waiting lane from the gaps in which no session ran
	rows := map[string][]forkFlowRow{}
	sessionRow := t.Task
	for _, x := range sessions {
		if nodeOfRole(x.role) == FlowNodeSession {
			sessionRow = x.id
			break
		}
	}
	var buildSpans, ciSpans []forkFlowSpan
	for i, sp := range walk.Spans {
		kind := FlowSpanWork
		if i+1 < len(walk.Spans) && back(tr.Steps[walk.Spans[i+1].step]) {
			kind = FlowSpanFail
		}
		span := forkFlowSpan{StartS: off(sp.start), EndS: off(sp.end), Kind: kind}
		switch sp.stage {
		case flowStBuild, flowStGate:
			buildSpans = append(buildSpans, span)
		case flowStCI:
			span.Kind = map[bool]string{true: FlowSpanFail, false: FlowSpanWait}[kind == FlowSpanFail]
			ciSpans = append(ciSpans, span)
		case flowStHeld:
			span.Kind, span.Note = FlowSpanFail, flowPtr(flowWaitHeld)
			ciSpans = append(ciSpans, span)
		}
	}
	if len(buildSpans) > 0 {
		rows[FlowNodeSession] = append(rows[FlowNodeSession], forkFlowRow{Name: sessionRow, TaskID: flowPtr(t.Task), Spans: buildSpans})
	}
	if len(ciSpans) > 0 {
		rows[FlowNodeCI] = append(rows[FlowNodeCI], forkFlowRow{Name: flowCIRow, TaskID: flowPtr(t.Task), Spans: ciSpans})
	}
	for _, x := range sessions {
		if n := nodeOfRole(x.role); n != FlowNodeSession && n != "" {
			end := x.end
			if x.running {
				end = now
			}
			rows[n] = append(rows[n], forkFlowRow{Name: x.id, TaskID: flowPtr(t.Task),
				Spans: []forkFlowSpan{{StartS: off(x.start), EndS: off(end), Kind: FlowSpanWork}}})
		}
	}
	anyRunning := false
	for _, x := range sessions {
		anyRunning = anyRunning || x.running
	}
	waitTotal, waitNow, gaps := forkFlowGaps(sessions, terminal, now)
	if len(gaps) > 0 {
		var spans []forkFlowSpan
		for _, g := range gaps {
			spans = append(spans, forkFlowSpan{StartS: off(g[0]), EndS: off(g[1]), Kind: FlowSpanWait})
		}
		rows[FlowNodeWait] = []forkFlowRow{{Name: flowWaitRow, Spans: spans}}
	}
	rowNames := map[string]bool{}
	for _, rs := range rows {
		for _, r := range rs {
			rowNames[r.Name] = true
		}
	}

	// events: one per step of the trace
	var events []forkFlowEvent
	merged, judged, passed, held, verdictMerge, lastReject := false, false, false, false, false, false
	handMerged := false // HM-145 (main HM-65): the fork's hand-merge step; the pr.merged after it is no judge merge
	for i, st := range tr.Steps {
		sid := ""
		if v, ok := strings.CutPrefix(st.Links.Session, flowSessionLink); ok {
			sid, _ = url.QueryUnescape(v)
		}
		e := forkFlowEvent{sid: sid, ID: flowKeyEvent + strconv.Itoa(i+1), Key: flowKeyEvent + strconv.Itoa(i+1), Ref: forkFlowRef{Table: flowTableEvents, RowID: i + 1},
			TaskID: flowPtr(t.Task), GoalID: strPtr(t.Goal), TS: off(ts[i]), At: st.TS, Kind: FlowKindStatus, Severity: FlowSevOK,
			Title: clip(st.Summary, flowTitleChars), CostNote: flowPtr(flowCostNote)}
		from, fn, tn, edge, dir := or(st.Role, flowFromRunner), nodeOfRole(st.Role), "", "", 0
		switch {
		case st.Kind == flowEvDispatched:
			from, fn, tn, edge, dir = flowFromRunner, FlowNodePlanner, FlowNodeSession, FlowEdgeDispatch, flowDirForward
		case st.Kind == flowEvPrompt:
			from, fn, tn = flowFromRunner, FlowNodePlanner, nodeOfRole(st.Role)
			edge, dir = forkFlowEdgeOf(def, fn, tn) // HM-119: main's edge_of, so the arrow opens the instruction
			e.Kind, e.IsInstruction = FlowKindMsg, true
			e.To = flowPtr(or(st.Role, flowRoleTask))
			if p := tr.Prompts[i]; showText && p != nil && p.Text != "" {
				e.BodyHTML = flowPtr("<pre>" + html.EscapeString(p.Text) + "</pre>")
			}
		case st.Kind == flowEvStarted && st.Role == flowRoleJudge:
			fn, tn, edge, dir = FlowNodeCI, FlowNodeJudge, FlowEdgeToJudge, flowDirForward
			judged = true
		case st.Kind == flowEvBlocked:
			fn, tn, edge, dir, e.Severity, e.Kind = FlowNodeGate, FlowNodeSession, FlowEdgeBlocked, flowDirBack, FlowSevBad, FlowKindVerdict
		case st.Kind == flowEvPassed:
			fn, tn, edge, dir, e.Kind = FlowNodeGate, FlowNodeCI, FlowEdgeToCI, flowDirForward, FlowKindVerdict
			passed = true
		case st.Kind == flowEvReview:
			fn = FlowNodeGate
		case st.Kind == flowEvRed:
			fn, tn, edge, dir, e.Severity = FlowNodeCI, FlowNodeSession, FlowEdgeRed, flowDirBack, FlowSevBad
		case judgeRejected(st):
			fn, tn, edge, dir, e.Severity, e.Kind = FlowNodeJudge, FlowNodeSession, FlowEdgeReject, flowDirBack, FlowSevBad, FlowKindVerdict
			judged, lastReject = true, true
		case st.Kind == flowEvVerdict:
			fn, e.Kind = FlowNodeJudge, FlowKindVerdict
			judged, verdictMerge, lastReject = true, strings.Contains(strings.ToUpper(st.Summary), flowVerdictMerge), false
		case st.Kind == flowEvHeld:
			fn, tn, edge, dir, e.Severity = FlowNodeCI, FlowNodeHeld, FlowEdgeHold, flowDirForward, FlowSevWarn
			held = true
		case st.Kind == forkHandMergeEvent:
			fn, e.Severity, e.Title = FlowNodeMerged, FlowSevWarn, clip(flowTitleHandMerge+": "+st.Summary, flowTitleChars)
			handMerged = true
		case st.Kind == flowEvMerged && handMerged:
			fn = FlowNodeMerged
			merged = true
		case st.Kind == flowEvMerged:
			fn, tn, edge, dir = FlowNodeJudge, FlowNodeMerged, FlowEdgeMerge, flowDirForward
			merged = true
		case st.Kind == flowEvFailed || st.Kind == flowEvCancelled:
			e.Severity = FlowSevBad
		}
		lane := forkFlowLaneOf(def, fn)
		e.From, e.FromNode, e.Lane = flowPtr(from), strPtr(fn), strPtr(lane)
		if e.To == nil && tn != "" {
			e.To = flowPtr(tn)
		}
		e.ToNode, e.Edge = strPtr(tn), strPtr(edge)
		if dir != 0 {
			e.Dir = flowPtr(dir)
		}
		if sid != "" && rowNames[sid] {
			e.Row = flowPtr(sid)
		} else if lane == FlowNodeSession && rowNames[sessionRow] {
			e.Row = flowPtr(sessionRow)
		}
		events = append(events, e)
	}
	forkFlowRejections(events, tr.Steps, t.Task, tr.Title, tr.PR)
	done := merged && (terminal || status == flowStatusDoneTask)
	waits := forkFlowWaits(t.Task, tr.Steps, ts, sessions, off, terminal, now)

	rejections, messages := 0, 0
	var coding []int64
	for _, x := range sessions {
		if x.role == flowRoleTask && !x.start.IsZero() {
			coding = append(coding, *off(x.start))
		}
	}
	for i, st := range tr.Steps {
		if back(st) && off(ts[i]) != nil {
			coding = append(coding, *off(ts[i]))
		}
		switch {
		case st.Kind == flowEvBlocked || judgeRejected(st):
			rejections++
		case st.Kind == flowEvPrompt:
			messages++
		}
	}

	// edges
	var edges []forkFlowEdgeOut
	for _, d := range def.Edges {
		out := forkFlowEdgeOut{ID: d.ID, From: d.From, To: d.To, Label: d.Label, Planned: d.Planned,
			Waits: append([]forkFlowWait{}, waits[d.ID]...)}
		out.WaitS, out.Severity = forkFlowWaitMax(out.Waits)
		for _, e := range events {
			if e.Edge == nil || *e.Edge != d.ID {
				continue
			}
			if *e.Dir == flowDirBack {
				out.Counts.Back++
			} else {
				out.Counts.Forward++
			}
			if e.Kind != FlowKindStatus || e.Severity != FlowSevOK {
				if flowSevRank[e.Severity] > flowSevRank[out.Severity] {
					out.Severity = e.Severity
				}
			}
		}
		switch d.ID {
		case FlowEdgeToJudge:
			out.Pending = !judged
		case FlowEdgeMerge:
			out.Pending = !merged
		case FlowEdgeClose:
			out.Pending = !done
		}
		out.Pending = out.Pending || forkFlowWaitOpen(out.Waits)
		edges = append(edges, out)
	}

	// boxes
	var nodes []forkFlowNodeOut
	var agentS int64
	agentKnown := false
	for _, d := range def.Nodes {
		n := forkFlowNodeOut{ID: d.ID, Label: d.Label, State: FlowStateIdle, CostNote: flowPtr(flowCostNote), Note: strPtr(d.Note),
			Links: []forkFlowLink{}, Agents: []forkFlowAgent{}, Planned: d.Planned}
		live, sum, all := false, int64(0), true
		for _, x := range sessions {
			if nodeOfRole(x.role) != d.ID {
				continue
			}
			w := work(x)
			st := flowStatusEnded
			if x.running {
				st, live = flowStatusRun, true
			}
			n.Agents = append(n.Agents, forkFlowAgent{Name: x.id, Status: st, WorkS: w, TaskID: flowPtr(t.Task), SessionID: flowPtr(x.id)})
			n.Links = append(n.Links, forkFlowLink{Label: x.id, URL: flowSessionLink + url.QueryEscape(x.id)})
			if w == nil {
				all = false
			} else {
				sum += *w
				agentS, agentKnown = agentS+*w, true
			}
		}
		if len(n.Agents) > 0 && all {
			n.WorkS = flowPtr(sum)
		}
		n.State = forkFlowState(d.ID, flowStateIn{live: live, mine: len(n.Agents) > 0, stage: walk.Stage, terminal: terminal,
			dispatched: len(tr.Steps) > 0, passed: passed, judged: judged, verdictMerge: verdictMerge, lastReject: lastReject,
			held: held, merged: merged, done: done, failed: strings.HasPrefix(t.Row.Outcome, flowOutcomeFail), waiting: !terminal && len(sessions) > 0 && !anyRunning,
			lastRed: len(tr.Steps) > 0 && tr.Steps[len(tr.Steps)-1].Kind == flowEvRed, lastBlocked: walk.Stage == flowStGate})
		switch d.ID {
		case FlowNodeWait:
			n.WorkS = waitTotal
			if !terminal && !anyRunning {
				n.CurrentS = waitNow
				note := flowWaitUnknown
				switch {
				case walk.Stage == flowStCI || walk.Stage == flowStMerge:
					note = flowWaitCI
				case walk.Stage == flowStHeld:
					note = flowWaitHeld
				case forkFlowWaitOpen(waits[FlowEdgeDispatch]):
					note = flowWaitQueue
				}
				n.Note = flowPtr(note)
				if pr := httpsURL(t.PR); pr != "" && (walk.Stage == flowStCI || walk.Stage == flowStMerge) {
					n.Links = append(n.Links, forkFlowLink{Label: flowLinkPR + " " + t.Task, URL: pr})
				}
			}
		case FlowNodeMerged:
			if handMerged {
				n.Note = flowPtr(flowNoteHandMerge)
			}
			if pr := httpsURL(t.PR); pr != "" {
				n.Links = append(n.Links, forkFlowLink{Label: flowLinkPR, URL: pr})
			}
		}
		nodes = append(nodes, n)
	}

	var lanes []forkFlowLaneOut
	for _, l := range def.Lanes {
		lanes = append(lanes, forkFlowLaneOut{ID: l.ID, Node: l.Node, Label: l.Label, Rows: append([]forkFlowRow{}, rows[l.ID]...)})
	}
	groups := []forkFlowGroupOut{}
	for _, g := range def.Groups {
		groups = append(groups, forkFlowGroupOut{ID: g.ID, Label: g.Label, Nodes: g.Nodes})
	}
	end := now
	if terminal && len(ts) > 0 {
		end = ts[len(ts)-1]
	}
	f := &ForkFlow{Scope: ForkFlowScopeTask, ID: t.Key, GoalID: strPtr(t.Goal), Title: tr.Title, Status: status,
		Start: t.Start, Now: now.Format(time.RFC3339), ShowText: showText, Nodes: nodes, Groups: groups, Edges: edges,
		Lanes: lanes, Events: append([]forkFlowEvent{}, events...), Children: []any{},
		Totals:   forkFlowTotals{CostNote: flowPtr(flowCostNote), Rejections: rejections, Messages: messages},
		Workflow: forkFlowWorkflow{Kind: ForkFlowKindRunner, State: strPtr(walk.Stage)},
		Layout:   forkFlowGeometry(def), sessions: sessions, terminal: terminal, stage: walk.Stage, task: t.Task, pr: t.PR, coding: coding}
	if agentKnown {
		f.Totals.AgentS = flowPtr(agentS)
	}
	if !start.IsZero() && !end.Before(start) {
		f.ElapsedS = flowPtr(int64(end.Sub(start).Seconds()))
	}
	forkFlowWaitReasons(f, map[string]string{t.Task: t.PR})
	f.Findings, f.Phases = forkFlowFindings(f), forkFlowTaskPhases(f)
	return f
}

// forkFlowLaneOf is the lane of box n: its own, or the CI lane for Held and the session's for the rest.
// forkFlowEdgeOf is the arrow between two boxes and its direction (main's flow.py edge_of): forward from its From to
// one of its To, back the other way; "" and 0 when the diagram has none (a judge's prompt: no planner-judge arrow).
func forkFlowEdgeOf(d *ForkFlowDef, from, to string) (string, int) {
	for _, e := range d.Edges {
		switch {
		case e.From == from && slices.Contains(e.To, to):
			return e.ID, flowDirForward
		case e.From == to && slices.Contains(e.To, from):
			return e.ID, flowDirBack
		}
	}
	return "", 0
}

func forkFlowLaneOf(d *ForkFlowDef, n string) string {
	for _, l := range d.Lanes {
		if l.Node == n {
			return l.ID
		}
	}
	if n == FlowNodeHeld {
		return FlowNodeCI
	}
	if n == "" {
		return ""
	}
	return FlowNodeSession
}

type flowStateIn struct {
	live, mine, terminal, dispatched, passed, judged, verdictMerge, lastReject bool
	held, merged, done, failed, waiting, lastRed, lastBlocked                  bool
	stage                                                                      string
}

// forkFlowState is a box's state in main's words: done, live, fail, idle, pending.
func forkFlowState(id string, x flowStateIn) string {
	switch id {
	case FlowNodeBoss:
		return FlowStateIdle
	case FlowNodePlanner:
		return map[bool]string{true: FlowStateDone, false: FlowStatePending}[x.dispatched]
	case FlowNodeSession:
		switch {
		case x.live:
			return FlowStateLive
		case x.failed:
			return FlowStateFail
		case x.mine:
			return FlowStateDone
		}
		return FlowStatePending
	case FlowNodeGate:
		switch {
		case x.lastBlocked && !x.terminal:
			return FlowStateFail
		case x.passed:
			return FlowStateDone
		}
		return FlowStateIdle
	case FlowNodeCI:
		switch {
		case x.stage == flowStCI && x.lastRed:
			return FlowStateFail
		case x.judged || x.merged:
			return FlowStateDone
		}
		return FlowStateIdle
	case FlowNodeJudge:
		switch {
		case x.live:
			return FlowStateLive
		case x.lastReject && !x.merged:
			return FlowStateFail
		case x.verdictMerge || x.merged:
			return FlowStateDone
		case !x.judged:
			return FlowStatePending
		}
		return FlowStateIdle
	case FlowNodeMerged:
		return map[bool]string{true: FlowStateDone, false: FlowStatePending}[x.merged]
	case FlowNodeDone:
		return map[bool]string{true: FlowStateDone, false: FlowStatePending}[x.done]
	case FlowNodeHeld:
		switch {
		case x.stage == flowStHeld:
			return FlowStateFail // held for the owner: shown as needing attention, not as a running box
		case x.held:
			return FlowStateDone
		}
		return FlowStateIdle
	case FlowNodeWait:
		return map[bool]string{true: FlowStateLive, false: FlowStateIdle}[x.waiting]
	}
	return FlowStateIdle
}

// forkFlowGaps are the stretches from the first session's start in which no session of the task ran (main's Waiting
// box): their total, the wait going on now, and each gap.
func forkFlowGaps(sessions []flowSession, terminal bool, now time.Time) (*int64, *int64, [][2]time.Time) {
	type run struct{ s, e time.Time }
	var runs []run
	for _, x := range sessions {
		if x.start.IsZero() {
			continue
		}
		e := x.end
		if x.running {
			e = now
		}
		if e.IsZero() || e.Before(x.start) {
			e = x.start
		}
		runs = append(runs, run{x.start, e})
	}
	if len(runs) == 0 {
		return nil, nil, nil
	}
	for i := 1; i < len(runs); i++ { // insertion sort: a task has a few sessions
		for j := i; j > 0 && runs[j].s.Before(runs[j-1].s); j-- {
			runs[j], runs[j-1] = runs[j-1], runs[j]
		}
	}
	horizon := now
	if terminal {
		horizon = runs[0].e
		for _, r := range runs {
			if r.e.After(horizon) {
				horizon = r.e
			}
		}
	}
	var gaps [][2]time.Time
	cur := runs[0]
	for _, r := range runs[1:] {
		if r.s.After(cur.e) {
			gaps = append(gaps, [2]time.Time{cur.e, r.s})
			cur = r
		} else if r.e.After(cur.e) {
			cur.e = r.e
		}
	}
	var current *int64
	if horizon.After(cur.e) {
		gaps = append(gaps, [2]time.Time{cur.e, horizon})
		current = flowPtr(int64(horizon.Sub(cur.e).Seconds()))
	}
	var total int64
	for _, g := range gaps {
		total += int64(g[1].Sub(g[0]).Seconds())
	}
	return &total, current, gaps
}
