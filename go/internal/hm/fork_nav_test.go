package hm

import (
	"fmt"
	"testing"
)

func navIDs(xs []forkNavItem) []string {
	out := []string{}
	for _, x := range xs {
		out = append(out, x.ID)
	}
	return out
}

func navEq(t *testing.T, what string, got []forkNavItem, want ...string) {
	t.Helper()
	if g := fmt.Sprint(navIDs(got)); g != fmt.Sprint(append([]string{}, want...)) {
		t.Errorf("%s: %s, want %v", what, g, want)
	}
}

func TestForkNavLists(t *testing.T) {
	const (
		goalsHref = "/goals?p=www"
		tasksHref = "/tasks?p=www"
		tsOld     = "2026-01-01T10:00:00Z"
		tsMid     = "2026-01-01T11:00:00Z"
		tsNew     = "2026-01-01T12:00:00Z"
	)
	var goals []GoalRow
	// seven active goals: G-1..G-6 with priority 7-n, G-7 without one (sorts last)
	for i := 1; i <= 7; i++ {
		g := GoalRow{ID: fmt.Sprintf("G-%d", i), Title: fmt.Sprintf("goal %d", i), Status: navGoalActive, Total: 4, Merged: 1,
			Href: fmt.Sprintf("/goal?g=G-%d", i)}
		if i < 7 {
			g.Priority, g.HasPrio = 7-i, true
		}
		goals = append(goals, g)
	}
	for i, last := range []string{tsOld, tsNew, tsMid, tsOld, tsOld, tsOld} { // six done goals
		goals = append(goals, GoalRow{ID: fmt.Sprintf("G-%d", 20+i), Status: navGoalDone, Last: last, Done: true})
	}
	for i := 0; i < 4; i++ {
		goals = append(goals, GoalRow{ID: fmt.Sprintf("G-%d", 30+i), Status: navGoalBlocked, Last: tsOld})
	}
	goals = append(goals, GoalRow{ID: "G-40", Status: navGoalCancelled, Last: tsNew}, GoalRow{ID: "G-41", Status: "proposed"})
	tasks := []TaskRow{
		{Task: "T-1", Key: "a/T-1", State: "working", Updated: tsOld, Goal: "G-1", Href: "/task?k=a%2FT-1"},
		{Task: "T-2", Key: "a/T-2", State: "review", Updated: tsNew},
		{Task: "T-3", Key: "a/T-3", State: "ci", Updated: tsMid},
		{Task: "T-4", Key: "a/T-4", State: "merge", Updated: tsOld},
		{Task: "T-5", Key: "a/T-5", State: "working", Updated: tsOld},
		{Task: "T-6", Key: "a/T-6", State: "working", Updated: tsOld},
		{Task: "T-7", Key: "a/T-7", State: "waiting", Updated: tsNew},
		{Task: "T-8", State: "queued"},
		{Task: "T-9", Key: "a/T-9", State: "failed", Updated: tsNew},
		{Task: "T-10", Key: "a/T-10", State: navTaskMerged, Updated: tsOld},
		{Task: "T-11", Key: "a/T-11", State: navTaskMerged, Updated: tsNew},
		{Task: "T-12", Key: "a/T-12", State: navTaskMerged, Updated: tsMid},
		{Task: "T-13", Key: "a/T-13", State: navTaskMerged, Updated: tsOld},
	}

	n := forkNavBuild(goals, tasks, "", "", goalsHref, tasksHref)
	navEq(t, "active goals by priority, unset last, first five", n.Goals.Shown, "G-6", "G-5", "G-4", "G-3", "G-2")
	if n.Goals.More != 2 || n.Goals.MoreHref != goalsHref || n.Goals.MoreLabel != navMoreGoals {
		t.Errorf("goals more: %d %q %q", n.Goals.More, n.Goals.MoreHref, n.Goals.MoreLabel)
	}
	navEq(t, "done goals, last activity first, five", n.Goals.Done, "G-21", "G-22", "G-25", "G-24", "G-23")
	navEq(t, "stopped goals, three", n.Goals.Stopped, "G-40", "G-33", "G-32")
	navEq(t, "tasks in work (waiting on you too), updated last first, five", n.Tasks.Shown, "T-7", "T-2", "T-3", "T-6", "T-5")
	if n.Tasks.More != 2 || n.Tasks.MoreHref != tasksHref || n.Tasks.MoreLabel != navMoreTasks {
		t.Errorf("tasks more: %d %q %q", n.Tasks.More, n.Tasks.MoreHref, n.Tasks.MoreLabel)
	}
	navEq(t, "merged tasks, three", n.Tasks.Done, "T-11", "T-12", "T-13")

	// the current goal and task further down are listed too, marked current
	n = forkNavBuild(goals, tasks, "G-7", "a/T-1", goalsHref, tasksHref)
	navEq(t, "current goal kept", n.Goals.Shown, "G-6", "G-5", "G-4", "G-3", "G-2", "G-7")
	navEq(t, "current task kept", n.Tasks.Shown, "T-7", "T-2", "T-3", "T-6", "T-5", "T-1")
	if n.Goals.More != 1 || n.Tasks.More != 1 || !n.Goals.Shown[5].Current || !n.Tasks.Shown[5].Current || n.Tasks.Shown[0].Current {
		t.Errorf("current: goals more %d, tasks more %d, %+v", n.Goals.More, n.Tasks.More, n.Tasks.Shown)
	}
	g, tk := n.Goals.Shown[0], n.Tasks.Shown[5]
	if want := "Active, G-6, goal 6, 1 of 4 tasks done"; g.Aria != want || g.Label != "Active" || g.Href != "/goal?g=G-6" {
		t.Errorf("goal entry: %+v", g)
	}
	if want := "Working, T-1, goal G-1"; tk.Aria != want || tk.Href != "/task?k=a%2FT-1" || tk.Goal != "G-1" {
		t.Errorf("task entry: %+v", tk)
	}

	// nothing: empty groups, no panic
	n = forkNavBuild(nil, nil, "", "", goalsHref, tasksHref)
	if len(n.Goals.Shown)+len(n.Goals.Done)+len(n.Tasks.Shown)+len(n.Tasks.Done) != 0 || n.Goals.More != 0 {
		t.Errorf("empty: %+v", n)
	}
}
