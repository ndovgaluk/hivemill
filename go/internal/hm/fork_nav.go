package hm

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// The fork's sidebar lists (features F8 and U1 of the Python line, main:web/html.py _nav_goals and _nav_tasks): the
// active goals with progress and the tasks in work, each one click away; finished ones behind a "+". Built from
// upstream's Work data (obsServer.work), so the lists agree with the Goals and Tasks pages.
const (
	navNoPriority = 99

	navGoalActive    = "active"
	navGoalDone      = "done"
	navGoalBlocked   = "blocked"
	navGoalCancelled = "cancelled"
	navTaskMerged    = "merged"

	navMoreGoals    = "more active"
	navMoreTasks    = "more in work"
	navGoalProgress = "%d of %d tasks done"
	navTaskGoal     = "goal %s"
	navAriaSep      = ", "
)

// navAria is an entry's accessible name: its non-empty parts (a title another machine holds is empty here).
func navAria(parts ...string) string {
	var keep []string
	for _, x := range parts {
		if x != "" {
			keep = append(keep, x)
		}
	}
	return strings.Join(keep, navAriaSep)
}

// navInWork are the Tasks page's states of a started, open task (taskStates): the Python line's in_progress and
// in_review, which the Tasks page splits into waiting on you, working, review, CI and merge. Queued is not started.
var navInWork = map[string]bool{"waiting": true, "working": true, "review": true, "ci": true, "merge": true}

// forkNavItem is one entry: one link, with the words a screen reader reads.
type forkNavItem struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Status  string `json:"status"` // the goal's status or the task's table state
	Label   string `json:"label"`  // the state's word
	Tone    string `json:"tone"`
	Href    string `json:"href"`
	Aria    string `json:"aria"`
	Done    int    `json:"done,omitempty"`  // goals: merged tasks
	Total   int    `json:"total,omitempty"` // goals: all tasks
	Goal    string `json:"goal,omitempty"`  // tasks: the goal's id
	Current bool   `json:"current,omitempty"`
}

// forkNavGroup is one list: the shown entries, how many more there are and where they are, and the folded ones.
type forkNavGroup struct {
	Shown     []forkNavItem `json:"shown"`
	More      int           `json:"more"`
	MoreLabel string        `json:"more_label"`
	MoreHref  string        `json:"more_href"`
	Done      []forkNavItem `json:"done"`
	Stopped   []forkNavItem `json:"stopped,omitempty"`
}

type forkNavLists struct {
	Goals forkNavGroup `json:"goals"`
	Tasks forkNavGroup `json:"tasks"`
}

// forkPageExtras is what the console adds to every envelope from its own store: the sidebar lists and the Taskosaur
// links (derived.tsr).
type forkPageExtras struct {
	Lists   *forkNavLists
	Tsr     forkTsrView
	Control forkControlView   // derived.control (fork_control_post.go)
	Gate    *forkGateView     // derived.gate (fork_project_gate.go)
	Pool    *forkPoolView     // derived.pool (fork_pool.go)
	Story   *forkStoryRunView // derived.story_run (fork_flow_engine.go)
	Price   *forkPriceView    // derived.price (fork_price_writeback.go)
	Alerts  *forkNavAlerts    // nav.alerts (fork_alerts_view.go)
	Home    *forkHomeAlerts   // derived.alerts and derived.boss on Home (fork_alerts_view.go)
	Width   int               // nav.width and nav.theme (fork_settings_console.go)
	Theme   string
}

// forkNav is the console's extras for page p; forkPageRequest carries it to forkPageJSON (nil on the hub).
func (s *obsServer) forkNav(p *obsPage) forkPageExtras {
	w, theme := forkConsolePrefs(s.r.Store)
	return forkPageExtras{Width: w, Theme: theme, Lists: s.forkNavLists(p), Tsr: forkTsrDerived(s.r.Store), Control: s.r.forkControlDerived(), Gate: s.r.forkGateDerived(p), Pool: s.r.forkPoolDerived(p), Story: s.r.forkStoryRunDerived(p), Price: s.r.forkPriceDerived(p),
		Alerts: forkNavAlertsOf(s.r.Store), Home: s.r.forkHomeAlertsOf(p, time.Now())}
}

func (s *obsServer) forkNavLists(p *obsPage) *forkNavLists {
	if p.obs == nil {
		return nil
	}
	d := s.work(p.obs, p)
	goals := d.goalRows(p)
	rows := make([]GoalRow, 0, len(goals))
	for _, g := range goals {
		if projectMatches(p.PFilter, g.Project) {
			rows = append(rows, *g)
		}
	}
	var tasks []TaskRow
	for _, r := range d.rows {
		if projectMatches(p.PFilter, r.Project) {
			tasks = append(tasks, r)
		}
	}
	curGoal, curTask := "", ""
	if p.GoalPg != nil {
		curGoal = p.GoalPg.ID
	}
	if p.Task != nil {
		curTask = p.Task.Key
	}
	return forkNavBuild(rows, tasks, curGoal, curTask, p.Q("/goals"), p.Q("/tasks"))
}

func forkNavBuild(goals []GoalRow, tasks []TaskRow, curGoal, curTask, goalsHref, tasksHref string) *forkNavLists {
	gItem := func(g GoalRow) forkNavItem {
		return forkNavItem{ID: g.ID, Title: g.Title, Status: g.Status, Label: g.StateLabel(), Tone: g.Tone(), Href: g.Href,
			Done: g.Merged, Total: g.Total, Current: g.ID == curGoal,
			Aria: navAria(g.StateLabel(), g.ID, g.Title, fmt.Sprintf(navGoalProgress, g.Merged, g.Total))}
	}
	tItem := func(r TaskRow) forkNavItem {
		goal := ""
		if r.Goal != "" {
			goal = fmt.Sprintf(navTaskGoal, r.Goal)
		}
		aria := navAria(r.StateLabel(), r.Task, r.Title, goal)
		return forkNavItem{ID: r.Task, Title: r.Title, Status: r.State, Label: r.StateLabel(), Tone: r.Tone(), Href: r.Href,
			Goal: r.Goal, Current: r.Key != "" && r.Key == curTask, Aria: aria}
	}
	prio := func(g GoalRow) int {
		if !g.HasPrio {
			return navNoPriority
		}
		return g.Priority
	}
	var active, done, stopped []GoalRow
	for _, g := range goals {
		switch g.Status {
		case navGoalActive:
			active = append(active, g)
		case navGoalDone:
			done = append(done, g)
		case navGoalBlocked, navGoalCancelled:
			stopped = append(stopped, g)
		}
	}
	sort.SliceStable(active, func(i, j int) bool {
		if a, b := prio(active[i]), prio(active[j]); a != b {
			return a < b
		}
		return idNum(active[i].ID) < idNum(active[j].ID)
	})
	newest := func(xs []GoalRow) { // no close time is recorded: the goal's last activity stands for it
		sort.SliceStable(xs, func(i, j int) bool {
			if xs[i].Last != xs[j].Last {
				return xs[i].Last > xs[j].Last
			}
			return idNum(xs[i].ID) > idNum(xs[j].ID)
		})
	}
	newest(done)
	newest(stopped)
	var work, finished []TaskRow
	for _, r := range tasks {
		switch {
		case navInWork[r.State]:
			work = append(work, r)
		case r.State == navTaskMerged:
			finished = append(finished, r)
		}
	}
	byUpdated := func(xs []TaskRow) {
		sort.SliceStable(xs, func(i, j int) bool {
			if xs[i].Updated != xs[j].Updated {
				return xs[i].Updated > xs[j].Updated
			}
			return idNum(xs[i].Task) > idNum(xs[j].Task)
		})
	}
	byUpdated(work)
	byUpdated(finished)

	out := &forkNavLists{}
	out.Goals = forkNavGroup{MoreLabel: navMoreGoals, MoreHref: goalsHref}
	out.Goals.Shown, out.Goals.More = navCapped(len(active), func(i int) forkNavItem { return gItem(active[i]) })
	for _, g := range done[:min(len(done), biUI(biUINavDoneGoals))] {
		out.Goals.Done = append(out.Goals.Done, gItem(g))
	}
	for _, g := range stopped[:min(len(stopped), biUI(biUINavStoppedGoals))] {
		out.Goals.Stopped = append(out.Goals.Stopped, gItem(g))
	}
	out.Tasks = forkNavGroup{MoreLabel: navMoreTasks, MoreHref: tasksHref}
	out.Tasks.Shown, out.Tasks.More = navCapped(len(work), func(i int) forkNavItem { return tItem(work[i]) })
	for _, r := range finished[:min(len(finished), biUI(biUINavDoneTasks))] {
		out.Tasks.Done = append(out.Tasks.Done, tItem(r))
	}
	return out
}

// navCapped is the first NavShown entries plus the current one when it is further down, and how many are left out.
func navCapped(n int, item func(int) forkNavItem) ([]forkNavItem, int) {
	var shown []forkNavItem
	for i := 0; i < n; i++ {
		if it := item(i); i < biUI(biUINavShown) || it.Current {
			shown = append(shown, it)
		}
	}
	return shown, n - len(shown)
}
