package workflow

import (
	"errors"
	"testing"

	"factory/go/internal/hm"
)

// Ported from main's ci_test.go (HM-137). main read the mode through `start`; here ciMode and checkCI carry the same
// rules, with the setting in the runner's hm_config. Storing the mode on the run comes with the start part of HM-134.

func ciEngine(t *testing.T, cfg string) *Engine {
	t.Helper()
	env, s := testEnv(t, "")
	if cfg != "" {
		if err := s.SetCfg(hm.WorkflowCIKey, cfg); err != nil && cfg != "bogus" {
			t.Fatal(err)
		}
	}
	return openEngine(t, env)
}

// main: TestStartStoresTheCIModeOfTheFlagAndShowsIt (the flag wins over the setting)
func TestTheCIFlagWinsOverTheSetting(t *testing.T) {
	if got := ciEngine(t, CIGithub).ciMode(CILocal); got != CILocal {
		t.Fatalf("got %q", got)
	}
}

// main: TestStartTakesTheConfigDefaultAndTheRunKeepsIt (the setting is the default)
func TestTheSettingIsTheDefault(t *testing.T) {
	if got := ciEngine(t, CILocal).ciMode(""); got != CILocal {
		t.Fatalf("got %q", got)
	}
}

// main: TestWithoutFlagOrConfigTheRunIsGithub
func TestWithoutFlagOrSettingTheModeIsGithub(t *testing.T) {
	for _, cfg := range []string{"", "bogus"} { // a missing or unknown value never skips GitHub's checks
		if got := ciEngine(t, cfg).ciMode(""); got != CIGithub {
			t.Fatalf("setting %q: %q", cfg, got)
		}
	}
}

// main: TestAnUnknownCIFlagIsAUsageErrorAndStartsNothing
func TestAnUnknownCIFlagIsAUsageError(t *testing.T) {
	var u usageError
	if err := checkCI("circleci"); !errors.As(err, &u) {
		t.Fatalf("got %v", err)
	}
}

// main: TestAVersion1StateIsMigratedAndItsRunsAreGithub
func TestAVersion1StateIsMigratedAndItsRunsAreGithub(t *testing.T) {
	path := StatePath(t.TempDir())
	if _, err := OpenState(path); err != nil {
		t.Fatal(err)
	}
	d := rawDB(t, path)
	for _, q := range []string{"DROP TABLE runs", "DROP TABLE children",
		`CREATE TABLE runs(goal_id TEXT PRIMARY KEY, story_key TEXT NOT NULL, workflow TEXT NOT NULL, task_id TEXT,
		  state TEXT NOT NULL, created TEXT NOT NULL, updated TEXT NOT NULL)`,
		`CREATE TABLE children(goal_id TEXT NOT NULL, story_key TEXT NOT NULL, child_key TEXT NOT NULL, position INTEGER NOT NULL,
		  state TEXT NOT NULL, rounds INTEGER NOT NULL DEFAULT 0, base_sha TEXT, head_sha TEXT, updated TEXT NOT NULL,
		  PRIMARY KEY(goal_id, child_key))`,
		"INSERT INTO runs VALUES('G-1', 'ST-1', 'huge', 'T-1', 'building', 'x', 'x')",
		"PRAGMA user_version = 1"} {
		if _, err := d.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	d.Close()
	st, err := OpenState(path)
	if err != nil {
		t.Fatalf("open v1: %v", err)
	}
	defer st.Close()
	var v int
	var ci string
	st.QueryRow("PRAGMA user_version").Scan(&v)
	st.QueryRow("SELECT ci FROM runs WHERE goal_id='G-1'").Scan(&ci)
	if v != UserVersion || ci != CIGithub {
		t.Fatalf("version %d ci %q", v, ci)
	}
}

// main: TestStartAcceptsCIModeNone
func TestCIModeNoneIsAccepted(t *testing.T) {
	if err := checkCI(CINone); err != nil {
		t.Fatal(err)
	}
	if got := ciEngine(t, CINone).ciMode(""); got != CINone {
		t.Fatalf("got %q", got)
	}
}
