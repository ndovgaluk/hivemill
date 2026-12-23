package hm

import (
	"strings"
	"sync"
)

// The flow diagram's definitions (docs/fork-flow.md "Workflow types", HM-116): one per workflow type, the structure of
// main's web/flowdefs.py Def. The Go runner's own workflow is `runner`; area I adds the engine types through
// ForkRegisterFlowDef. Every layout is computed here (forkFlowGeometry, a port of geometry()) and sent as `layout`.

// ForkFlowKindRunner is the Go runner's own workflow.
const ForkFlowKindRunner = "runner"

// Box ids of the runner diagram. boss, judge, main, done and wait keep the ids of main's diagrams.
const (
	FlowNodeBoss    = "boss"
	FlowNodePlanner = "planner"
	FlowNodeSession = "session"
	FlowNodeGate    = "gate"
	FlowNodeCI      = "ci"
	FlowNodeJudge   = "judge"
	FlowNodeMerged  = "main"
	FlowNodeDone    = "done"
	FlowNodeHeld    = "held"
	FlowNodeWait    = "wait"
)

// Arrow ids of the runner diagram (jm and md keep main's ids).
const (
	FlowEdgeDispatch = "ps"
	FlowEdgeToGate   = "sg"
	FlowEdgeBlocked  = "gb"
	FlowEdgeToCI     = "gc"
	FlowEdgeRed      = "cr"
	FlowEdgeToJudge  = "cj"
	FlowEdgeReject   = "jr"
	FlowEdgeMerge    = "jm"
	FlowEdgeClose    = "md"
	FlowEdgeHold     = "ch"
)

// How an arrow is drawn (main's Route).
const (
	FlowRouteH         = "h"
	FlowRouteV         = "v"
	FlowRouteGapTop    = "gap_top"
	FlowRouteLoopUnder = "loop_under"
	FlowRouteSkipUnder = "skip_under"
	FlowRouteBackUnder = "back_under"
)

// ForkFlowNode is one box: (id, label, col, row, planned, note) of main.
type ForkFlowNode struct {
	ID, Label string
	Col, Row  int
	Planned   bool
	Note      string
}

// ForkFlowGroup is boxes that act as one step (a dashed frame); an edge may name the group id as an end.
type ForkFlowGroup struct {
	ID, Label string
	Nodes     []string
}

// ForkFlowEdge is one arrow: (id, from, tos, label, planned, route) of main.
type ForkFlowEdge struct {
	ID, From string
	To       []string
	Label    string
	Planned  bool
	Route    string
}

// ForkFlowLane is one timeline lane: its id, the box it belongs to, its label.
type ForkFlowLane struct {
	ID, Node, Label string
}

// ForkFlowDef is one diagram.
type ForkFlowDef struct {
	Kind   string
	Nodes  []ForkFlowNode
	Groups []ForkFlowGroup
	Edges  []ForkFlowEdge
	Lanes  []ForkFlowLane
}

var forkFlowDefs = struct {
	sync.Mutex
	m map[string]*ForkFlowDef
}{m: map[string]*ForkFlowDef{}}

// ForkRegisterFlowDef adds (or replaces) the definition of a workflow type.
func ForkRegisterFlowDef(d *ForkFlowDef) {
	forkFlowDefs.Lock()
	defer forkFlowDefs.Unlock()
	forkFlowDefs.m[d.Kind] = d
}

// forkFlowDef is the definition of kind, nil when none is registered.
func forkFlowDef(kind string) *ForkFlowDef {
	forkFlowDefs.Lock()
	defer forkFlowDefs.Unlock()
	return forkFlowDefs.m[kind]
}

func init() {
	ForkRegisterFlowDef(&ForkFlowDef{
		Kind: ForkFlowKindRunner,
		Nodes: []ForkFlowNode{
			{ID: FlowNodeBoss, Label: "Boss", Col: 0, Row: 0}, {ID: FlowNodePlanner, Label: "Planner", Col: 1, Row: 0},
			{ID: FlowNodeHeld, Label: "Held", Col: 3, Row: 0}, {ID: FlowNodeWait, Label: "Waiting", Col: 4, Row: 0},
			{ID: FlowNodeSession, Label: "Session", Col: 1, Row: 1, Note: "build"},
			{ID: FlowNodeGate, Label: "Gate", Col: 2, Row: 1, Note: "checks and review"},
			{ID: FlowNodeCI, Label: "CI", Col: 3, Row: 1}, {ID: FlowNodeJudge, Label: "Judge", Col: 4, Row: 1},
			{ID: FlowNodeMerged, Label: "Merged", Col: 5, Row: 1}, {ID: FlowNodeDone, Label: "Done", Col: 6, Row: 1},
		},
		Edges: []ForkFlowEdge{
			{ID: FlowEdgeDispatch, From: FlowNodePlanner, To: []string{FlowNodeSession}, Label: "dispatch", Route: FlowRouteV},
			{ID: FlowEdgeToGate, From: FlowNodeSession, To: []string{FlowNodeGate}, Label: "to gate", Route: FlowRouteH},
			{ID: FlowEdgeBlocked, From: FlowNodeGate, To: []string{FlowNodeSession}, Label: "blocked", Route: FlowRouteLoopUnder},
			{ID: FlowEdgeToCI, From: FlowNodeGate, To: []string{FlowNodeCI}, Label: "to CI", Route: FlowRouteH},
			{ID: FlowEdgeRed, From: FlowNodeCI, To: []string{FlowNodeSession}, Label: "red", Route: FlowRouteBackUnder},
			{ID: FlowEdgeToJudge, From: FlowNodeCI, To: []string{FlowNodeJudge}, Label: "to judge", Route: FlowRouteH},
			{ID: FlowEdgeReject, From: FlowNodeJudge, To: []string{FlowNodeSession}, Label: "reject", Route: FlowRouteBackUnder},
			{ID: FlowEdgeMerge, From: FlowNodeJudge, To: []string{FlowNodeMerged}, Label: "merge", Route: FlowRouteH},
			{ID: FlowEdgeClose, From: FlowNodeMerged, To: []string{FlowNodeDone}, Label: "close", Route: FlowRouteH},
			{ID: FlowEdgeHold, From: FlowNodeCI, To: []string{FlowNodeHeld}, Label: "held", Route: FlowRouteV},
		},
		Lanes: []ForkFlowLane{
			{ID: FlowNodeBoss, Node: FlowNodeBoss, Label: "Boss"}, {ID: FlowNodePlanner, Node: FlowNodePlanner, Label: "Planner"},
			{ID: FlowNodeSession, Node: FlowNodeSession, Label: "Session"}, {ID: FlowNodeGate, Node: FlowNodeGate, Label: "Gate"},
			{ID: FlowNodeCI, Node: FlowNodeCI, Label: "CI"}, {ID: FlowNodeJudge, Node: FlowNodeJudge, Label: "Judge"},
			{ID: FlowNodeWait, Node: FlowNodeWait, Label: "Waiting"},
		},
	})
}

// Geometry: the box size and spacing of main's flowdefs.py (and the flow app's diagram/layout.ts).
const (
	flowNodeW, flowNodeH = 140, 64
	flowX0, flowColW     = 10, 208
	flowFramePad         = 10
	flowSide             = 40
	flowGapTopY          = 108
	flowLoopY            = 222
	flowSkipY            = 248
	flowBackY            = 274
	flowBackUnderPad     = 20
	flowLabelUp          = 18
	flowLabelBeside      = 66
	flowCanvasPad        = 30
)

var flowRowY = []float64{16, 136, 212} // command row, work row, the row under it

// ForkFlowPt is one point [x, y].
type ForkFlowPt [2]float64

// ForkFlowLayout is where the flow app draws each box, frame and arrow (types.ts Layout).
type ForkFlowLayout struct {
	Canvas struct {
		W float64 `json:"w"`
		H float64 `json:"h"`
	} `json:"canvas"`
	Boxes  map[string]forkFlowXY    `json:"boxes"`
	Frames map[string]forkFlowRect  `json:"frames"`
	Edges  map[string]forkFlowRoute `json:"edges"`
}

type forkFlowXY struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type forkFlowRect struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type forkFlowRoute struct {
	Points []ForkFlowPt `json:"points"`
	Label  ForkFlowPt   `json:"label"`
}

// forkFlowGeometry is main's geometry(): the layout of every box, frame and arrow of d.
func forkFlowGeometry(d *ForkFlowDef) *ForkFlowLayout {
	if d.Kind == ForkFlowKindRunner {
		return forkFlowRunnerGeometry(d) // its own placement, as main had a fixed one for the old workflow
	}
	if strings.Contains(d.Kind, flowEngineKeySep) {
		return forkFlowPlaced(d, flowEngineRowY, true) // HM-145: the engine's diagrams, placed like the runner's
	}
	l := &ForkFlowLayout{Boxes: map[string]forkFlowXY{}, Frames: map[string]forkFlowRect{}, Edges: map[string]forkFlowRoute{}}
	for _, n := range d.Nodes {
		l.Boxes[n.ID] = forkFlowXY{X: float64(flowX0 + n.Col*flowColW), Y: flowRowY[n.Row]}
	}
	for _, g := range d.Groups {
		x0, y0, x1, y1 := 1e18, 1e18, -1e18, -1e18
		for _, m := range g.Nodes {
			b := l.Boxes[m]
			x0, y0, x1, y1 = min(x0, b.X), min(y0, b.Y), max(x1, b.X), max(y1, b.Y)
		}
		l.Frames[g.ID] = forkFlowRect{X: x0 - flowFramePad, Y: y0 - flowFramePad, W: x1 - x0 + flowNodeW + 2*flowFramePad,
			H: y1 - y0 + flowNodeH + 2*flowFramePad}
	}
	rect := func(n string) forkFlowRect {
		if f, ok := l.Frames[n]; ok {
			return f
		}
		b := l.Boxes[n]
		return forkFlowRect{X: b.X, Y: b.Y, W: flowNodeW, H: flowNodeH}
	}
	cx := func(n string) float64 { r := rect(n); return r.X + r.W/2 }
	top := func(n string) float64 { return rect(n).Y }
	bottom := func(n string) float64 { r := rect(n); return r.Y + r.H }
	left := func(n string) float64 { return rect(n).X }
	right := func(n string) float64 { r := rect(n); return r.X + r.W }
	mid := func(n string) float64 { // the arrows of a frame meet it level with the boxes of its top row
		pad := 0.0
		if _, ok := l.Frames[n]; ok {
			pad = flowFramePad
		}
		return top(n) + pad + flowNodeH/2
	}
	for _, e := range d.Edges {
		a, b := e.From, e.To[0]
		var pts []ForkFlowPt
		var lab ForkFlowPt
		switch e.Route {
		case FlowRouteH:
			pts = []ForkFlowPt{{right(a), mid(a)}, {left(b), mid(b)}}
			lab = ForkFlowPt{(right(a) + left(b)) / 2, mid(a) - flowLabelUp}
		case FlowRouteV:
			down := top(b) > top(a)
			y0, y1, dx := top(a), bottom(b), float64(flowLabelBeside)
			if down {
				y0, y1, dx = bottom(a), top(b), 0
			}
			pts = []ForkFlowPt{{cx(a), y0}, {cx(b), y1}}
			lab = ForkFlowPt{cx(a) + dx, (y0 + y1) / 2}
		case FlowRouteGapTop:
			pts = []ForkFlowPt{{cx(a) - flowSide, bottom(a)}, {cx(a) - flowSide, flowGapTopY}, {cx(b) + flowSide, flowGapTopY}, {cx(b) + flowSide, top(b)}}
			lab = ForkFlowPt{(cx(a) + cx(b)) / 2, flowGapTopY}
		case FlowRouteLoopUnder:
			pts = []ForkFlowPt{{cx(a) - flowSide, bottom(a)}, {cx(a) - flowSide, flowLoopY}, {cx(b) + flowSide, flowLoopY}, {cx(b) + flowSide, bottom(b)}}
			lab = ForkFlowPt{(cx(a) + cx(b)) / 2, flowLoopY}
		case FlowRouteSkipUnder:
			pts = []ForkFlowPt{{cx(a) + flowSide, bottom(a)}, {cx(a) + flowSide, flowSkipY}, {cx(b), flowSkipY}, {cx(b), bottom(b)}}
			lab = ForkFlowPt{(cx(a) + flowSide + cx(b)) / 2, flowSkipY}
		default: // back under: back to the session under everything between
			low := max(float64(flowBackY), bottom(a)+flowBackUnderPad)
			pts = []ForkFlowPt{{cx(a), bottom(a)}, {cx(a), low}, {cx(b) - flowSide, low}, {cx(b) - flowSide, bottom(b)}}
			lab = ForkFlowPt{(cx(a) + cx(b) - flowSide) / 2, low}
		}
		l.Edges[e.ID] = forkFlowRoute{Points: pts, Label: lab}
	}
	for n := range l.Boxes {
		l.Canvas.W = max(l.Canvas.W, right(n)+flowFramePad)
		l.Canvas.H = max(l.Canvas.H, bottom(n)+flowCanvasPad)
	}
	for _, e := range l.Edges {
		for _, p := range e.Points {
			l.Canvas.H = max(l.Canvas.H, p[1]+flowCanvasPad)
		}
	}
	return l
}
