package hm

import "fmt"

// derived of the page JSON (docs/fork-console-api.md): what upstream's template computes from template methods, for
// the React screens. Later screens add their own keys here.
const (
	forkDerivedFilters = "filters"
	forkDerivedTable   = "tasks_table"
	forkDerivedGoals   = "goals"
	forkDerivedGoal    = "goal"
	forkDerivedProject = "project"
	obsKindProject     = "project"

	// upstream's page kinds that page.html tests for the filters block
	obsKindBoard    = "board"
	obsKindHub      = "hub"
	obsKindError    = "error"
	obsKindMachines = "machines"
	obsKindLimits   = "limits"
	obsKindSettings = "settings"
	obsKindTasks    = "tasks"
	obsKindGoals    = "goals"
	obsKindGoal     = "goal"
	obsKindTask     = "task"
	obsKindSession  = "session"
	obsTabLook      = "look"
	obsPathTasks    = "/tasks"

	// page.html's words in the filters block
	forkPresetLabel   = "Last %d days"
	forkDaysLabel     = "%d days"
	forkAllActivity   = "All activity"
	forkRangeNoteTask = " Matches each task’s latest recorded activity. Tasks without a recorded date appear under All activity."
	forkRangeNote     = " Live status, usage limits and waste reports keep their own time windows."
)

func forkDerived(p *obsPage) map[string]any {
	d := map[string]any{forkDerivedShell: forkShellDerived(p), forkDerivedFilters: forkFiltersDerived(p)}
	switch {
	case p.Kind == obsKindTasks && p.TasksPg != nil:
		d[forkDerivedTable] = forkTableDerived(p.TasksPg.TasksTable)
	case p.Kind == obsKindGoals && p.GoalsPg != nil:
		d[forkDerivedGoals] = forkGoalsView{Open: forkGoalExtras(p.GoalsPg.Open), Done: forkGoalExtras(p.GoalsPg.Done)}
	case p.GoalPg != nil: // the goal page's kind is upstream's "goals", like the index
		g := p.GoalPg
		d[forkDerivedGoal] = forkGoalView{forkGoalExtra: forkGoalOf(g.GoalRow), HeadWord: g.HeadWord(), HeadTone: g.HeadTone(),
			Cost: p.UsageRead.Cost(g.USD), Tokens: p.UsageRead.Tokens(g.Tokens)}
		d[forkDerivedTable] = forkTableDerived(g.Table)
	case p.Kind == obsKindTask && p.Task != nil:
		d[forkDerivedTask] = forkTaskDerived(p)
	case p.Kind == obsKindSession && p.Session != nil:
		d[forkDerivedSession] = forkSessionDerived(p)
	case p.Kind == obsKindNow:
		d[forkDerivedHome] = forkHomeDerived(p)
	case p.Kind == obsKindBoard && p.BoardPg != nil:
		d[forkDerivedBoard] = forkBoardDerived(p)
	case p.Kind == obsKindMachines && p.MachPg != nil && p.MachPg.View != nil:
		d[forkDerivedMachines] = forkMachinesViewT{MachinesView: p.MachPg.View, ReadyText: p.MachPg.View.ReadyText()}
	case p.Kind == obsKindHub && p.HubPg != nil:
		d[forkDerivedHub] = forkHubDerived(p)
	case p.Kind == obsKindFlow && p.FlowPg != nil:
		d[forkDerivedFlow] = forkFlowDerived(p)
	case p.Kind == obsKindQuality && p.QualityPg != nil:
		d[forkDerivedQuality] = forkQualityDerived(p)
	case p.Kind == obsKindSpend && p.SpendPg != nil:
		d[forkDerivedSpend] = forkSpendDerived(p)
	case p.Kind == obsKindChangelog && p.ChangesPg != nil:
		d[forkDerivedChangelog] = forkChangelogDerived(p)
	case p.Kind == obsKindSettings && p.Console != nil:
		d[forkDerivedSettings] = forkSettingsDerived(p)
	case p.Kind == obsKindProject:
		v := forkProjectView{Cost: []string{}, Href: []string{}, Machines: []string{}}
		for _, g := range p.Goals {
			v.Href = append(v.Href, p.Q("/goal", "g", g.Goal, "p", p.Project))
			v.Cost = append(v.Cost, p.UsageRead.Cost(g.USD))
			v.Machines = append(v.Machines, g.MachineList())
		}
		d[forkDerivedProject] = v
	}
	return d
}

// forkRowExtra is what work.html's task table takes from a row's methods and json:"-" links.
type forkRowExtra struct {
	Href            string   `json:"href"`
	GoalHref        string   `json:"goal_href"`
	InvestigateHref string   `json:"investigate_href"`
	HistoryHref     string   `json:"history_href"`
	StateLabel      string   `json:"state_label"`
	Tone            string   `json:"tone"`
	PRNum           string   `json:"pr_num"`
	Cost            forkCell `json:"cost"`
	Tokens          forkCell `json:"tokens"`
}

// forkCell is a table cell as work-task-table writes it: its text and the tone of its span ("" for none).
type forkCell struct {
	Text string `json:"text"`
	Tone string `json:"tone"`
}

// work-task-table's words for a cell without a value, and their spans' classes.
const (
	forkCellNone    = "none"
	forkCellPending = "pending"
	forkToneMuted   = "muted"
	forkToneWarn    = "warn"
)

// forkTableView is the task table's extras: rows by group and index, as in page's Groups[].Rows[].
type forkTableView struct {
	Pending bool             `json:"pending"` // the transcript read has not finished: cost and tokens wait
	Cols    int              `json:"cols"`
	Groups  [][]forkRowExtra `json:"groups"`
}

func forkTableDerived(t TasksTable) forkTableView {
	v := forkTableView{Pending: t.UsageRead.Pending(), Cols: t.Cols(), Groups: [][]forkRowExtra{}}
	for _, g := range t.Groups {
		rows := []forkRowExtra{}
		for _, r := range g.Rows {
			x := forkRowExtra{Href: r.Href, GoalHref: r.GoalHref, InvestigateHref: r.InvestigateHref, HistoryHref: r.HistoryHref,
				StateLabel: r.StateLabel(), Tone: r.Tone()}
			if r.PR != "" {
				x.PRNum = r.PRNum()
			}
			switch { // work-task-table's cost cell
			case v.Pending:
				x.Cost = forkCell{Text: t.UsageRead.Waiting()}
			case r.Sessions > 0 && (r.Costed || r.USD != 0):
				x.Cost = forkCell{Text: t.UsageRead.Cost(r.USD)}
			case r.Sessions > 0:
				x.Cost = forkCell{forkCellPending, forkToneWarn}
			default:
				x.Cost = forkCell{forkCellNone, forkToneMuted}
			}
			switch { // and its tokens cell
			case v.Pending:
				x.Tokens = forkCell{Text: t.UsageRead.Waiting()}
			case r.Tokens != 0:
				x.Tokens = forkCell{Text: t.UsageRead.Tokens(r.Tokens)}
			default:
				x.Tokens = forkCell{forkCellNone, forkToneMuted}
			}
			rows = append(rows, x)
		}
		v.Groups = append(v.Groups, rows)
	}
	return v
}

// forkGoalExtra is what the goal tables take from a GoalRow's methods and json:"-" fields.
type forkGoalExtra struct {
	Href       string `json:"href"`
	HasPrio    bool   `json:"has_prio"`
	Tagged     bool   `json:"tagged"`
	CostText   string `json:"cost_text"`
	StateLabel string `json:"state_label"`
	Tone       string `json:"tone"`
}

func forkGoalOf(g GoalRow) forkGoalExtra {
	return forkGoalExtra{Href: g.Href, HasPrio: g.HasPrio, Tagged: g.Tagged, CostText: g.CostText, StateLabel: g.StateLabel(), Tone: g.Tone()}
}

func forkGoalExtras(gs []GoalRow) []forkGoalExtra {
	out := []forkGoalExtra{}
	for _, g := range gs {
		out = append(out, forkGoalOf(g))
	}
	return out
}

type forkGoalsView struct {
	Open []forkGoalExtra `json:"open"`
	Done []forkGoalExtra `json:"done"`
}

type forkGoalView struct {
	forkGoalExtra
	HeadWord string `json:"head_word"`
	HeadTone string `json:"head_tone"`
	Cost     string `json:"cost"`
	Tokens   string `json:"tokens"`
}

// forkProjectView is the project page's goal links, cost cells and machine lists, by row.
type forkProjectView struct {
	Href     []string `json:"href"`
	Cost     []string `json:"cost"`
	Machines []string `json:"machines"`
}

// forkPreset is one date preset link of the date-range block.
type forkPreset struct {
	Label   string `json:"label"`
	Href    string `json:"href"`
	Current bool   `json:"current"`
}

// forkFiltersView is page.html's filters block (lines 75-92 and the date-range define), computed as the template does.
type forkFiltersView struct {
	Show        bool          `json:"show"`         // the block is drawn at all
	Open        bool          `json:"open"`         // drawn open (a range error)
	Summary     string        `json:"summary"`      // the count next to "Filters"
	On          bool          `json:"on"`           // a filter is set
	Action      string        `json:"action"`       // the form's action
	Hidden      []hiddenField `json:"hidden"`       // the hidden fields, in the template's order
	DateFilters bool          `json:"date_filters"` // the date-range block instead of the days select
	Ranges      []int         `json:"ranges"`
	Days        int           `json:"days"`
	Presets     []forkPreset  `json:"presets"`
	PresetDays  string        `json:"preset_days"` // the hidden days field of the date-range block ("" for none)
	From        string        `json:"from"`
	To          string        `json:"to"`
	RangeErr    string        `json:"range_err"`
	RangeNote   string        `json:"range_note"` // the line under the top bar ("" when the template draws none)
	Machines    []string      `json:"machines"`
	Harnesses   []string      `json:"harnesses"`
	Machine     string        `json:"machine"`
	Harness     string        `json:"harness"`
	Reset       string        `json:"reset"` // "" when Reset is not drawn
}

func forkFiltersDerived(p *obsPage) forkFiltersView {
	tasksAny := p.Kind == obsKindTasks && p.TasksPg != nil && p.TasksPg.Any
	switch {
	case p.HubOnly, tasksAny:
		return forkFiltersView{}
	}
	switch p.Kind {
	case obsKindBoard, obsKindHub, obsKindError, obsKindMachines, obsKindLimits, obsKindSettings, obsKindGoals:
		return forkFiltersView{}
	}
	v := forkFiltersView{Show: true, Open: p.RangeErr != "", On: p.F.Machine != "" || p.F.Harness != "" || p.RangeOn(),
		Action: p.Path(), DateFilters: p.DateFilters(), Ranges: p.Ranges(), Days: p.Days, PresetDays: p.PresetDays(),
		From: p.Range.From, To: p.Range.To, RangeErr: p.RangeErr, Machines: p.Machines, Harnesses: p.Harnesses,
		Machine: p.F.Machine, Harness: p.F.Harness, Hidden: forkFilterHidden(p)}
	if v.DateFilters {
		v.Summary = p.RangeText()
		for _, d := range v.Ranges {
			v.Presets = append(v.Presets, forkPreset{Label: fmt.Sprintf(forkPresetLabel, d), Href: p.PresetQ(d),
				Current: !p.Range.Custom() && p.RangeErr == "" && d == p.Days && v.PresetDays != ""})
		}
		if p.Path() == obsPathTasks {
			v.Presets = append(v.Presets, forkPreset{Label: forkAllActivity, Href: p.PresetQ(0)})
		}
		if p.RangeErr == "" && (p.Kind != obsKindTasks || p.TasksPg == nil || p.TasksPg.Any || p.TasksPg.Filtered) {
			v.RangeNote = p.RangeText() + "."
			if p.Kind == obsKindTasks {
				v.RangeNote += forkRangeNoteTask
			} else {
				v.RangeNote += forkRangeNote
			}
		}
	} else {
		v.Summary = fmt.Sprintf(forkDaysLabel, p.Days)
	}
	for _, s := range []string{p.F.Machine, p.F.Harness} {
		if s != "" {
			v.Summary += ", " + s
		}
	}
	if v.On {
		v.Reset = p.ResetQ()
	}
	return v
}

// forkFilterHidden is the form's hidden fields, in page.html's order.
func forkFilterHidden(p *obsPage) []hiddenField {
	var out []hiddenField
	add := func(ok bool, k, v string) {
		if ok {
			out = append(out, hiddenField{k, v})
		}
	}
	add(p.PFilter != "", "project", p.PFilter)
	add(p.Project != "", "p", p.Project)
	add(p.Kind == obsKindGoal, "g", p.Goal)
	if p.Kind == obsKindTask && p.Task != nil {
		add(true, "k", p.Task.Key)
	}
	if p.Kind == obsKindSession && p.Session != nil {
		add(true, "s", p.Session.ID)
	}
	if p.SpendPg != nil {
		add(true, "by", p.SpendPg.By)
	}
	add(p.Tab != "" && p.Tab != obsTabLook, "tab", p.Tab)
	add(p.Theme != "", "theme", p.Theme)
	out = append(out, p.RangeErrorKeep()...)
	for _, k := range p.Keep() {
		out = append(out, hiddenField{k.K, k.V})
	}
	return out
}
