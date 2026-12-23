package main

import (
	"os"
	"strings"
	"testing"

	"factory/go/internal/hm"
)

const (
	forkUserTestName = "ann"
	forkUserTestPass = "correct horse 1"
	forkConsoleCmd   = "console"
)

func TestForkConsoleUserAddList(t *testing.T) {
	c, _ := standalone(t)
	code, out, errs := c.run(forkUserTestPass+"\n", forkConsoleCmd, forkConsoleUserWord, forkUserAdd, forkUserTestName, forkRoleFlag, hm.ForkRoleSuper)
	if code != 0 || !strings.Contains(out, "added "+forkUserTestName+" ("+hm.ForkRoleSuper+")") {
		t.Fatalf("add: %d %q %q", code, out, errs)
	}
	if code, _, errs := c.run(forkUserTestPass+"\n", forkConsoleCmd, forkConsoleUserWord, forkUserAdd, forkUserTestName); code != 1 || !strings.Contains(errs, hm.ErrForkUserTaken.Error()) {
		t.Fatalf("second add: %d %q", code, errs)
	}
	if code, _, _ := c.run("short\n", forkConsoleCmd, forkConsoleUserWord, forkUserAdd, "bob"); code != 1 {
		t.Fatalf("short password: exit %d", code)
	}
	if out := c.ok(forkConsoleCmd, forkConsoleUserWord, forkUserList); strings.TrimSpace(out) != forkUserTestName+" "+hm.ForkRoleSuper {
		t.Fatalf("list: %q", out)
	}
	if code, _, _ := c.run("", forkConsoleCmd, forkConsoleUserWord, "drop"); code != 2 {
		t.Fatalf("bad usage: exit %d", code)
	}
}

func TestForkConsoleUserOwnerOnly(t *testing.T) {
	c, _ := standalone(t)
	t.Setenv(forkEnvAgent, "coder")
	if code, _, errs := c.run(forkUserTestPass+"\n", forkConsoleCmd, forkConsoleUserWord, forkUserAdd, forkUserTestName); code != 3 {
		t.Fatalf("agent add: exit %d %s", code, errs)
	}
	t.Setenv(forkEnvAgent, "")
	if out := c.ok(forkConsoleCmd, forkConsoleUserWord, forkUserList); out != "" {
		t.Fatalf("the agent's add wrote a user: %q", out)
	}
	if _, err := os.Stat(hm.ConsoleDir(hm.LoadEnv()) + "/" + hm.ForkUsersFile); err == nil {
		// the list above may create an empty store; it must hold nobody
		b, _ := os.ReadFile(hm.ConsoleDir(hm.LoadEnv()) + "/" + hm.ForkUsersFile)
		if strings.Contains(string(b), forkUserTestName) {
			t.Fatalf("users.json: %s", b)
		}
	}
}

// HM-179: sign-in cannot be switched on before a super admin exists (the owner cannot lock themselves out).
func TestForkConsoleSignInNeedsSuper(t *testing.T) {
	c, _ := standalone(t)
	const key, on = "console_sign_in", "on"
	if code, _, errs := c.run("", "config", key, on); code != 1 || !strings.Contains(errs, "create a super admin first") {
		t.Fatalf("without a super admin: %d %q", code, errs)
	}
	if code, _, errs := c.run(forkUserTestPass+"\n", forkConsoleCmd, forkConsoleUserWord, forkUserAdd, forkUserTestName, forkRoleFlag, hm.ForkRoleSuper); code != 0 {
		t.Fatalf("add: %d %s", code, errs)
	}
	c.ok("config", key, on)
}
