package main

import (
	"database/sql"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	forkHaltedText   = "the factory is halted"
	forkProjectWWW   = "www"
	forkTaskNeverRan = "T-0001"
)

// TestForkHaltOwnerOnly: halt and start through Main are the owner's: the director, the boss (with or without the
// owner's words) and the planner are refused for both.
func TestForkHaltOwnerOnly(t *testing.T) {
	c, home := standalone(t)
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
	for _, cmd := range []string{forkHaltCmd0, forkStartCmd0} {
		for _, args := range [][]string{{forkRoleDirector}, {forkRoleBoss}, {forkRoleBoss, forkWordsFlag, "halt the factory"}, {forkRolePlanner}} {
			t.Setenv(forkEnvAgent, args[0])
			if code, _, errs := c.run("", append([]string{cmd}, args[1:]...)...); code != 3 {
				t.Fatalf("%s as %v: exit %d %s", cmd, args, code, errs)
			}
		}
	}
	t.Setenv(forkEnvAgent, "")
	c.ok("boss", "stop") // a boss start in a test home stops at the trust prompt
	if out := c.ok(forkHaltCmd0, "--reason", "zz-test"); !strings.Contains(out, "factory halted") {
		t.Fatalf("owner halt: %s", out)
	}
	if out := c.ok(forkStartCmd0); !strings.Contains(out, "factory started") {
		t.Fatalf("owner start: %s", out)
	}
}

// TestForkHaltRefusesStarts: while halted every command that would start work again is refused with the halt's words;
// after start none of them is refused for it.
func TestForkHaltRefusesStarts(t *testing.T) {
	c, _ := standalone(t)
	c.ok("project", "add", forkProjectWWW, "--repo", "zz-test/www", "--path", t.TempDir())
	c.ok("goal", "new", "--project", forkProjectWWW, "--title", "zz-test goal")
	starts := [][]string{
		{"resume"},
		{"resume", "--project", forkProjectWWW},
		{"planner", "start"},
		{"boss", "start"},
		{"task", "retry", forkTaskNeverRan},
		{"goal", forkGoalResume, forkTestGoalID},
	}
	c.ok("boss", "stop") // a boss start in a test home stops at the trust prompt
	c.ok(forkHaltCmd0)
	for _, args := range starts {
		if code, out, errs := c.run("", args...); code != 3 || !strings.Contains(out+errs, forkHaltedText) {
			t.Errorf("%v while halted: exit %d %s%s", args, code, out, errs)
		}
	}
	c.ok(forkStartCmd0)
	for _, args := range starts {
		if _, out, errs := c.run("", args...); strings.Contains(out+errs, forkHaltedText) {
			t.Errorf("%v after start: %s%s", args, out, errs)
		}
	}
}

// TestForkHaltRefusesApprovedResume: the owner's approval of the boss's `resume` proposal runs SetDrain(false), which
// refuses while halted (the question stays open); once started, the owner's approval of it runs.
func TestForkHaltRefusesApprovedResume(t *testing.T) {
	c, _, say, _, _ := approvalFixture(t)
	idRe := regexp.MustCompile(`question #(\d+) open`)
	propose := func() string {
		t.Helper()
		m := idRe.FindStringSubmatch(c.ok("ask", "add", "--action", "resume", "Resume the factory? Reply yes to approve."))
		if m == nil {
			t.Fatal("no question id")
		}
		return m[1]
	}
	t.Setenv(forkEnvAgent, "")
	c.ok("boss", "stop") // a boss start in a test home stops at the trust prompt
	c.ok(forkHaltCmd0)
	t.Setenv(forkEnvAgent, forkRoleBoss)
	n := propose()
	say("yes")
	if code, out, errs := c.run("", "ask", "answer", n, "--owner-words", "yes", "approved"); code == 0 || !strings.Contains(out+errs, forkHaltedText) {
		t.Fatalf("approved resume while halted: %d %s %s", code, out, errs)
	}
	t.Setenv(forkEnvAgent, "")
	c.ok(forkStartCmd0)
	t.Setenv(forkEnvAgent, forkRoleBoss)
	say("approve " + n) // the refused proposal stays open: the owner approves it again
	if code, out, errs := c.run("", "ask", "answer", n, "--owner-words", "approve "+n, "approved"); code != 0 || !strings.Contains(out, "drain off") {
		t.Fatalf("approved resume after start: %d %s %s", code, out, errs)
	}
}
