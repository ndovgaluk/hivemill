package hm

import (
	"strings"
	"testing"
)

type flowTestRect struct {
	name       string
	x, y, w, h float64
}

func (r flowTestRect) hits(o flowTestRect) bool {
	return r.x < o.x+o.w && o.x < r.x+r.w && r.y < o.y+o.h && o.y < r.y+r.h
}

// flowTestSeg is one straight stretch of an arrow as a zero-width rectangle; hits counts only a pass through a
// rectangle's inside (an arrow ending on a border is fine).
func flowTestSeg(a, b ForkFlowPt) flowTestRect {
	return flowTestRect{x: min(a[0], b[0]), y: min(a[1], b[1]), w: max(a[0], b[0]) - min(a[0], b[0]), h: max(a[1], b[1]) - min(a[1], b[1])}
}

func (r flowTestRect) crossedBy(s flowTestRect) bool {
	return s.x < r.x+r.w && r.x < s.x+s.w && s.y < r.y+r.h && r.y < s.y+s.h ||
		(s.w == 0 && s.x > r.x && s.x < r.x+r.w && s.y < r.y+r.h && r.y < s.y+s.h) ||
		(s.h == 0 && s.y > r.y && s.y < r.y+r.h && s.x < r.x+r.w && r.x < s.x+s.w)
}

// Every registered diagram: no two of boxes, chip bands, arrow labels and the legend overlap; no arrow passes through
// a box other than its ends, a chip band, the legend or another arrow's label. The runner's back arrows each have
// their own lane and enter Session's left side at their own height.
func TestForkFlowLayoutNoOverlap(t *testing.T) {
	forkFlowDefs.Lock()
	defs := make([]*ForkFlowDef, 0, len(forkFlowDefs.m))
	for _, d := range forkFlowDefs.m {
		defs = append(defs, d)
	}
	forkFlowDefs.Unlock()
	for _, d := range defs {
		l := forkFlowGeometry(d)
		var fixed []flowTestRect
		box := map[string]flowTestRect{}
		for id, b := range l.Boxes {
			box[id] = flowTestRect{"box " + id, b.X, b.Y, flowNodeW, flowNodeH}
			fixed = append(fixed, box[id], flowTestRect{"chips " + id, b.X, b.Y + flowChipTop, flowChipW, flowChipBandH},
				flowTestRect{"badge " + id, b.X + flowNodeW - flowBadgeIn, b.Y - flowBadgeOut, flowBadgeIn + flowBadgeOut, flowBadgeH})
		}
		label := map[string]flowTestRect{}
		for _, e := range d.Edges {
			p, w := l.Edges[e.ID].Label, forkFlowLabelW(e.Label)
			label[e.ID] = flowTestRect{"label " + e.ID, p[0] - w/2, p[1] - flowLabelH/2, w, flowLabelH}
			fixed = append(fixed, label[e.ID])
		}
		fixed = append(fixed, flowTestRect{"legend", l.Canvas.W - flowLegendIn - flowLegendW, flowLegendIn, flowLegendW, flowLegendH})
		for i, a := range fixed {
			for _, b := range fixed[i+1:] {
				if a.hits(b) && !(strings.HasPrefix(a.name, "box ") && b.name == "badge "+strings.TrimPrefix(a.name, "box ")) {
					t.Errorf("%s: %s overlaps %s: %+v %+v", d.Kind, a.name, b.name, a, b)
				}
			}
		}
		for _, e := range d.Edges {
			pts := l.Edges[e.ID].Points
			for i := 1; i < len(pts); i++ {
				s := flowTestSeg(pts[i-1], pts[i])
				for _, r := range fixed {
					own := r.name == "box "+e.From || r.name == "box "+e.To[0] || r.name == "label "+e.ID
					if !own && r.crossedBy(s) {
						t.Errorf("%s: arrow %s %v-%v crosses %s", d.Kind, e.ID, pts[i-1], pts[i], r.name)
					}
				}
			}
		}
	}
	l := forkFlowGeometry(forkFlowDef(ForkFlowKindRunner))
	sess := l.Boxes[FlowNodeSession]
	lanes, entries := map[float64]bool{}, map[float64]bool{}
	for _, id := range []string{FlowEdgeBlocked, FlowEdgeRed, FlowEdgeReject} {
		pts := l.Edges[id].Points
		last, prev := pts[len(pts)-1], pts[len(pts)-2]
		if last[0] != sess.X || prev[0] >= sess.X || prev[1] != last[1] {
			t.Errorf("%s does not enter Session's left side from the left: %v", id, pts)
		}
		lanes[pts[1][1]], entries[last[1]] = true, true
	}
	if len(lanes) != 3 || len(entries) != 3 {
		t.Errorf("back arrows share a lane or an entry: lanes %v entries %v", lanes, entries)
	}
	if h, c := l.Boxes[FlowNodeHeld], l.Boxes[FlowNodeCI]; h.X != c.X || h.Y >= c.Y {
		t.Errorf("Held is not straight above CI: %v %v", h, c)
	}
}
