package hm

// HM-21: why each rejection of the flow rejected. On the Go runner a rejection is a gate.blocked step or a judge.verdict
// that rejects; its cause is the step's detail (the gate's problems, the judge's reasons), already shown on the task's
// trace without the text switch, so it is not guarded text. The events record no head commit, so there is none here.

import (
	"strings"
	"time"
)

const (
	FlowRejectGate  = "gate"
	FlowRejectJudge = "judge"
	flowSummarySep  = ": " // traceSummary's head and detail
)

type forkFlowRejection struct {
	Source       string  `json:"source"`         // gate or judge
	Cause        *string `json:"cause"`          // the problems or reasons; null when the step names none
	TaskID       string  `json:"task_id"`        //
	TaskTitle    string  `json:"task_title"`     //
	PRURL        *string `json:"pr_url"`         // a GitHub pull request address, else null
	Round        int     `json:"round"`          // 1-based among the task's rejections
	Rounds       int     `json:"rounds"`         //
	ReworkStartS *int64  `json:"rework_start_s"` // to the next prompt sent to the task's session; null when none yet
	ResolvedBy   *string `json:"resolved_by"`    // the id of the first later pass of the same source; null when none
}

// forkFlowDetail (HM-29) is what the popover and the inspector show for any other verdict, warning or failure step:
// its full detail (the title is clipped), the PR, and the task's next step.
type forkFlowDetail struct {
	Cause *string `json:"cause"`
	PRURL *string `json:"pr_url"`
	Next  *string `json:"next"` // the id of the task's next step; null when none yet
}

// forkFlowRejections sets Rejection on the rejecting events of one task's flow; steps are the trace steps behind events
// (same order and length).
func forkFlowRejections(events []forkFlowEvent, steps []TraceStep, taskID, title, taskPR string) {
	var idx []int
	for i, st := range steps {
		if st.Kind == flowEvBlocked || judgeRejected(st) {
			idx = append(idx, i)
		}
	}
	at := func(i int) time.Time { t, _ := time.Parse(time.RFC3339, steps[i].TS); return t }
	for round, i := range idx {
		st := steps[i]
		r := &forkFlowRejection{Source: FlowRejectGate, TaskID: taskID, TaskTitle: title, Round: round + 1, Rounds: len(idx)}
		if st.Kind != flowEvBlocked {
			r.Source = FlowRejectJudge
		}
		if _, detail, ok := strings.Cut(st.Summary, flowSummarySep); ok && strings.TrimSpace(detail) != "" {
			r.Cause = flowPtr(detail)
		}
		for _, pr := range []string{st.Links.PR, taskPR} {
			if prURLRe.MatchString(pr) {
				r.PRURL = flowPtr(pr)
				break
			}
		}
		for j := i + 1; j < len(steps); j++ {
			nx := steps[j]
			if r.ReworkStartS == nil && nx.Kind == flowEvPrompt && nx.Role == flowRoleTask && !at(i).IsZero() && !at(j).IsZero() {
				r.ReworkStartS = flowPtr(int64(at(j).Sub(at(i)).Seconds()))
			}
			pass := (r.Source == FlowRejectGate && nx.Kind == flowEvPassed) || (r.Source == FlowRejectJudge && nx.Kind == flowEvVerdict && !judgeRejected(nx))
			if r.ResolvedBy == nil && pass {
				r.ResolvedBy = flowPtr(events[j].ID)
			}
		}
		events[i].Rejection = r
	}
	for i, st := range steps {
		e := &events[i]
		if e.Rejection != nil || (e.Kind != FlowKindVerdict && e.Severity == FlowSevOK) {
			continue
		}
		d := &forkFlowDetail{}
		if _, detail, ok := strings.Cut(st.Summary, flowSummarySep); ok && strings.TrimSpace(detail) != "" {
			d.Cause = flowPtr(detail)
		}
		for _, pr := range []string{st.Links.PR, taskPR} {
			if prURLRe.MatchString(pr) {
				d.PRURL = flowPtr(pr)
				break
			}
		}
		if i+1 < len(events) {
			d.Next = flowPtr(events[i+1].ID)
		}
		e.Detail = d
	}
}

// forkFlowRenumberRejections keeps resolved_by pointing at the same event when the goal scope renumbers the events of
// its tasks: old holds each event's task and id before the renumbering.
func forkFlowRenumberRejections(events []forkFlowEvent, old [][2]string) {
	now := map[[2]string]string{}
	for i, o := range old {
		now[o] = events[i].ID
	}
	remap := func(task string, id *string) *string {
		if x, ok := now[[2]string{task, *id}]; ok {
			return flowPtr(x)
		}
		return nil
	}
	for i := range events {
		if d := events[i].Detail; d != nil && d.Next != nil && events[i].TaskID != nil {
			c := *d
			c.Next = remap(*events[i].TaskID, d.Next)
			events[i].Detail = &c
		}
		if r := events[i].Rejection; r != nil && r.ResolvedBy != nil {
			c := *r
			c.ResolvedBy = remap(r.TaskID, r.ResolvedBy)
			events[i].Rejection = &c
		}
	}
}
