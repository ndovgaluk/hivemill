package hm

import "fmt"

// derived values of the overview pages (now.html with home.html, board.html, machines.html, hub.html): the links,
// sentences and fields those templates take from page methods, template helpers and json:"-" fields.
const (
	forkDerivedHome     = "home"
	forkDerivedBoard    = "board"
	forkDerivedMachines = "machines"
	forkDerivedHub      = "hub"
	forkBoardDone       = "done" // BoardColumn.ID of today's finished tasks
	forkBoardView       = "view"
	forkBoardViewAll    = "all"
	forkBoardTask       = "t"
	forkCardAnchor      = "#c-"
	forkAgentsAnchor    = "#agents"
	forkStepsAnchor     = "#steps"
)

type forkTabView struct {
	OvTab
	Href    string `json:"href"`
	Current bool   `json:"current"`
}

type forkLookView struct {
	Href        string `json:"href"`
	AllProjects bool   `json:"all_projects"`
}

type forkInboxView struct {
	NeedWord        string `json:"need_word"`
	PromptsHref     string `json:"prompts_href"`
	InvestigateHref string `json:"investigate_href"`
	PRHref          string `json:"pr_href"`
}

type forkRunView struct {
	Href            string `json:"href"`
	HistoryHref     string `json:"history_href"`
	InvestigateHref string `json:"investigate_href"`
	Cost            string `json:"cost"`
}

type forkSourceView struct {
	Href        string `json:"href"`
	LastAge     string `json:"last_age"`
	LastStale   bool   `json:"last_stale"`
	PulledAge   string `json:"pulled_age"`
	PulledStale bool   `json:"pulled_stale"`
}

type forkHomeView struct {
	Tabs            []forkTabView    `json:"tabs"`
	Look            []forkLookView   `json:"look"`
	Inbox           []forkInboxView  `json:"inbox"`
	Running         []forkRunView    `json:"running"`
	PlannerHref     []string         `json:"planner_href"`
	PlannerCost     []string         `json:"planner_cost"`
	Machines        []forkSourceView `json:"machines"`
	NoMachineEvents bool             `json:"no_machine_events"`
	PortfolioHref   []string         `json:"portfolio_href"`
	PortfolioCost   [][3]string      `json:"portfolio_cost"` // today, 7 days, 30 days
	BoardHref       string           `json:"board_href"`
	AgentsHref      string           `json:"agents_href"`
	ActivityHref    string           `json:"activity_href"`
	SpendHref       string           `json:"spend_href"`
	ChangelogHref   string           `json:"changelog_href"`
	LimitsHref      string           `json:"limits_href"`
	SpentToday      string           `json:"spent_today"`
	SpentWeek       string           `json:"spent_week"`
	AllWeek         string           `json:"all_week"`
	WeekCap         string           `json:"week_cap"`
}

func forkHomeDerived(p *obsPage) forkHomeView {
	v := forkHomeView{Tabs: []forkTabView{}, Look: []forkLookView{}, Inbox: []forkInboxView{}, Running: []forkRunView{},
		PlannerHref: []string{}, PlannerCost: []string{}, Machines: []forkSourceView{}, PortfolioHref: []string{}, PortfolioCost: [][3]string{},
		BoardHref: p.Q("/board"), AgentsHref: p.Q("/machines") + forkAgentsAnchor, ActivityHref: p.TabQ("activity"),
		SpendHref: p.Q("/spend"), ChangelogHref: p.Q("/changelog"), LimitsHref: p.Q("/limits")}
	for _, t := range p.Tabs() {
		v.Tabs = append(v.Tabs, forkTabView{OvTab: t, Href: p.TabQ(t.Key), Current: t.Key == p.Tab})
	}
	if p.Head != nil {
		for _, l := range p.LookRows(p.Head.Look) {
			v.Look = append(v.Look, forkLookView{Href: l.Href, AllProjects: l.AllProjects})
		}
	}
	if h := p.HomePg; h != nil {
		for _, r := range h.Inbox {
			x := forkInboxView{NeedWord: needWord(r.Kind), PRHref: forkSafeURL(r.PR)}
			if r.TaskHref != "" {
				x.PromptsHref = p.Q("/task", "k", r.Key, forkViewKey, forkViewHistory) + forkStepsAnchor
				x.InvestigateHref = p.InvestigateTaskQ(r.Key)
			}
			v.Inbox = append(v.Inbox, x)
		}
		v.SpentToday, v.SpentWeek, v.AllWeek = p.UsageRead.Cost(h.SpentToday), p.UsageRead.Cost(h.SpentWeek), p.UsageRead.Cost(h.AllWeek)
		if h.WeekCap != 0 {
			v.WeekCap = usd(h.WeekCap)
		}
	}
	if n := p.NowPg; n != nil {
		for _, r := range n.Running {
			x := forkRunView{Href: p.Q("/task", "k", r.Key), Cost: p.UsageRead.Cost(r.USD)}
			if r.Key != "" {
				x.HistoryHref = p.Q("/task", "k", r.Key, forkViewKey, forkViewHistory) + forkStepsAnchor
				x.InvestigateHref = p.InvestigateTaskQ(r.Key)
			}
			v.Running = append(v.Running, x)
		}
		for _, r := range n.Planner {
			v.PlannerHref = append(v.PlannerHref, p.Q("/session", "s", r.Session))
			v.PlannerCost = append(v.PlannerCost, p.UsageRead.Cost(r.USD))
		}
		for _, m := range n.Machines {
			v.Machines = append(v.Machines, forkSourceView{Href: p.Q("/", "machine", m.Machine, "tab", "activity"),
				LastAge: m.LastAge, LastStale: m.LastStale, PulledAge: m.PulledAge, PulledStale: m.PulledStale})
		}
		v.NoMachineEvents = n.NoMachineEvents()
		for _, l := range n.Portfolio {
			v.PortfolioHref = append(v.PortfolioHref, p.Q("/project", "p", l.Project))
			v.PortfolioCost = append(v.PortfolioCost, [3]string{p.UsageRead.Cost(l.USDToday), p.UsageRead.Cost(l.USD7d), p.UsageRead.Cost(l.USD30d)})
		}
	}
	return v
}

type forkCardView struct {
	BoardCard
	Href string `json:"href"` // "" for a task that never ran
	On   bool   `json:"on"`   // the task open in the panel
}

type forkGroupView struct {
	Name     string         `json:"name"`
	Bad      bool           `json:"bad"`
	Count    int            `json:"count"`
	Cards    []forkCardView `json:"cards"`
	More     []forkCardView `json:"more"`      // behind "N more"
	MoreN    int            `json:"more_n"`    // Count minus the shown cards
	MoreOpen bool           `json:"more_open"` // the panel's task is behind "more"
	Listed   int            `json:"listed"`    // cards the board loaded; under Count, the fold says so
}

type forkColumnView struct {
	ID     string          `json:"id"`
	Name   string          `json:"name"`
	Count  int             `json:"count"`
	Text   string          `json:"text"` // the done line, or the empty column's sentence
	Groups []forkGroupView `json:"groups"`
}

type forkPanelView struct {
	InvestigateHref string `json:"investigate_href"`
	HistoryHref     string `json:"history_href"`
	CloseHref       string `json:"close_href"`
	PRHref          string `json:"pr_href"`
	PhaseCost       string `json:"phase_cost"`
	Earlier         string `json:"earlier"` // "N earlier steps are", "" when none
}

type forkBoardViewT struct {
	Line       string           `json:"line"`
	All        bool             `json:"all"`
	ToggleHref string           `json:"toggle_href"`
	Columns    []forkColumnView `json:"columns"`
	Empty      []forkColumnView `json:"empty"`
	Panel      *forkPanelView   `json:"panel"`
}

func forkBoardDerived(p *obsPage) forkBoardViewT {
	b := p.BoardPg
	v := forkBoardViewT{Line: boardLine(b, p.Waiting), All: p.BoardAll(), ToggleHref: p.Q("/board", forkBoardView, forkBoardViewAll),
		Columns: []forkColumnView{}, Empty: []forkColumnView{}}
	if v.All {
		v.ToggleHref = p.Q("/board")
	}
	cards := func(cs []BoardCard) []forkCardView {
		out := []forkCardView{}
		for _, c := range cs {
			x := forkCardView{BoardCard: c, On: c.Key != "" && p.Panel != nil && c.Key == p.Panel.Key}
			if c.Key != "" {
				x.Href = p.BoardQ(forkBoardTask, c.Key) + forkCardAnchor + c.Key
			}
			out = append(out, x)
		}
		return out
	}
	col := func(c BoardColumn) forkColumnView {
		x := forkColumnView{ID: c.ID, Name: c.Name, Count: c.Count, Groups: []forkGroupView{}}
		if c.ID == forkBoardDone {
			x.Text = doneLine(b.Done)
		} else if len(c.Groups) == 0 {
			x.Text = boardEmpty[c.ID]
		}
		for _, g := range c.Groups {
			parts := cardParts(g)
			x.Groups = append(x.Groups, forkGroupView{Name: groupName(c.ID, g), Bad: g.Bad, Count: g.Count, Cards: cards(parts[0]), More: cards(parts[1]),
				MoreN: g.Count - len(parts[0]), MoreOpen: holdsCard(parts[1], p.Panel), Listed: len(g.Cards)})
		}
		return x
	}
	for _, c := range p.BoardColumns() {
		v.Columns = append(v.Columns, col(c))
	}
	for _, c := range p.BoardEmpty() {
		v.Empty = append(v.Empty, col(c))
	}
	if pn := p.Panel; pn != nil {
		x := &forkPanelView{CloseHref: p.BoardQ() + forkCardAnchor + pn.Key, PRHref: forkSafeURL(pn.PR)}
		if pn.Task != "" {
			x.InvestigateHref, x.HistoryHref = p.InvestigateTaskQ(pn.Key), p.Q("/task", "k", pn.Key, forkViewKey, forkViewHistory)
		}
		if pn.Phase != nil && pn.Phase.USD != 0 {
			x.PhaseCost = p.UsageRead.Cost(pn.Phase.USD)
		}
		if pn.Earlier > 0 {
			x.Earlier = plural(pn.Earlier, "earlier step is", "earlier steps are")
		}
		v.Panel = x
	}
	return v
}

// forkMachinesViewT is MachinesPage.View (json:"-") with its method values.
type forkMachinesViewT struct {
	*MachinesView
	ReadyText string `json:"ready_text"`
}

type forkHubNeedView struct {
	TaskHref string `json:"task_href"`
	Href     string `json:"href"`
	PRHref   string `json:"pr_href"`
	Tone     string `json:"tone"`
	Open     string `json:"open"` // what the Open button opens
}

type forkHubRowView struct {
	Home, Flow, Spend, Machines string
	Aliases                     []string
	Today, Week                 string // the peer's spend with its own usage read
	Budget                      string // "$x of $y a week" ("" without a $ cap), then the 7-day usage
	NoCap                       bool
	Woke                        string // the planner's last wake, "3m" ("" when none)
}

type forkHubView struct {
	LeftOut string            `json:"left_out"`
	Needs   []forkHubNeedView `json:"needs"`
	Rows    []forkHubRowView  `json:"rows"`
}

const (
	forkHubOpenPR       = "PR"
	forkHubOpenQuestion = "question"
	forkHubOpenTask     = "task"
	forkHubOpenFactory  = "factory"
	forkKindQuestion    = "question"
	forkHubBudget       = "%s of $%s a week"
	forkHubUsage        = ", 7-day usage %s%% of %d%%"
)

func forkHubDerived(p *obsPage) forkHubView {
	h := p.HubPg
	v := forkHubView{LeftOut: h.LeftOut(), Needs: []forkHubNeedView{}, Rows: []forkHubRowView{}}
	for _, n := range h.Needs {
		x := forkHubNeedView{Href: string(peerHref(n.Base, n.Href)), Tone: obsFuncs["needClass"].(func(string) string)(n.Kind)}
		if n.Key != "" {
			x.TaskHref = string(peerHref(n.Base, taskHref(n.Key)))
		}
		switch {
		case n.PR != "" && n.Href == n.PR:
			x.Open = forkHubOpenPR
		case n.Kind == forkKindQuestion || n.Ask != 0:
			x.Open = forkHubOpenQuestion
		case n.Key != "":
			x.Open = forkHubOpenTask
		default:
			x.Open = forkHubOpenFactory
		}
		if n.PR != "" && n.Href != n.PR {
			x.PRHref = forkSafeURL(n.PR)
		}
		v.Needs = append(v.Needs, x)
	}
	for _, r := range h.Rows {
		x := forkHubRowView{Home: string(peerHref(r.URL, "/")), Flow: string(peerHref(r.URL, "/flow")), Spend: string(peerHref(r.URL, "/spend")),
			Machines: string(peerHref(r.URL, "/machines")), Aliases: []string{}}
		for _, a := range r.Aliases {
			x.Aliases = append(x.Aliases, string(peerHref(a.URL, "/")))
		}
		if m := r.Summary; m != nil {
			x.Today, x.Week = m.Spend.UsageRead.Cost(m.Spend.TodayUSD), m.Spend.UsageRead.Cost(m.Spend.WeekUSD)
			if m.Budget.WeeklyCapUSD != nil {
				x.Budget = fmt.Sprintf(forkHubBudget, x.Week, fp(m.Budget.WeeklyCapUSD))
			} else {
				x.NoCap = true
			}
			if m.Budget.Usage7dPct != nil {
				x.Budget += fmt.Sprintf(forkHubUsage, fp(m.Budget.Usage7dPct), m.Budget.Usage7dCapPct)
			}
			if m.Planner.LastWake != "" {
				x.Woke = obsFuncs["ago"].(func(string) string)(m.Planner.LastWake)
			}
		}
		v.Rows = append(v.Rows, x)
	}
	return v
}
