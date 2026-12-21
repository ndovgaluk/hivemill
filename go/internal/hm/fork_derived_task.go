package hm

import (
	"fmt"
	"strings"
)

// derived values of the task and session pages (drill.html task, events, sessioncost, sessiontokens, originevidence;
// investigate.html): the links, cells and words those templates take from page methods and template functions.
const (
	forkDerivedTask    = "task"
	forkDerivedSession = "session"
	forkViewKey        = "view"
	forkViewTools      = "tools"
	forkSafeScheme     = "https://"
	forkAnchorTx       = "#transcript"
	forkInvEstimated   = " estimated"
	forkInvCostUnknown = "Cost unknown"
	forkInvTokens      = " · %s tokens"
	forkInvTokensNone  = " · tokens unknown"
	forkTurnTool       = "tool" // Turn.Kind of a tool call (obs_transcript.go)
	forkViewHistory    = "history"
)

// forkSafeURL is upstream's safeURL: only an https link is drawn.
func forkSafeURL(s string) string {
	if strings.HasPrefix(s, forkSafeScheme) {
		return s
	}
	return ""
}

// forkEventView is one row of the events template.
type forkEventView struct {
	Href    string `json:"href"` // its session's page ("" without a session)
	Summary string `json:"summary"`
}

func forkEvents(p *obsPage) []forkEventView {
	out := []forkEventView{}
	for _, e := range p.Events {
		v := forkEventView{Summary: eventSummary(e)}
		if e.Session != "" {
			v.Href = p.EvidenceQ("/session", "s", e.Session)
		}
		out = append(out, v)
	}
	return out
}

// forkSessionCost is the sessioncost template; forkSessionTokens the sessiontokens one.
func forkSessionCost(p *obsPage, s *ObsSession) forkCell {
	switch {
	case p.UsageRead.Pending():
		return forkCell{Text: p.UsageRead.Waiting()}
	case s.CostKnown:
		return forkCell{Text: p.UsageRead.Cost(s.Usage.USD)}
	}
	return forkCell{forkCellPending, forkToneWarn}
}

func forkSessionTokens(p *obsPage, s *ObsSession) string {
	switch {
	case p.UsageRead.Pending():
		return p.UsageRead.Waiting()
	case s.Usage.Tokens() != 0:
		return p.UsageRead.Tokens(s.Usage.Tokens())
	}
	return ""
}

// forkSessionRow is one session of the task page's sessions table and of Investigate's model usage.
type forkSessionRow struct {
	Href      string   `json:"href"`
	ToolsHref string   `json:"tools_href"`
	Cost      forkCell `json:"cost"`
	Tokens    string   `json:"tokens"`
	Usage     string   `json:"usage"` // Investigate's line: "$x estimated · N tokens"
}

type forkTaskView struct {
	InvestigateHref string           `json:"investigate_href"`
	HistoryHref     string           `json:"history_href"`
	MachinesHref    string           `json:"machines_href"`
	JSONHref        string           `json:"json_href"`
	AllHref         string           `json:"all_href"` // the All factories page; "" when this server has none
	TraceID         string           `json:"trace_id"`
	PRHref          string           `json:"pr_href"`
	PRNum           string           `json:"pr_num"`
	PhaseCost       []string         `json:"phase_cost"`   // per phase: its cost words ("" for none)
	Inspect         []string         `json:"inspect"`      // per attempt: Investigate at its step
	RowSessions     [][]string       `json:"row_sessions"` // per attempt and row: the row's session page
	Sessions        []forkSessionRow `json:"sessions"`
	Events          []forkEventView  `json:"events"`
	SelectedPR      string           `json:"selected_pr"` // Investigate's selected step: its PR link
	Origin          string           `json:"origin"`      // the machine whose log holds the task (ObsTask.Origin, json:"-")
}

func forkTaskDerived(p *obsPage) forkTaskView {
	t := p.Task
	v := forkTaskView{InvestigateHref: p.InvestigateQ(""), HistoryHref: p.HistoryQ(), MachinesHref: p.Q("/machines"),
		JSONHref: p.Q("/api/obs/v1/task", "k", t.Key), TraceID: TraceID(t.Key), PRHref: forkSafeURL(t.PR),
		PhaseCost: []string{}, Inspect: []string{}, RowSessions: [][]string{}, Sessions: []forkSessionRow{}, Events: forkEvents(p), Origin: t.Origin}
	if v.PRHref != "" {
		v.PRNum = t.PR[strings.LastIndex(t.PR, "/")+1:]
	}
	if p.HasHub {
		v.AllHref = p.Q("/all")
	}
	if p.Run != nil {
		for _, ph := range p.Run.Phases {
			c := ""
			if ph.USD != 0 {
				c = p.UsageRead.Cost(ph.USD)
			}
			v.PhaseCost = append(v.PhaseCost, c)
		}
		for _, a := range p.Run.Attempts {
			v.Inspect = append(v.Inspect, p.InvestigateQ(a.StepID))
			rows := []string{}
			for _, r := range a.Rows {
				h := ""
				if r.Session != "" {
					h = p.EvidenceQ("/session", "s", r.Session)
				}
				rows = append(rows, h)
			}
			v.RowSessions = append(v.RowSessions, rows)
		}
	}
	for _, s := range p.Sessions {
		row := forkSessionRow{Href: p.EvidenceQ("/session", "s", s.ID), ToolsHref: p.EvidenceQ("/session", "s", s.ID, forkViewKey, forkViewTools),
			Cost: forkSessionCost(p, s), Tokens: forkSessionTokens(p, s)}
		switch { // investigate.html's model usage line
		case p.UsageRead.Pending():
			row.Usage = p.UsageRead.Waiting()
		case s.CostKnown:
			row.Usage = usd(s.Usage.USD) + forkInvEstimated
		default:
			row.Usage = forkInvCostUnknown
		}
		if !p.UsageRead.Pending() && s.Usage.Tokens() != 0 {
			row.Usage += fmt.Sprintf(forkInvTokens, p.UsageRead.Tokens(s.Usage.Tokens()))
		} else {
			row.Usage += forkInvTokensNone
		}
		v.Sessions = append(v.Sessions, row)
	}
	if p.Investigation != nil && p.Investigation.Selected != nil {
		v.SelectedPR = forkSafeURL(p.Investigation.Selected.Links.PR)
	}
	return v
}

// forkTurnView is a tool turn's status and elapsed words (Turn.Status, Turn.Elapsed); "" for other turns.
type forkTurnView struct {
	Status  string `json:"status"`
	Elapsed string `json:"elapsed"`
}

type forkSessionView struct {
	Cost             forkCell        `json:"cost"`
	TokensIn         string          `json:"tokens_in"`
	TokensOut        string          `json:"tokens_out"`
	TokensCacheRead  string          `json:"tokens_cache_read"`
	TokensCacheWrite string          `json:"tokens_cache_write"`
	ConversationHref string          `json:"conversation_href"`
	ToolsHref        string          `json:"tools_href"`
	Tools            bool            `json:"tools"` // the Tool calls view is on
	ToolCount        int             `json:"tool_count"`
	BackHref         string          `json:"back_href"` // the task's prompts and actions; "" without a task
	PRHref           string          `json:"pr_href"`
	AllHref          string          `json:"all_href"`
	Turns            []forkTurnView  `json:"turns"`
	Events           []forkEventView `json:"events"`
}

func forkSessionDerived(p *obsPage) forkSessionView {
	s := p.Session
	v := forkSessionView{Cost: forkSessionCost(p, s), TokensIn: p.UsageRead.Tokens(s.Usage.Input), TokensOut: p.UsageRead.Tokens(s.Usage.Output),
		TokensCacheRead: p.UsageRead.Tokens(s.Usage.CacheRead), TokensCacheWrite: p.UsageRead.Tokens(s.Usage.CacheWrite),
		ConversationHref: p.EvidenceQ("/session", "s", s.ID) + forkAnchorTx, ToolsHref: p.EvidenceQ("/session", "s", s.ID, forkViewKey, forkViewTools) + forkAnchorTx,
		Tools: p.Sel.Get(forkViewKey) == forkViewTools, Turns: []forkTurnView{}, Events: forkEvents(p)}
	if p.Task != nil {
		v.BackHref = p.EvidenceQ("/task", "k", p.Task.Key, forkViewKey, forkViewHistory)
		v.PRHref = forkSafeURL(p.Task.PR)
	}
	if p.HasHub {
		v.AllHref = p.Q("/all")
	}
	if p.Transcript != nil {
		v.ToolCount = p.Transcript.ToolCount()
		for _, t := range p.Transcript.Turns {
			x := forkTurnView{}
			if t.Kind == forkTurnTool {
				x = forkTurnView{Status: t.Status(), Elapsed: t.Elapsed()}
			}
			v.Turns = append(v.Turns, x)
		}
	}
	return v
}
