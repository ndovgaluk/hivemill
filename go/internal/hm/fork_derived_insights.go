package hm

import (
	"fmt"
	"html/template"
	"math"
	"regexp"
	"strconv"
)

// derived values of the insights pages (flow.html, quality.html, spend.html, changelog.html): the links, sentences and
// json:"-" fields those templates take from page methods and helpers, and each chart's drawn data, so React draws the
// days, ticks and peak label barChart draws.
const (
	obsKindFlow           = "flow"
	obsKindQuality        = "quality"
	obsKindSpend          = "spend"
	obsKindChangelog      = "changelog"
	forkDerivedFlow       = "flow"
	forkDerivedQuality    = "quality"
	forkDerivedSpend      = "spend"
	forkDerivedChangelog  = "changelog"
	forkFlowStatus        = "status"
	forkFlowStuck         = "stuck"
	forkFlowLong          = "long"
	forkFlowHeld          = "held"
	forkSortKey           = "sort"
	forkDirKey            = "dir"
	forkSortTotal         = "total"
	forkDirDesc           = "desc"
	forkDaysKey           = "days"
	forkGoalKey           = "goal"
	forkGroupKey          = "group"
	forkLimitKey          = "limit"
	forkByKey             = "by"
	forkByDate            = "date"
	forkByGoal            = "goal"
	forkProjectsAnchor    = "#q-projects"
	forkChartFull         = 760.0 // barChart's width, margins and character width: the same days get a date label
	forkChartChar         = 7.0
	forkChartSlotMax      = 44.0
	forkChartLabelPx      = 56.0
	forkChartYearDays     = 366
	forkChartDayLayout    = "2 Jan"
	forkChartYearLayout   = "Jan 2006"
	forkChartTipLayout    = "2 Jan 2006"
	forkChartMerged       = "merged PRs"
	forkChartMergedTip    = " merged"
	forkChartCost         = "USD per day"
	forkChartCostTip      = "%s (task %s, judge %s, planner %s)"
	forkChartWeeks        = "rejections per week"
	forkChartWeeksTip     = "week starting %s, %s"
	forkChartMergeWord    = "merge"
	forkChartCostWord     = "cost"
	forkChartTokensWord   = "tokens"
	forkChangelogSparkFmt = "Merged PRs per day, last %d days, %s"
	forkChangelogSparkCus = "Merged PRs per day, %s to %s UTC, %s"
)

// forkGaugePct reads the share qualityGauge drew from its accessible name.
// shortcut: parses upstream's SVG label, because the share it drew is not on the page model; switch to a field if upstream adds one.
var forkGaugePct = regexp.MustCompile(`aria-label="Merged without judge rejection (\d+)%"`)

// forkChartDay is one drawn day: its values in series order, the hover text and the date label under it ("" when none).
type forkChartDay struct {
	Day   string    `json:"day"`
	Vals  []float64 `json:"vals"`
	Tip   string    `json:"tip"`
	Label string    `json:"label"`
}

type forkChartTick struct {
	V     float64 `json:"v"`
	Label string  `json:"label"`
}

// forkChart is barChart's drawn data: the days after the skipped leading ones, the y ticks up to Top, and the peak.
type forkChart struct {
	Name      string          `json:"name"`
	Days      []forkChartDay  `json:"days"`
	Ticks     []forkChartTick `json:"ticks"`
	Top       float64         `json:"top"`
	Peak      int             `json:"peak"` // index into Days
	PeakLabel string          `json:"peak_label"`
	Skip      int             `json:"skip"`
	Note      string          `json:"note"`
}

// forkChartOf mirrors barChart's numbers (obs_chart.go) for the same bars and spec; nil when barChart draws no chart.
func forkChartOf(bars []chartBar, c chartSpec, what string) *forkChart {
	sums := make([]float64, len(bars))
	first, peak := -1, 0
	for i, b := range bars {
		for _, v := range b.Vals {
			sums[i] += math.Max(v, 0)
		}
		if sums[i] > 0 && first < 0 {
			first = i
		}
		if sums[i] > sums[peak] || c.Whole && sums[i] == sums[peak] {
			peak = i
		}
	}
	if first < 0 {
		return nil
	}
	days := make([]string, len(bars))
	for i, b := range bars {
		days[i] = b.Day
	}
	skip := max(0, min(first, len(bars)-biUI(biUIChartMinDays)))
	bars, sums, peak = bars[skip:], sums[skip:], peak-skip
	n := len(bars)
	step := tickStep(sums[peak], c.Whole)
	top := math.Ceil(sums[peak]/step-1e-9) * step
	ch := &forkChart{Name: c.Name, Top: top, Peak: peak, PeakLabel: c.Peak(sums[peak]), Skip: skip, Note: chartNote(days, skip, what)}
	wide := 0
	for v := 0.0; v <= top+step/2; v += step {
		ch.Ticks = append(ch.Ticks, forkChartTick{V: v, Label: c.Tick(v, step, top)})
		wide = max(wide, len(ch.Ticks[len(ch.Ticks)-1].Label))
	}
	ml := 10 + forkChartChar*float64(wide)
	slot := math.Min((forkChartFull-ml-24)/float64(n), forkChartSlotMax)
	every := int(math.Ceil(forkChartLabelPx / slot))
	layout := forkChartDayLayout
	if n > forkChartYearDays {
		layout = forkChartYearLayout
	}
	for i, b := range bars {
		d := forkChartDay{Day: b.Day, Vals: b.Vals, Tip: dayText(b.Day, forkChartTipLayout) + ": " + c.Tip(b)}
		if (n-1-i)%every == 0 {
			d.Label = dayText(b.Day, layout)
		}
		ch.Days = append(ch.Days, d)
	}
	return ch
}

// forkAgo is the "ago" template helper against the page's clock instead of the real one, so a saved envelope compares.
func forkAgo(p *obsPage, ts string) string {
	t := parseTS(ts)
	if t.IsZero() || p.AsOf.Before(t) {
		return "0s"
	}
	return dur(int64(p.AsOf.Sub(t).Seconds()))
}

func forkCount(v float64) string { return commas(int64(v)) }

var forkCountSpec = chartSpec{Whole: true, Peak: forkCount, Tick: func(v, _, _ float64) string { return forkCount(v) }}

// forkTaskLinks is a task row's two links.
type forkTaskLinks struct {
	Href            string `json:"href"`
	InvestigateHref string `json:"investigate_href"`
}

func forkTaskLinksOf(p *obsPage, key string) forkTaskLinks {
	return forkTaskLinks{Href: p.Q("/task", "k", key), InvestigateHref: p.InvestigateTaskQ(key)}
}

// forkLocalLinks links a waste finding's subject only when it names a task of this factory (LocalTaskKey).
func forkLocalLinks(p *obsPage, subject string) forkTaskLinks {
	if k := p.LocalTaskKey(subject); k != "" {
		return forkTaskLinksOf(p, k)
	}
	return forkTaskLinks{}
}

type forkRangeView struct {
	Period string `json:"period"`
	Text   string `json:"text"`
	Custom bool   `json:"custom"`
	To     string `json:"to"`
	Wider  int    `json:"wider"` // the next longer range in days, for the empty states; 0 with none
}

func forkRangeOf(p *obsPage, wider int) forkRangeView {
	return forkRangeView{Period: p.RangePeriod(), Text: p.RangeText(), Custom: p.Range.Custom(), To: p.Range.To, Wider: wider}
}

// forkWiderHref is the link of an empty state to the next longer range; "" when there is none.
func forkWiderHref(p *obsPage, path string, wider int, kv ...string) string {
	if wider == 0 {
		return ""
	}
	return p.Q(path, append(kv, forkDaysKey, strconv.Itoa(wider))...)
}

type forkHistoryView struct {
	*flowHistory
	Rows       []forkTaskLinks         `json:"rows"`
	Cols       []QualitySortCol        `json:"cols"`
	Fields     []struct{ K, V string } `json:"fields"`
	Stages     []string                `json:"stages"` // the current-stage filter's options
	ResetHref  string                  `json:"reset_href"`
	WiderHref  string                  `json:"wider_href"`
	Exceptions bool                    `json:"exceptions"` // stuck or long: current exceptions, whatever the range
}

type forkFlowView struct {
	Range        forkRangeView    `json:"range"`
	Timing       bool             `json:"timing"`
	ToggleHref   string           `json:"toggle_href"`
	Stuck        []forkTaskLinks  `json:"stuck"` // CompactStuck
	StuckShown   int              `json:"stuck_shown"`
	StuckAllHref string           `json:"stuck_all_href"`
	Long         []forkTaskLinks  `json:"long"` // CompactLong
	LongShown    int              `json:"long_shown"`
	LongAllHref  string           `json:"long_all_href"`
	StageTotals  []flowStageTotal `json:"stage_totals"`
	BoardHref    string           `json:"board_href"`
	WiderHref    string           `json:"wider_href"`
	Peak         DayCount         `json:"peak"`
	Chart        *forkChart       `json:"chart"`
	History      *forkHistoryView `json:"history"`
}

func forkFlowDerived(p *obsPage) forkFlowView {
	f := p.FlowPg
	v := forkFlowView{Range: forkRangeOf(p, f.Wider), Timing: p.FlowTiming(), ToggleHref: p.FlowQ(), Stuck: []forkTaskLinks{}, Long: []forkTaskLinks{},
		StuckAllHref: p.FlowQ(forkFlowStatus, forkFlowStuck, forkSortKey, forkSortTotal, forkDirKey, forkDirDesc),
		LongAllHref:  p.FlowQ(forkFlowStatus, forkFlowLong), StageTotals: f.StageTotals(), BoardHref: p.Q("/board"),
		WiderHref: forkWiderHref(p, "/flow", f.Wider), Peak: f.Peak}
	if v.Timing {
		v.ToggleHref = p.Q("/flow")
	}
	for _, t := range f.CompactStuck() {
		v.Stuck = append(v.Stuck, forkTaskLinksOf(p, t.Key))
	}
	for _, t := range f.CompactLong() {
		v.Long = append(v.Long, forkTaskLinksOf(p, t.Key))
	}
	v.StuckShown, v.LongShown = len(v.Stuck), len(v.Long)
	var bars []chartBar
	for _, d := range f.MergedByDay {
		bars = append(bars, chartBar{Day: d.Day, Vals: []float64{float64(d.N)}})
	}
	spec := forkCountSpec
	spec.Name, spec.Tip = forkChartMerged, func(b chartBar) string { return forkCount(b.Vals[0]) + forkChartMergedTip }
	v.Chart = forkChartOf(bars, spec, forkChartMergeWord)
	if v.Timing {
		h := p.FlowHistory()
		hv := &forkHistoryView{flowHistory: h, Rows: []forkTaskLinks{}, Cols: p.FlowCols(h), Fields: p.FlowFilterFields(h),
			Stages: append(append([]string{}, f.Stages...), forkFlowHeld), ResetHref: p.Q("/flow", forkBoardView, flowViewTiming),
			WiderHref: forkWiderHref(p, "/flow", f.Wider, forkBoardView, flowViewTiming), Exceptions: h.Status == forkFlowStuck || h.Status == forkFlowLong}
		for _, t := range h.Tasks {
			hv.Rows = append(hv.Rows, forkTaskLinksOf(p, t.Key))
		}
		v.History = hv
	}
	return v
}

const flowViewTiming = "timing"

type forkBounceView struct {
	forkTaskLinks
	LastAge string   `json:"last_age"`
	Waste   []string `json:"waste"` // each finding's kind in words
}

type forkChurnView struct {
	forkTaskLinks
	Kind  string `json:"kind"`
	Since string `json:"since"`
}

type forkQualityView struct {
	Range       forkRangeView    `json:"range"`
	NoPrev      bool             `json:"no_prev"`
	GaugePct    *int             `json:"gauge_pct"` // the first tile's gauge; nil without one
	Bouncing    []forkBounceView `json:"bouncing"`
	Chart       *forkChart       `json:"chart"`
	WeekPeak    DayCount         `json:"week_peak"`
	WeekTotal   int              `json:"week_total"`
	Cols        []QualitySortCol `json:"cols"`
	ProjectHref []string         `json:"project_href"`
	Churn       []forkChurnView  `json:"churn"`
	WasteAge    string           `json:"waste_age"`
	WasteStale  bool             `json:"waste_stale"`
	BoardHref   string           `json:"board_href"`
	SpendHref   string           `json:"spend_href"`
	WiderHref   string           `json:"wider_href"`
}

func forkQualityDerived(p *obsPage) forkQualityView {
	q := p.QualityPg
	v := forkQualityView{Range: forkRangeOf(p, q.Wider), NoPrev: q.NoPrev, Bouncing: []forkBounceView{}, WeekPeak: q.WeekPeak, WeekTotal: q.WeekTotal,
		Cols: p.QualityCols(), ProjectHref: []string{}, Churn: []forkChurnView{}, WasteAge: q.WasteAge, WasteStale: q.WasteStale,
		BoardHref: p.Q("/board"), SpendHref: p.Q("/spend"), WiderHref: forkWiderHref(p, "/quality", q.Wider)}
	if len(q.Tiles) > 0 {
		if m := forkGaugePct.FindStringSubmatch(string(q.Tiles[0].Gauge)); m != nil {
			n, _ := strconv.Atoi(m[1])
			v.GaugePct = &n
		}
	}
	for _, b := range q.Bouncing {
		bv := forkBounceView{forkTaskLinks: forkTaskLinksOf(p, b.Key), LastAge: forkAgo(p, b.Last), Waste: []string{}}
		for _, w := range b.Waste {
			bv.Waste = append(bv.Waste, wasteKindName(w.Kind))
		}
		v.Bouncing = append(v.Bouncing, bv)
	}
	var bars []chartBar
	for _, w := range q.Weeks {
		bars = append(bars, chartBar{Day: w.Day, Vals: []float64{float64(w.N)}})
	}
	spec := forkCountSpec
	spec.Name, spec.Tip = forkChartWeeks, func(b chartBar) string {
		return fmt.Sprintf(forkChartWeeksTip, dayText(b.Day, forkChartDayLayout), plural(int(b.Vals[0]), "rejection", "rejections"))
	}
	v.Chart = forkChartOf(bars, spec, "")
	if v.Chart != nil {
		v.Chart.Note = "" // the weekly chart has no note on the page
	}
	for _, pr := range q.Projects {
		v.ProjectHref = append(v.ProjectHref, p.Q("/project", "p", pr.Project))
	}
	for _, c := range q.Churn {
		v.Churn = append(v.Churn, forkChurnView{forkTaskLinks: forkLocalLinks(p, c.Subject), Kind: wasteKindName(c.Kind), Since: c.Since})
	}
	return v
}

type forkSpendGroupView struct {
	By      string `json:"by"`
	Label   string `json:"label"`
	Href    string `json:"href"`
	Current bool   `json:"current"`
}

type forkSpendRowView struct {
	Href            string `json:"href"`
	InvestigateHref string `json:"investigate_href"`
	Tokens          int64  `json:"tokens"`
	Share           string `json:"share"`
}

type forkWasteView struct {
	forkTaskLinks
	Kind string `json:"kind"`
}

type forkPollTopView struct {
	TaskHref    string `json:"task_href"`
	SessionHref string `json:"session_href"`
}

type forkSpendView struct {
	Range         forkRangeView        `json:"range"`
	Pending       bool                 `json:"pending"` // UsageRead.Pending: the totals are still calculating
	Failed        bool                 `json:"failed"`
	Takeaway      string               `json:"takeaway"`
	Key           []SpendKey           `json:"key"`
	Chart         *forkChart           `json:"chart"`
	TokenTakeaway string               `json:"token_takeaway"`
	TokenKey      []SpendTokKey        `json:"token_key"`
	TokenChart    *forkChart           `json:"token_chart"`
	CacheShare    string               `json:"cache_share"`
	GroupLabel    string               `json:"group_label"`
	Groups        []forkSpendGroupView `json:"groups"`
	PerMerged     bool                 `json:"per_merged"`
	Rows          []forkSpendRowView   `json:"rows"`
	DayTokens     []int64              `json:"day_tokens"`
	DayUSD        []float64            `json:"day_usd"`
	Waste         []forkWasteView      `json:"waste"`
	PollTop       [][]forkPollTopView  `json:"poll_top"` // per tool, per session to inspect
	PollingHow    string               `json:"polling_how"`
	EstimateScope string               `json:"estimate_scope"`
	TodayCost     string               `json:"today_cost"`
	LimitsHref    string               `json:"limits_href"`
	WiderHref     string               `json:"wider_href"`
	TickX         [][]string           `json:"tick_x"` // per meter (5-hour, week, cap), per tick
	WasteEnd      string               `json:"waste_window_end"`
}

func forkSpendDerived(p *obsPage) forkSpendView {
	s := p.SpendPg
	v := forkSpendView{Range: forkRangeOf(p, s.Wider), Pending: p.UsageRead.Pending(), Failed: p.UsageRead.Failed, Takeaway: s.Takeaway(), Key: s.Key(),
		TokenTakeaway: s.TokenTakeaway(), TokenKey: s.TokenKey(), CacheShare: s.CacheShare(), GroupLabel: s.GroupLabel(s.By),
		PerMerged: s.PerMergedApplies(), Rows: []forkSpendRowView{}, DayTokens: []int64{}, DayUSD: []float64{}, Waste: []forkWasteView{},
		PollTop: [][]forkPollTopView{}, PollingHow: s.PollingHowText(), EstimateScope: p.SpendEstimateScope(),
		LimitsHref: p.Q("/limits"), WiderHref: forkWiderHref(p, "/spend", s.Wider), TickX: [][]string{}}
	for _, by := range SpendGroups {
		v.Groups = append(v.Groups, forkSpendGroupView{By: by, Label: s.GroupLabel(by), Href: p.Q(p.Path(), forkByKey, by), Current: by == s.By})
	}
	for _, r := range s.Rows {
		rv := forkSpendRowView{Tokens: r.RowTokens(), Share: s.Share(r)}
		switch {
		case r.TaskKey != "":
			rv.Href, rv.InvestigateHref = p.Q("/task", "k", r.TaskKey), p.InvestigateTaskQ(r.TaskKey)
		case r.GoalID != "":
			rv.Href = p.Q("/goal", "g", r.GoalID, "p", r.Project)
		}
		v.Rows = append(v.Rows, rv)
	}
	var bars, toks []chartBar
	for _, d := range s.Daily {
		v.DayTokens, v.DayUSD = append(v.DayTokens, d.DayTokens()), append(v.DayUSD, d.DayUSD())
		bars = append(bars, chartBar{Day: d.Day, Vals: []float64{d.Task, d.Judge, d.Planner}})
		toks = append(toks, chartBar{Day: d.Day, Vals: []float64{float64(d.CacheRead), float64(d.CacheWrite), float64(d.Input + d.Output)}})
	}
	v.Chart = forkChartOf(bars, chartSpec{Name: forkChartCost, Tick: usdTick, Peak: usdShort, Tip: func(b chartBar) string {
		return fmt.Sprintf(forkChartCostTip, usd(b.Vals[0]+b.Vals[1]+b.Vals[2]), usd(b.Vals[0]), usd(b.Vals[1]), usd(b.Vals[2]))
	}}, forkChartCostWord)
	v.TokenChart = forkChartOf(toks, tokenChartSpec, forkChartTokensWord)
	if w := s.Waste; w != nil {
		v.WasteEnd = w.WindowEnd
		for _, f := range w.Findings {
			v.Waste = append(v.Waste, forkWasteView{forkTaskLinks: forkLocalLinks(p, f.Subject), Kind: f.KindText()})
		}
	}
	if s.Polling != nil {
		for _, t := range s.Polling.Tools {
			row := []forkPollTopView{}
			for _, x := range t.Top {
				row = append(row, forkPollTopView{TaskHref: forkLocalLinks(p, x.Task).InvestigateHref, SessionHref: p.SpendSessionQ(x.Session)})
			}
			v.PollTop = append(v.PollTop, row)
		}
	}
	if l := s.Limits; l != nil {
		v.TodayCost = p.UsageRead.Cost(l.TodayUSD)
		for _, m := range []SpendMeter{l.FiveHour, l.Week, l.Cap} {
			xs := []string{}
			for _, t := range m.Ticks {
				xs = append(xs, t.TickX(m))
			}
			v.TickX = append(v.TickX, xs)
		}
	}
	return v
}

type forkEntryView struct {
	forkTaskLinks
	When     string `json:"when"` // Clock by date, When by goal
	Foreign  bool   `json:"foreign"`
	GoalHref string `json:"goal_href"`
	PRHref   string `json:"pr_href"`
	PRN      string `json:"pr_n"`
	Cost     string `json:"cost"`
}

type forkGoalChipView struct {
	Href    string `json:"href"`
	Current bool   `json:"current"`
}

type forkChangelogView struct {
	Range      forkRangeView      `json:"range"`
	Trend      string             `json:"trend"`
	PeakDay    DayCount           `json:"peak_day"`
	PeakLabel  string             `json:"peak_label"` // the busiest day as "2 Jan"
	SparkLabel string             `json:"spark_label"`
	Cost       string             `json:"cost"`
	PerPR      string             `json:"per_pr"`
	BadGoal    string             `json:"bad_goal"`
	ByDate     forkGoalChipView   `json:"by_date"`
	ByGoal     forkGoalChipView   `json:"by_goal"`
	AllGoals   forkGoalChipView   `json:"all_goals"`
	Goals      []forkGoalChipView `json:"goals"`
	GoalHref   string             `json:"goal_href"` // the filtered goal's page
	GroupCost  []string           `json:"group_cost"`
	Entries    [][]forkEntryView  `json:"entries"` // per group
	MoreHref   string             `json:"more_href"`
	MoreN      int                `json:"more_n"`
	WiderHref  string             `json:"wider_href"`
}

func forkChangelogDerived(p *obsPage) forkChangelogView {
	c := p.ChangesPg
	group := obsFuncs["clGroupQ"].(func(string) string)(c.By)
	v := forkChangelogView{Range: forkRangeOf(p, c.Wider), Trend: c.Trend, PeakDay: c.PeakDay, PeakLabel: dayText(c.PeakDay.Day, forkChartDayLayout),
		SparkLabel: fmt.Sprintf(forkChangelogSparkFmt, c.Days, c.Trend), Cost: p.UsageRead.Cost(c.USD), BadGoal: c.BadGoal,
		ByDate:   forkGoalChipView{Href: p.InsQ("/changelog", forkGoalKey, c.Goal), Current: c.By == forkByDate},
		ByGoal:   forkGoalChipView{Href: p.InsQ("/changelog", forkGoalKey, c.Goal, forkGroupKey, forkByGoal), Current: c.By == forkByGoal},
		AllGoals: forkGoalChipView{Href: p.InsQ("/changelog", forkGroupKey, group), Current: c.Goal == ""},
		Goals:    []forkGoalChipView{}, GroupCost: []string{}, Entries: [][]forkEntryView{}, MoreN: c.MoreN(),
		WiderHref: forkWiderHref(p, "/changelog", c.Wider)}
	if p.Range.Custom() && len(c.PerDay) > 0 {
		v.SparkLabel = fmt.Sprintf(forkChangelogSparkCus, c.PerDay[0].Day, c.PerDay[len(c.PerDay)-1].Day, c.Trend)
	}
	if c.Total > 0 {
		v.PerPR = p.UsageRead.Cost(obsFuncs["clPerPR"].(func(float64, int) float64)(c.USD, c.Total))
	}
	if c.Goal != "" {
		v.GoalHref = p.Q("/goal", "g", c.Goal)
	}
	for _, g := range c.Goals {
		v.Goals = append(v.Goals, forkGoalChipView{Href: p.InsQ("/changelog", forkGoalKey, g.ID, forkGroupKey, group), Current: g.ID == c.Goal})
	}
	for _, g := range c.Groups {
		v.GroupCost = append(v.GroupCost, p.UsageRead.Cost(g.USD))
		rows := []forkEntryView{}
		for _, e := range g.Entries {
			ev := forkEntryView{forkTaskLinks: forkTaskLinksOf(p, e.Key), When: e.Clock, Foreign: e.Foreign, Cost: p.UsageRead.Cost(e.USD)}
			if c.By != forkByDate {
				ev.When = e.When
			}
			if e.Goal != "" {
				ev.GoalHref = p.InsQ("/changelog", forkGoalKey, e.Goal)
			}
			if u := obsFuncs["safeURL"].(func(string) template.URL)(e.PR); u != "" {
				ev.PRHref, ev.PRN = string(u), obsFuncs["prNum"].(func(string) string)(e.PR)
			}
			rows = append(rows, ev)
		}
		v.Entries = append(v.Entries, rows)
	}
	if c.More > 0 {
		v.MoreHref = p.InsQ("/changelog", forkGoalKey, c.Goal, forkGroupKey, group, forkLimitKey, c.NextLimit())
	}
	return v
}
