package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/go/internal/hm"
	"factory/go/internal/tsr"
)

const (
	forkTsrTestKey   = "DEV-12"
	forkTsrTestGoal  = "G-001"
	forkTsrTestAuth  = "zz-fixture-auth-123"
	forkTsrTestTitle = "Port the client"
)

// tsrHome points HOME at a temp folder (the tsr-url and tsr-token files live under it) on a standalone factory.
func tsrHome(t *testing.T) (cli, string) {
	t.Helper()
	uh := t.TempDir()
	t.Setenv("HOME", uh)
	c, _ := standalone(t)
	return c, uh
}

// tsrServe points Taskosaur's url and token files at a server that knows forkTsrTestKey, rated or not (HM-148).
func tsrServe(t *testing.T, uh string, task tsr.Task) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(task)
	}))
	t.Cleanup(srv.Close)
	dir := filepath.Join(uh, ".config", "factory")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{tsr.URLFile: srv.URL + "/api", tsr.TokenFile: forkTsrTestAuth} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestForkTsrLinkOwnerOnly(t *testing.T) {
	c, uh := tsrHome(t)
	tsrServe(t, uh, tsr.Task{ID: "id-1", Key: forkTsrTestKey, Size: hm.TsrSizeM, Complexity: 3})
	t.Setenv("FACTORY_AGENT", "claude-coder-t-0001-a7")
	if code, _, _ := c.run("", "tsr", tsrLink, forkTsrTestKey, "--"+tsrFlagGoal, forkTsrTestGoal); code != 3 {
		t.Fatalf("a session's link: exit %d, want 3", code)
	}
	t.Setenv("FACTORY_AGENT", "")
	if out := c.ok("tsr", tsrLinks); out != "" {
		t.Fatalf("the refused link was stored: %q", out)
	}
	c.ok("tsr", tsrLink, forkTsrTestKey, "--"+tsrFlagGoal, forkTsrTestGoal)
	out := c.ok("tsr", tsrLinks)
	if !strings.HasPrefix(out, forkTsrTestKey+"\t"+forkTsrTestGoal+"\t"+hm.TsrKindStory+"\t") || !strings.HasSuffix(out, "\t"+hm.TsrSizeM+"\t3\n") {
		t.Errorf("links = %q, want the estimate read at link time", out)
	}
}

// HM-148: without Taskosaur the estimate is unknown, so the link is refused and nothing is stored.
func TestForkTsrLinkRefusedWithoutTaskosaur(t *testing.T) {
	c, _ := tsrHome(t)
	if code, _, errs := c.run("", "tsr", tsrLink, forkTsrTestKey, "--"+tsrFlagGoal, forkTsrTestGoal); code == 0 || !strings.Contains(errs, tsr.URLFile) {
		t.Fatalf("link without Taskosaur: exit %d %q", code, errs)
	}
	if out := c.ok("tsr", tsrLinks); out != "" {
		t.Fatalf("the refused link was stored: %q", out)
	}
}

// HM-148: the boss links a goal the boss or the planner made, and no other; it may not run the other tsr commands.
func TestForkTsrBossLinksItsOwnGoals(t *testing.T) {
	c, uh := tsrHome(t)
	tsrServe(t, uh, tsr.Task{ID: "id-1", Key: forkTsrTestKey, Size: hm.TsrSizeS, Complexity: 1})
	c.ok("project", "add", "www", "--repo", "zz-test/www", "--path", t.TempDir())
	c.ok("goal", "new", "--project", "www", "--title", "the owner's") // G-001
	db, err := sql.Open("sqlite", filepath.Join(os.Getenv("FACTORY_HOME"), "db", "factory.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, role := range []string{hm.BossName, hm.PlannerName} {
		if _, err := db.Exec("INSERT INTO agents(name,role,status) VALUES(?,?,'live')", role, role); err != nil {
			t.Fatal(err)
		}
	}
	for _, who := range []string{hm.BossName, hm.PlannerName} {
		t.Setenv("FACTORY_AGENT", who)
		c.ok("goal", "new", "--project", "www", "--title", "made by "+who) // G-002, G-003
	}
	t.Setenv("FACTORY_AGENT", hm.BossName)
	for _, g := range []string{"G-002", "G-003"} {
		if code, _, errs := c.run("", "tsr", tsrLink, forkTsrTestKey, "--"+tsrFlagGoal, g); code != 0 {
			t.Fatalf("the boss links %s: exit %d %q", g, code, errs)
		}
	}
	for _, args := range [][]string{{tsrLink, forkTsrTestKey, "--" + tsrFlagGoal, "G-001"}, {tsrLink, forkTsrTestKey, "--" + tsrFlagGoal, "G-099"},
		{tsrLink, forkTsrTestKey, "--" + tsrFlagTask, "T-0001"}, {tsrUnlink, forkTsrTestKey, "--" + tsrFlagGoal, "G-002"}} {
		if code, _, _ := c.run("", append([]string{"tsr"}, args...)...); code != 3 {
			t.Errorf("the boss: tsr %v: exit %d, want 3", args, code)
		}
	}
	t.Setenv("FACTORY_AGENT", "")
	if out := c.ok("tsr", tsrLinks); strings.Count(out, "\n") != 2 || strings.Contains(out, "G-001") {
		t.Errorf("links = %q, want G-002 and G-003 only", out)
	}
}

func TestForkTsrShow(t *testing.T) {
	c, uh := tsrHome(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+forkTsrTestAuth {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if strings.Contains(r.URL.Path, "/task-attachments/") {
			w.Write([]byte("[]"))
			return
		}
		json.NewEncoder(w).Encode(tsr.Task{ID: "id-1", Key: forkTsrTestKey, Title: forkTsrTestTitle})
	}))
	defer srv.Close()
	code, _, errs := c.run("", "tsr", tsrShow, forkTsrTestKey)
	if code == 0 || !strings.Contains(errs, tsr.URLFile) {
		t.Fatalf("without config files: exit %d, %q; want an error naming %s", code, errs, tsr.URLFile)
	}
	dir := filepath.Join(uh, ".config", "factory")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{tsr.URLFile: srv.URL + "/api", tsr.TokenFile: forkTsrTestAuth} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	code, out, errs := c.run("", "tsr", tsrShow, forkTsrTestKey)
	if code != 0 || !strings.HasPrefix(out, forkTsrTestKey+" "+forkTsrTestTitle+"\n") {
		t.Fatalf("show: exit %d, %q %q", code, out, errs)
	}
	if strings.Contains(out+errs, forkTsrTestAuth) {
		t.Error("the token was printed")
	}
}

// The fork's commands in upstream's command tree (roles_commands_test.go), as forkUsage names it.
func init() {
	rolesCommandTree["tsr"] = []string{tsrLink, tsrUnlink, tsrLinks, tsrShow, tsrChildren, tsrAttachments, tsrCreate, tsrSet}
	rolesCommandTree[forkHaltCmd0], rolesCommandTree[forkStartCmd0] = nil, nil // fork_halt_cmd.go
	rolesCommandTree[forkFlowWaitsWord] = nil                                  // fork_flow_waits_cmd.go (HM-46)
	rolesCommandTree[hm.DevDigestGateWord] = nil                               // fork_devdigest_cmd.go (HM-186)
	hm.Defaults[hm.ForkCodeReviewKey] = hm.ForkCodeReviewOn                    // upstream's tests run with the review step on (fork_gate_review.go)
	hm.Defaults[hm.ForkRequireEstimateKey] = "0"                               // upstream's tasks have no Taskosaur behind them (fork_estimate.go)
	for k, v := range hm.ForkUpstreamDefaults {                                // upstream's judge budget and retry headroom (fork_price.go)
		hm.Defaults[k] = v
	}
}

// `hivemill config` reaches SetCfg, whose fork seam runs ForkCheckSetting: the same rule as the console post
// (TestForkSettingsPostRefused in internal/hm refuses the same bad value there).
func TestForkConfigUsesTheForkValidator(t *testing.T) {
	c, _ := standalone(t)
	const forkConsole, bad, classic = "console_sign_in", "nonsense", "on" // HM-168: fork_console is gone; a fork choice setting
	if code, _, errs := c.run("", "config", forkConsole, bad); code == 0 || !strings.Contains(errs, "must be one of") {
		t.Fatalf("config %s %s: exit %d %q, want refused", forkConsole, bad, code, errs)
	}
	if out := strings.TrimSpace(c.ok("config", forkConsole)); out == bad {
		t.Fatal("the refused value was stored")
	}
	if code, _, errs := c.run(forkUserTestPass+"\n", forkConsoleCmd, forkConsoleUserWord, forkUserAdd, forkUserTestName, forkRoleFlag, hm.ForkRoleSuper); code != 0 {
		t.Fatalf("super admin: %d %s", code, errs) // HM-179: sign-in on needs one
	}
	c.ok("config", forkConsole, classic)
	if out := strings.TrimSpace(c.ok("config", forkConsole)); out != classic {
		t.Errorf("config %s = %q, want %s", forkConsole, out, classic)
	}
	c.ok("config", hm.TsrWebURLKey, "https://tsr.example.com/")
	if out := strings.TrimSpace(c.ok("config", hm.TsrWebURLKey)); out != "https://tsr.example.com" {
		t.Errorf("config %s = %q, want the trailing / stripped", hm.TsrWebURLKey, out)
	}
}
