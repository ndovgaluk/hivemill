package main

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

const (
	forkTestGoalID   = "G-001"
	forkRoleBoss     = "boss"
	forkRolePlanner  = "planner"
	forkRoleDirector = "director"
	forkEnvAgent     = "FACTORY_AGENT"
	forkCmdStatus    = "status"
	forkStatusActive = "active"
	forkWordsFlag    = "--owner-words"
	forkBossWords    = "please pause G-001 now"
	forkHeldRefusal  = "is paused: `hivemill goal resume G-001`"
)

// TestForkGoalControlRoles: the goal controls through Main, by role; a paused goal is not set active by goal status,
// whoever asks (fork_holds.go seam in SetGoalStatus, the planner and boss seams in fork_goal_cmd.go).
func TestForkGoalControlRoles(t *testing.T) {
	c, home := standalone(t)
	c.ok("project", "add", "www", "--repo", "zz-test/www", "--path", t.TempDir())
	c.ok("goal", "new", "--project", "www", "--title", "zz-test goal")
	db, err := sql.Open("sqlite", filepath.Join(home, "db", "factory.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, role := range []string{forkRoleBoss, forkRolePlanner, forkRoleDirector} {
		if _, err := db.Exec("INSERT INTO agents(name,role,status) VALUES(?,?,'live')", role, role); err != nil {
			t.Fatal(err)
		}
	}
	as := func(role string, want int, sub string, args ...string) string {
		t.Helper()
		t.Setenv(forkEnvAgent, role)
		code, out, errs := c.run("", append([]string{"goal", sub, forkTestGoalID}, args...)...)
		if code != want {
			t.Fatalf("%q goal %s %v: exit %d, want %d\n%s%s", role, sub, args, code, want, out, errs)
		}
		return out + errs
	}

	// the owner pauses; then goal status cannot set it active, for the owner, the planner or the boss
	if out := as("", 0, forkGoalPause, "--reason", "zz-test"); !strings.Contains(out, "goal G-001 paused") {
		t.Fatalf("owner pause: %s", out)
	}
	for _, role := range []string{"", forkRolePlanner, forkRoleBoss} {
		if out := as(role, 3, forkCmdStatus, forkStatusActive); !strings.Contains(out, forkHeldRefusal) {
			t.Fatalf("%q goal status active on a paused goal: %s", role, out)
		}
	}
	// the planner never; the director may
	as(forkRolePlanner, 3, forkGoalResume)
	as(forkRoleDirector, 0, forkGoalResume)
	as(forkRolePlanner, 3, forkGoalPause)
	as(forkRoleDirector, 0, forkGoalPause)
	as("", 0, forkGoalResume)

	// the boss only with the owner's words, and only words that ask for this control of this goal
	if out := as(forkRoleBoss, 3, forkGoalPause); !strings.Contains(out, forkWordsFlag) {
		t.Fatalf("boss pause without words: %s", out)
	}
	c.run(`{"session_id":"sid-1"}`, "run", "hook-session")
	if code, _, errs := c.run(`{"session_id":"sid-1","hook_event_name":"UserPromptSubmit","prompt":"OK, `+forkBossWords+`"}`, "boss", "hook"); code != 0 {
		t.Fatalf("boss hook: %d %s", code, errs)
	}
	if out := as(forkRoleBoss, 3, forkGoalStop, forkWordsFlag, forkBossWords); !strings.Contains(out, "do not ask for this command") {
		t.Fatalf("boss stop on words asking for a pause: %s", out)
	}
	if out := as(forkRoleBoss, 0, forkGoalPause, forkWordsFlag, forkBossWords); !strings.Contains(out, "goal G-001 paused") {
		t.Fatalf("boss pause with the owner's words: %s", out)
	}
}
