package hm

// HM-20: why the goal or task stood still in each wait of the Waiting lane. The reason is an attribution by overlap in
// time: the arrows whose waits were open during the gap, with their tasks; a PR link for every task waiting past the
// dispatch. A wait still going on takes the Waiting box's own note and links.

import (
	"slices"
	"strings"
)

const flowWaitSep = "; "

// forkFlowWaitReasons sets Note and Links on the spans of the Waiting lane; prOf maps a task to its PR address.
func forkFlowWaitReasons(f *ForkFlow, prOf map[string]string) {
	var node *forkFlowNodeOut
	for i := range f.Nodes {
		if f.Nodes[i].ID == FlowNodeWait {
			node = &f.Nodes[i]
		}
	}
	for li := range f.Lanes {
		if f.Lanes[li].ID != FlowNodeWait {
			continue
		}
		for ri := range f.Lanes[li].Rows {
			spans := f.Lanes[li].Rows[ri].Spans
			for si := range spans {
				sp := &spans[si]
				if sp.StartS == nil || sp.EndS == nil {
					continue
				}
				if live := si == len(spans)-1 && node != nil && node.CurrentS != nil && node.Note != nil; live {
					sp.Note, sp.Links = node.Note, append([]forkFlowLink{}, node.Links...)
					continue
				}
				var parts []string
				sp.Links = []forkFlowLink{}
				for _, e := range f.Edges {
					var ids []string
					for _, w := range e.Waits {
						if w.StartS != nil && *w.StartS < *sp.EndS && (w.EndS == nil || *w.EndS > *sp.StartS) && !slices.Contains(ids, w.TaskID) {
							ids = append(ids, w.TaskID)
						}
					}
					if len(ids) == 0 {
						continue
					}
					parts = append(parts, e.Label+flowSummarySep+strings.Join(ids, ", "))
					for _, id := range ids {
						pr := httpsURL(prOf[id])
						if e.ID != FlowEdgeDispatch && pr != "" && !slices.ContainsFunc(sp.Links, func(l forkFlowLink) bool { return l.URL == pr }) {
							sp.Links = append(sp.Links, forkFlowLink{Label: flowLinkPR + " " + id, URL: pr})
						}
					}
				}
				sp.Note = flowPtr(flowWaitUnknown)
				if len(parts) > 0 {
					sp.Note = flowPtr(strings.Join(parts, flowWaitSep))
				}
			}
		}
	}
}
