package main

import (
	"database/sql"
	"path/filepath"
	"testing"

	"factory/go/internal/hm"
)

const forkProjectCmd = "project"

// `hivemill project ci-gate` through Main: a session role is refused (exit 3), the owner sets and clears the mode.
func TestForkProjectCIGateCmd(t *testing.T) {
	c, home := standalone(t)
	db, err := sql.Open("sqlite", filepath.Join(home, "db", "factory.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("INSERT OR IGNORE INTO projects(id,name,created) VALUES(?,?,'2026-12-22T00:00:00Z')", forkProjectWWW, forkProjectWWW); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO agents(name,role,status) VALUES(?,?,'live')", forkRoleBoss, forkRoleBoss); err != nil {
		t.Fatal(err)
	}
	mode := func() string {
		var m string
		if err := db.QueryRow(`SELECT ci_gate FROM projects WHERE id=?`, forkProjectWWW).Scan(&m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	t.Setenv(forkEnvAgent, forkRoleBoss) // must reject
	if code, _, errs := c.run("", forkProjectCmd, forkCIGateCmd, forkProjectWWW, hm.ForkCIGateLocal); code != 3 || mode() != hm.ForkCIGateFollow {
		t.Fatalf("boss: exit %d %s, mode %q", code, errs, mode())
	}
	t.Setenv(forkEnvAgent, "") // must accept
	c.ok(forkProjectCmd, forkCIGateCmd, forkProjectWWW, hm.ForkCIGateLocal)
	if mode() != hm.ForkCIGateLocal {
		t.Fatalf("owner: mode %q", mode())
	}
	c.ok(forkProjectCmd, forkCIGateCmd, forkProjectWWW, hm.ForkCIGateWord)
	if mode() != hm.ForkCIGateFollow {
		t.Fatalf("default: mode %q", mode())
	}
	if code, _, _ := c.run("", forkProjectCmd, forkCIGateCmd, forkProjectWWW, "zz-bad"); code != 3 {
		t.Errorf("bad mode: exit %d", code)
	}
}
