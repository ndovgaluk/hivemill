package hm

import (
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

const (
	forkTestGoal   = "G-001"
	forkTestTask   = "T-0001"
	forkTestKey    = "DEV-12"
	forkTestKid    = "DEV-13"
	forkTestWebURL = "https://tsr.example.com"
)

func forkTsrStore(t *testing.T) *SQLite {
	t.Helper()
	p := filepath.Join(t.TempDir(), "factory.db")
	if err := os.WriteFile(p, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := OpenSQLite(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestForkTsrLinks(t *testing.T) {
	s := forkTsrStore(t)
	for range 2 { // linking twice keeps one row
		if err := s.ForkTsrLink(forkTestKey, forkTestGoal, "", TsrKindStory); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.ForkTsrLink(forkTestKid, "", forkTestTask, TsrKindChild); err != nil {
		t.Fatal(err)
	}
	all, err := s.ForkTsrLinks()
	if err != nil || len(all) != 2 {
		t.Fatalf("links = %v, %v; want 2", all, err)
	}
	if g, _ := s.ForkTsrLinksOfGoal(forkTestGoal); len(g) != 1 || g[0].Key != forkTestKey || g[0].Kind != TsrKindStory {
		t.Errorf("goal links = %v", g)
	}
	if k, _ := s.ForkTsrLinksOfTask(forkTestTask); len(k) != 1 || k[0].Key != forkTestKid {
		t.Errorf("task links = %v", k)
	}
	if err := s.ForkTsrUnlink(forkTestKey, forkTestGoal, ""); err != nil {
		t.Fatal(err)
	}
	if g, _ := s.ForkTsrLinksOfGoal(forkTestGoal); len(g) != 0 {
		t.Errorf("after unlink: %v", g)
	}
}

func TestForkTsrLinkRefused(t *testing.T) {
	s := forkTsrStore(t)
	for _, c := range []struct{ key, goal, task, kind string }{
		{"dev 12", forkTestGoal, "", TsrKindStory},              // bad key
		{"DEV-", forkTestGoal, "", TsrKindStory},                // bad key
		{forkTestKey, forkTestGoal, forkTestTask, TsrKindStory}, // both
		{forkTestKey, "", "", TsrKindStory},                     // neither
		{forkTestKey, forkTestGoal, "", "epic"},                 // kind
	} {
		if err := s.ForkTsrLink(c.key, c.goal, c.task, c.kind); err == nil {
			t.Errorf("%+v: accepted", c)
		}
	}
	if all, _ := s.ForkTsrLinks(); len(all) != 0 {
		t.Errorf("refused links were stored: %v", all)
	}
}

// A database made before this change (upstream's schema only) gets the table on its next open.
func TestForkTsrTableOnOlderDatabase(t *testing.T) {
	p := filepath.Join(t.TempDir(), "factory.db")
	db, err := sql.Open("sqlite", p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(schema); err != nil {
		t.Fatal(err)
	}
	db.Close()
	s, err := OpenSQLite(p)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.ForkTsrLink(forkTestKey, forkTestGoal, "", TsrKindStory); err != nil {
		t.Fatalf("link on an older database: %v", err)
	}
}

func TestForkTsrWebURLConfig(t *testing.T) {
	s := forkTsrStore(t)
	if err := s.SetCfg(TsrWebURLKey, "https://tsr.example.com:4001/app/"); err != nil {
		t.Fatal(err)
	}
	if got := s.Cfg(TsrWebURLKey); got != "https://tsr.example.com:4001/app" {
		t.Errorf("stored %q, want the trailing / stripped", got)
	}
	for _, bad := range []string{"javascript:alert(1)", "https://tsr.example.com/a b", `https://tsr.example.com/"x`} {
		if err := s.SetCfg(TsrWebURLKey, bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if got := s.Cfg(TsrWebURLKey); got != "https://tsr.example.com:4001/app" {
		t.Errorf("a refused value changed the setting to %q", got)
	}
	if err := s.SetCfg(TsrWebURLKey, ""); err != nil || s.Cfg(TsrWebURLKey) != "" {
		t.Errorf("empty: %v, %q", err, s.Cfg(TsrWebURLKey))
	}
}

// derived.tsr: every envelope carries the links by goal and by task; an unlinked id is absent; a stored address that
// is not http or https is not handed to the pages.
func TestForkTsrDerived(t *testing.T) {
	h, r := obsFixture(t)
	if env := forkEnvelope(t, forkDo(t, h, http.MethodGet, forkTwin("/"))); len(forkDig(env, "derived", forkDerivedTsr).(map[string]any)) != 0 {
		t.Fatalf("no links: derived.tsr = %v, want {}", forkDig(env, "derived", forkDerivedTsr))
	}
	s := r.Store.(*SQLite)
	if err := s.ForkTsrLink(forkTestKey, forkTestGoal, "", TsrKindStory); err != nil {
		t.Fatal(err)
	}
	if err := s.ForkTsrLink(forkTestKid, "", forkTestTask, TsrKindChild); err != nil {
		t.Fatal(err)
	}
	if err := s.SetCfg(TsrWebURLKey, forkTestWebURL); err != nil {
		t.Fatal(err)
	}
	for _, route := range []string{"/goals", "/tasks", "/board"} {
		env := forkEnvelope(t, forkDo(t, h, http.MethodGet, forkTwin(route)))
		tsr := forkDig(env, "derived", forkDerivedTsr)
		if forkDig(tsr, "web_url") != forkTestWebURL || forkDig(tsr, "goals", forkTestGoal, 0, "key") != forkTestKey ||
			forkDig(tsr, "tasks", forkTestTask, 0, "kind") != TsrKindChild || forkDig(tsr, "goals", "G-999") != nil {
			t.Errorf("%s: derived.tsr = %v", route, tsr)
		}
	}
	if _, err := s.db.Exec(`UPDATE hm_config SET value=? WHERE key=?`, "javascript:alert(1)", TsrWebURLKey); err != nil {
		t.Fatal(err)
	}
	env := forkEnvelope(t, forkDo(t, h, http.MethodGet, forkTwin("/goals")))
	if u := forkDig(env, "derived", forkDerivedTsr, "web_url"); u != nil {
		t.Errorf("a stored non-http address reached the page: %v", u)
	}
}
