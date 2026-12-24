package hm

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"text/tabwriter"
)

// FlowWaitRank is one arrow of a flow payload with its waits summed (HM-46): known seconds, how many waits, how many
// are still open, and the share of the payload's elapsed time (0 when unknown; waits of parallel tasks can add up to
// more than the elapsed time).
type FlowWaitRank struct {
	Edge  string  `json:"edge"`
	Label string  `json:"label"`
	WaitS int64   `json:"wait_s"`
	Waits int     `json:"waits"`
	Open  int     `json:"open"`
	Share float64 `json:"share"`
}

// RankFlowWaits ranks the arrows of a flow payload (GET /api/fork/v1/flow/task or /goal) by their summed wait, longest
// first; arrows without a wait are left out, a wait of unknown length counts but adds no seconds.
func RankFlowWaits(f *ForkFlow) []FlowWaitRank {
	var out []FlowWaitRank
	for _, e := range f.Edges {
		r := FlowWaitRank{Edge: e.ID, Label: e.Label, Waits: len(e.Waits)}
		for _, w := range e.Waits {
			if w.WaitS != nil {
				r.WaitS += *w.WaitS
			}
			if w.Open {
				r.Open++
			}
		}
		if r.Waits == 0 {
			continue
		}
		if f.ElapsedS != nil && *f.ElapsedS > 0 {
			r.Share = float64(r.WaitS) / float64(*f.ElapsedS)
		}
		out = append(out, r)
	}
	slices.SortStableFunc(out, func(a, b FlowWaitRank) int { return cmp.Compare(b.WaitS, a.WaitS) })
	return out
}

// FlowWaitFilter limits a ranking: Top keeps the first N rows, MinS drops arrows whose summed wait is below it; zero means no limit.
type FlowWaitFilter struct {
	Top  int
	MinS int64
}

// FilterFlowWaitRanks drops arrows below f.MinS, then keeps the first f.Top of the rest.
func FilterFlowWaitRanks(ranks []FlowWaitRank, f FlowWaitFilter) []FlowWaitRank {
	if f.MinS > 0 {
		ranks = slices.DeleteFunc(slices.Clone(ranks), func(r FlowWaitRank) bool { return r.WaitS < f.MinS })
	}
	if f.Top > 0 && len(ranks) > f.Top {
		ranks = ranks[:f.Top]
	}
	return ranks
}

// PrintFlowWaitRank reads one flow payload and prints its filtered ranking, as a table or JSON.
func PrintFlowWaitRank(in io.Reader, w io.Writer, asJSON bool, filter FlowWaitFilter) error {
	var f ForkFlow
	if err := json.NewDecoder(in).Decode(&f); err != nil {
		return fmt.Errorf("flow payload: %w", err)
	}
	ranks := FilterFlowWaitRanks(RankFlowWaits(&f), filter)
	if asJSON {
		return json.NewEncoder(w).Encode(ranks)
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "%s %s\tsecs\twaits\topen\tshare\n", f.Scope, f.ID)
	for _, r := range ranks {
		fmt.Fprintf(tw, "%s %s\t%d\t%d\t%d\t%.0f%%\n", r.Edge, r.Label, r.WaitS, r.Waits, r.Open, 100*r.Share)
	}
	return tw.Flush()
}
