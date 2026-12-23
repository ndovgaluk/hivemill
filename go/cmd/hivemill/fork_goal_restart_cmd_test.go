package main

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

const (
	forkRestartTitle = "zz-test restart goal"
	forkTaskDoneSt   = "done"
	forkTaskTodoSt   = "todo"
)

// TestForkGoalRestartCmd: `hivemill goal restart` through Main. With a merged (done) task it exits 3 and changes
// nothing (must reject); without one the goal is cancelled and G-002 is filed with the same title (must accept).
func TestForkGoalRestartCmd(t *testing.T) {
	c, home := standalone(t)
	c.ok("project", "add", "www", "--repo", "zz-test/www", "--path", t.TempDir())
	c.ok("goal", "new", "--project", "www", "--title", forkRestartTitle)
	c.ok("task", "add", "--goal", forkTestGoalID, "--title", "zz-test t", "--spec", "s", "--acceptance", "1. a - cmd:true => exit 0")
	db, err := sql.Open("sqlite", filepath.Join(home, "db", "factory.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	setTask := func(status string) {
		t.Helper()
		if _, err := db.Exec("UPDATE tasks SET status=?", status); err != nil {
			t.Fatal(err)
		}
	}
	goalStatus := func(id string) string {
		t.Helper()
		var st string
		if err := db.QueryRow("SELECT status FROM goals WHERE id=?", id).Scan(&st); err != nil {
			t.Fatal(err)
		}
		return st
	}
	setTask(forkTaskDoneSt)
	if code, out, errs := c.run("", "goal", forkGoalReset, forkTestGoalID); code != 3 || !strings.Contains(errs, "merged work") {
		t.Fatalf("restart with merged work: exit %d\n%s%s", code, out, errs)
	}
	var n int
	if err := db.QueryRow("SELECT count(*) FROM goals").Scan(&n); err != nil || n != 1 || goalStatus(forkTestGoalID) != forkStatusActive {
		t.Fatalf("a refused restart changed the goals: %d goal(s), %v", n, err)
	}
	setTask(forkTaskTodoSt)
	if out := c.ok("goal", forkGoalReset, forkTestGoalID); !strings.Contains(out, "restarted as G-002") {
		t.Fatalf("restart: %s", out)
	}
	var title string
	if err := db.QueryRow("SELECT title FROM goals WHERE id='G-002'").Scan(&title); err != nil || title != forkRestartTitle {
		t.Fatalf("new goal title %q %v", title, err)
	}
	if st := goalStatus(forkTestGoalID); st != "cancelled" {
		t.Fatalf("old goal is %s", st)
	}
	t.Setenv(forkEnvAgent, forkRolePlanner)
	if code, _, _ := c.run("", "goal", forkGoalReset, "G-002"); code != 3 {
		t.Fatalf("planner restart: exit %d, want 3", code)
	}
}
