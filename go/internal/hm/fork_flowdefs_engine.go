package hm

// The story-run engine's diagrams (docs/fork-flow.md "Story-run workflows", HM-145): main's web/flowdefs.py _engine,
// nine definitions (workflow simple, medium, huge times CI mode github, local, none). Steps the engine does not run
// are planned (drawn dashed, no sessions, no times). On the Go runner the github finish is upstream's own after the
// handoff (HM-141): Pull request, Gate, CI, Judge, Merged, Done, instead of main's review gate with reviewer and QA.
// Boxes and arrows shared with the runner diagram keep its ids, so the runner payload's states, counts and events
// carry over (fork_flow_engine.go).

// Box ids of the engine diagrams (main's N); gate, ci, judge, main, done, boss and wait are the runner's.
const (
	FlowNodeEngine      = "engine"
	FlowNodeArchitect   = "architect"
	FlowNodeBuilder     = "builder"
	FlowNodeChildReview = "child_review"
	FlowNodeBranchQA    = "branch_qa"
	FlowNodeMergeQueue  = "merge_queue"
	FlowNodePR          = "pr"
	FlowNodeTests       = "tests"
	FlowNodeLand        = "land"
)

// Arrow ids of the engine diagrams (main's E); the github finish after the gate keeps the runner's ids.
const (
	FlowEdgeBossEngine      = "be"
	FlowEdgeKickoff         = "eb"
	FlowEdgeDesign          = "ea"
	FlowEdgeFrozenDesign    = "ab"
	FlowEdgeInReview        = "br"
	FlowEdgeChanges         = "rb"
	FlowEdgeNonConvergence  = "ra"
	FlowEdgeReviewQA        = "rq"
	FlowEdgeQAQueue         = "qm"
	FlowEdgeQueueFinish     = "mf"
	FlowEdgeAllReviewed     = "rf"
	FlowEdgePRGate          = "pg"
	FlowEdgeTestsLand       = "tl"
	FlowEdgeTestsRed        = "tb"
	FlowEdgeLandDone        = "ld"
	flowEngineKeySep        = "/"
	flowNotePlanned         = "planned, not built"
	flowNoteNoTests         = "no tests"
	flowNotePerChild        = "per child"
	flowNoteWholeBranch     = flowNotePlanned + ": the whole branch"
	flowLabelReviewerChild  = "Reviewer (child)"
	flowLabelAllReviewed    = "all reviewed"
	flowEngineTopRow        = 0
	flowEngineWorkRow       = 1
	flowEngineFirstFinishOf = 1 // the finish goes on along the work row, after its last box
)

// ForkFlowEngineCI lists the CI modes and ForkFlowEngineKinds the workflows the engine draws.
var (
	ForkFlowEngineKinds = []string{WorkflowSimple, WorkflowMedium, WorkflowHuge}
	ForkFlowEngineCI    = []string{WorkflowCIGitHub, WorkflowCILocal, WorkflowCINone}
	// ForkFlowCIText is the header's line for each CI mode.
	ForkFlowCIText = map[string]string{WorkflowCIGitHub: "pull request, gate, CI, judge",
		WorkflowCILocal: "no PR, the project's tests on this machine", WorkflowCINone: "no PR, no tests"}
)

// ForkFlowEngineKey is the registry kind of the diagram of workflow kind finishing in CI mode ci.
func ForkFlowEngineKey(kind, ci string) string { return kind + flowEngineKeySep + ci }

func forkFlowEngineDef(kind, ci string) *ForkFlowDef {
	architect := kind == WorkflowMedium || kind == WorkflowHuge
	huge := kind == WorkflowHuge
	d := &ForkFlowDef{Kind: ForkFlowEngineKey(kind, ci)}
	node := func(id, label string, col, row int, planned bool, note string) {
		d.Nodes = append(d.Nodes, ForkFlowNode{ID: id, Label: label, Col: col, Row: row, Planned: planned, Note: note})
	}
	edge := func(id, from, to, label string, planned bool, route string) {
		d.Edges = append(d.Edges, ForkFlowEdge{ID: id, From: from, To: []string{to}, Label: label, Planned: planned, Route: route})
	}
	lane := func(id, label string) { d.Lanes = append(d.Lanes, ForkFlowLane{ID: id, Node: id, Label: label}) }
	node(FlowNodeBoss, "Boss", 0, flowEngineTopRow, false, "")
	node(FlowNodeEngine, "Engine", 1, flowEngineTopRow, false, "")
	if architect {
		node(FlowNodeArchitect, "Architect", 2, flowEngineTopRow, true, flowNotePlanned)
	}
	node(FlowNodeBuilder, "Builder", 1, flowEngineWorkRow, false, "")
	node(FlowNodeChildReview, "Reviewer", 2, flowEngineWorkRow, false, flowNotePerChild)
	edge(FlowEdgeBossEngine, FlowNodeBoss, FlowNodeEngine, "start", false, FlowRouteH)
	edge(FlowEdgeKickoff, FlowNodeEngine, FlowNodeBuilder, "kickoff", false, FlowRouteV)
	if architect {
		edge(FlowEdgeDesign, FlowNodeEngine, FlowNodeArchitect, "design", true, FlowRouteH)
		edge(FlowEdgeFrozenDesign, FlowNodeArchitect, FlowNodeBuilder, "frozen design", true, FlowRouteGapTop)
	}
	edge(FlowEdgeInReview, FlowNodeBuilder, FlowNodeChildReview, "in review", false, FlowRouteH)
	edge(FlowEdgeChanges, FlowNodeChildReview, FlowNodeBuilder, "changes", false, FlowRouteLoopUnder)
	if huge {
		node(FlowNodeBranchQA, "QA", 3, flowEngineWorkRow, true, flowNoteWholeBranch)
		node(FlowNodeMergeQueue, "Merge queue", 4, flowEngineWorkRow, true, flowNotePlanned)
		edge(FlowEdgeNonConvergence, FlowNodeChildReview, FlowNodeArchitect, "non-convergence", true, FlowRouteV)
		edge(FlowEdgeReviewQA, FlowNodeChildReview, FlowNodeBranchQA, "reviewed", true, FlowRouteH)
		edge(FlowEdgeQAQueue, FlowNodeBranchQA, FlowNodeMergeQueue, "passed", true, FlowRouteH)
	}
	lane(FlowNodeBoss, "Boss")
	lane(FlowNodeEngine, "Engine")
	lane(FlowNodeBuilder, "Builder")
	lane(FlowNodeChildReview, flowLabelReviewerChild)
	c := 0
	for _, n := range d.Nodes {
		if n.Row == flowEngineWorkRow {
			c = max(c, n.Col+flowEngineFirstFinishOf)
		}
	}
	var first string
	switch ci {
	case WorkflowCIGitHub:
		first = FlowNodePR
		node(FlowNodePR, "Pull request", c, flowEngineWorkRow, false, "")
		node(FlowNodeGate, "Gate", c+1, flowEngineWorkRow, false, "checks and review")
		node(FlowNodeCI, "CI", c+2, flowEngineWorkRow, false, "")
		node(FlowNodeJudge, "Judge", c+3, flowEngineWorkRow, false, "")
		node(FlowNodeMerged, "Merged", c+4, flowEngineWorkRow, false, "")
		node(FlowNodeDone, "Done", c+5, flowEngineWorkRow, false, "")
		edge(FlowEdgePRGate, FlowNodePR, FlowNodeGate, "to gate", false, FlowRouteH)
		edge(FlowEdgeBlocked, FlowNodeGate, FlowNodeBuilder, "blocked", false, FlowRouteBackUnder)
		edge(FlowEdgeToCI, FlowNodeGate, FlowNodeCI, "to CI", false, FlowRouteH)
		edge(FlowEdgeRed, FlowNodeCI, FlowNodeBuilder, "red", false, FlowRouteBackUnder)
		edge(FlowEdgeToJudge, FlowNodeCI, FlowNodeJudge, "to judge", false, FlowRouteH)
		edge(FlowEdgeReject, FlowNodeJudge, FlowNodeBuilder, "reject", false, FlowRouteBackUnder)
		edge(FlowEdgeMerge, FlowNodeJudge, FlowNodeMerged, "merge", false, FlowRouteH)
		edge(FlowEdgeClose, FlowNodeMerged, FlowNodeDone, "close", false, FlowRouteH)
		lane(FlowNodeGate, "Gate")
		lane(FlowNodeCI, "CI")
		lane(FlowNodeJudge, "Judge")
	case WorkflowCILocal:
		first = FlowNodeTests
		node(FlowNodeTests, "Local tests", c, flowEngineWorkRow, false, "")
		node(FlowNodeLand, "Land on main", c+1, flowEngineWorkRow, false, "")
		node(FlowNodeDone, "Done", c+2, flowEngineWorkRow, false, "")
		edge(FlowEdgeTestsLand, FlowNodeTests, FlowNodeLand, "pass", false, FlowRouteH)
		edge(FlowEdgeTestsRed, FlowNodeTests, FlowNodeBuilder, "red", false, FlowRouteBackUnder)
		edge(FlowEdgeLandDone, FlowNodeLand, FlowNodeDone, "close", false, FlowRouteH)
	default:
		first = FlowNodeLand
		node(FlowNodeLand, "Land on main", c, flowEngineWorkRow, false, flowNoteNoTests)
		node(FlowNodeDone, "Done", c+1, flowEngineWorkRow, false, "")
		edge(FlowEdgeLandDone, FlowNodeLand, FlowNodeDone, "close", false, FlowRouteH)
	}
	route := FlowRouteH
	if huge { // the real arrow skips the planned QA and merge queue, under them
		route = FlowRouteSkipUnder
	}
	edge(FlowEdgeAllReviewed, FlowNodeChildReview, first, flowLabelAllReviewed, false, route)
	if huge {
		edge(FlowEdgeQueueFinish, FlowNodeMergeQueue, first, "merge", true, FlowRouteH)
	}
	wait := 0 // right after the last box of the top row
	for _, n := range d.Nodes {
		if n.Row == flowEngineTopRow {
			wait = max(wait, n.Col+1)
		}
	}
	node(FlowNodeWait, "Waiting", wait, flowEngineTopRow, false, "")
	lane(FlowNodeWait, "Waiting")
	return d
}

func init() {
	for _, k := range ForkFlowEngineKinds {
		for _, c := range ForkFlowEngineCI {
			ForkRegisterFlowDef(forkFlowEngineDef(k, c))
		}
	}
}
