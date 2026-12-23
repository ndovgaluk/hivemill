package hm

import "slices"

// The runner diagram's own placement (HM-161, docs/fork-flow.md "Runner layout"). Box size and column pitch are
// main's; the work row sits at main's old-workflow height (176), so a three-chip band fits under the top row. Nothing
// overlaps: TestForkFlowLayoutNoOverlap checks every registered kind with the sizes below.

// Sizes the flow app draws with (diagram.module.css): the link-chip band under a box and an arrow's label chip.
const (
	flowChipTop   = 70  // .links top
	flowChipH     = 20  // one link chip, border included
	flowChipGap   = 4   // .links gap
	flowChipRows  = 3   // BoxNode MAX_LINK_CHIPS
	flowChipW     = 104 // .linkChip max-width
	flowChipBandH = flowChipRows*flowChipH + (flowChipRows-1)*flowChipGap

	flowLabelH       = 20  // .chip: 12 px mono, 1 px padding and border
	flowLabelCharW   = 7.3 // one 12 px mono character
	flowLabelPadW    = 14  // .chip padding and border, left and right
	flowLabelMinText = 7   // the longest duration or count a label shows ("12h 30m")

	flowExitInset   = 30 // a back or vertical arrow leaves its box this far from the right edge: clear of the chips and the badge
	flowLaneClear   = 16 // the first back lane: this far under the work row's chip band
	flowLaneGap     = 28 // between back lanes
	flowEntryGap    = 14 // between the verticals that rise left of Session
	flowEntryStep   = 16 // between the heights at which the back arrows enter Session's left side
	flowBesideGap   = 6  // a vertical arrow's label: this far right of the arrow
	flowAboveRowGap = 1  // a forward arrow's label sits this far above the boxes it joins

	flowBadgeIn  = 22 // .badge: a two-digit finding count over the top right corner, 8 px out
	flowBadgeOut = 8
	flowBadgeH   = 20
	flowLegendW  = 150 // .legend max-width, at the canvas's top right (8 px in)
	flowLegendH  = 120
	flowLegendIn = 8
)

var (
	flowRunnerRowY = []float64{16, 176}
	// HM-145: the engine diagrams' work row sits lower, so the labels of the arrows between the rows fit in a strip
	// under the top row's chip band, clear of it and of the work row's badges
	flowEngineRowY = []float64{16, 216}
)

const flowGapStripDown = 8 // the ab arrow runs this far under the top row's chip band; the strip's labels under it

// forkFlowLabelW is the width the flow app's label chip takes for text, at least that of the longest duration.
func forkFlowLabelW(text string) float64 {
	return float64(max(len([]rune(text)), flowLabelMinText))*flowLabelCharW + flowLabelPadW
}

func forkFlowRunnerGeometry(d *ForkFlowDef) *ForkFlowLayout {
	return forkFlowPlaced(d, flowRunnerRowY, false)
}

// forkFlowPlaced places d on rows rowY. strip (the engine diagrams): vertical arrows' labels and the gap_top arrow
// go in the strip between the top row's chip band and the work row's badges.
func forkFlowPlaced(d *ForkFlowDef, rowY []float64, strip bool) *ForkFlowLayout {
	l := &ForkFlowLayout{Boxes: map[string]forkFlowXY{}, Frames: map[string]forkFlowRect{}, Edges: map[string]forkFlowRoute{}}
	for _, n := range d.Nodes {
		l.Boxes[n.ID] = forkFlowXY{X: float64(flowX0 + n.Col*flowColW), Y: rowY[n.Row]}
	}
	chipsEnd := rowY[0] + flowChipTop + flowChipBandH
	stripY := (chipsEnd + rowY[1] - flowBadgeOut) / 2
	b := func(n string) forkFlowXY { return l.Boxes[n] }
	exit := func(n string) float64 { return b(n).X + flowNodeW - flowExitInset }
	work := rowY[1]
	firstLane := work + flowChipTop + flowChipBandH + flowLaneClear
	var backs []ForkFlowEdge
	for _, e := range d.Edges {
		a, t := e.From, e.To[0]
		switch e.Route {
		case FlowRouteH:
			y := b(a).Y + flowNodeH/2
			l.Edges[e.ID] = forkFlowRoute{Points: []ForkFlowPt{{b(a).X + flowNodeW, y}, {b(t).X, y}},
				// above the row, starting just past the source's finding badge (it may run on over the target's top left)
				Label: ForkFlowPt{b(a).X + flowNodeW + flowBadgeOut + flowAboveRowGap + forkFlowLabelW(e.Label)/2, b(a).Y - flowAboveRowGap - flowLabelH/2}}
		case FlowRouteV: // straight up or down in the source's column, at the exit line
			x, y0, y1 := exit(a), b(a).Y, b(t).Y+flowNodeH
			if b(t).Y > b(a).Y {
				y0, y1 = b(a).Y+flowNodeH, b(t).Y
			}
			ly := (y0 + y1) / 2
			if strip {
				ly = stripY
			}
			l.Edges[e.ID] = forkFlowRoute{Points: []ForkFlowPt{{x, y0}, {x, y1}},
				Label: ForkFlowPt{x + flowBesideGap + forkFlowLabelW(e.Label)/2, ly}}
		case FlowRouteGapTop: // down from the top row, along under its chip band, down into the target's top
			// beside the up arrow of the same column (huge: ab next to ra), clear of the target's badge
			x0, x1, y := exit(a)+flowEntryGap, b(t).X+flowNodeW/2+flowBesideGap, chipsEnd+flowGapStripDown
			w := forkFlowLabelW(e.Label)
			l.Edges[e.ID] = forkFlowRoute{Points: []ForkFlowPt{{x0, b(a).Y + flowNodeH}, {x0, y}, {x1, y}, {x1, b(t).Y}},
				// in the strip under the line, ending left of the source's column exit
				Label: ForkFlowPt{exit(a) - flowBesideGap - w/2, stripY}}
		default:
			backs = append(backs, e)
		}
	}
	// back arrows, nearest first: each its own lane, its own vertical left of the target, its own entry height
	slices.SortStableFunc(backs, func(p, q ForkFlowEdge) int { return int(b(p.From).X - b(q.From).X) })
	into, outOf := map[string]int{}, map[string]int{} // per target: its own verticals and entries; per source: its exits
	for i, e := range backs {
		t := b(e.To[0])
		into[e.To[0]]++
		k := float64(into[e.To[0]])
		lane := firstLane + float64(i)*flowLaneGap
		up := t.X - k*flowEntryGap
		in := t.Y + flowNodeH - k*flowEntryStep
		x := exit(e.From) + float64(outOf[e.From])*flowEntryGap
		outOf[e.From]++
		l.Edges[e.ID] = forkFlowRoute{Points: []ForkFlowPt{{x, b(e.From).Y + flowNodeH}, {x, lane}, {up, lane}, {up, in}, {t.X, in}},
			Label: ForkFlowPt{(x + up) / 2, lane}}
	}
	for n := range l.Boxes {
		l.Canvas.W = max(l.Canvas.W, b(n).X+flowNodeW+flowFramePad)
		l.Canvas.H = max(l.Canvas.H, b(n).Y+flowChipTop+flowChipBandH+flowCanvasPad)
	}
	for _, e := range l.Edges {
		for _, p := range e.Points {
			l.Canvas.H = max(l.Canvas.H, p[1]+flowCanvasPad)
		}
	}
	return l
}
