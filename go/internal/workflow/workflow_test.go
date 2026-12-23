package workflow

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"factory/go/internal/hm"
)

// Ported from main's workflow_test.go (HM-137): the same cases on the Go runner. The factory database is made by
// upstream's own hm.CreateSQLite in a temp home; the engine reaches it through the real hm adapter.

var fixedNow = time.Date(2026, 11, 14, 12, 0, 0, 0, time.FixedZone("CET", 3600))

func now() time.Time { return fixedNow }

const (
	testGoal1, testGoal2, testGoal3 = "G-001", "G-002", "G-003"
	testCreated                     = "2026-11-14T10:00:00+01:00"
	testBossAgent                   = hm.BossName
	testCoderAgent                  = "claude-coder-t-0009-a7"
)

// testEnv is a home with a factory.db, and an Env whose caller is agent ("" = the owner).
func testEnv(t *testing.T, agent string) (hm.Env, *hm.SQLite) {
	t.Helper()
	home := t.TempDir()
	env := hm.Env{Home: home, UserHome: home, Actor: agent}
	if err := os.MkdirAll(filepath.Join(home, "db"), 0o700); err != nil {
		t.Fatal(err)
	}
	s, err := hm.CreateSQLite(filepath.Join(home, "db", "factory.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return env, s
}

func as(env hm.Env, agent string) hm.Env { env.Actor = agent; return env }

func run(env hm.Env, args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := Main(args, env, now, &out, &errb)
	return code, out.String(), errb.String()
}

func engineOn(t *testing.T, s *hm.SQLite) {
	t.Helper()
	if err := s.SetCfg(hm.WorkflowEngineKey, hm.WorkflowEngineOn); err != nil {
		t.Fatal(err)
	}
}

func addRun(t *testing.T, env hm.Env, goal, created string) {
	t.Helper()
	st, err := OpenState(StatePath(env.StateDir()))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err := st.Exec(`INSERT INTO runs(goal_id, story_key, workflow, task_id, state, created, updated) VALUES(?, 'DVDG-1', 'huge', NULL, ?, ?, ?)`, goal, string(RunNew), created, created); err != nil {
		t.Fatal(err)
	}
}

// openEngine is the engine of one command, as Main makes it.
func openEngine(t *testing.T, env hm.Env) *Engine {
	t.Helper()
	st, err := OpenState(StatePath(env.StateDir()))
	if err != nil {
		t.Fatal(err)
	}
	f, closeF, err := newFactory(env)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeF(); st.Close() })
	return &Engine{Env: env, Now: now, State: st, F: f}
}

// rawDB opens a database file with no schema of its own.
func rawDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	d, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// main: TestStateCreateReopenAndVersion
func TestStateCreateReopenAndVersion(t *testing.T) {
	path := StatePath(t.TempDir())
	st, err := OpenState(path)
	if err != nil {
		t.Fatal(err)
	}
	var v int
	st.QueryRow("PRAGMA user_version").Scan(&v)
	if v != UserVersion {
		t.Fatalf("user_version %d", v)
	}
	if _, err := st.Exec(`INSERT INTO run_stories VALUES('G-001', 'DVDG-1', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Exec(`INSERT INTO children(goal_id, story_key, child_key, position, state, updated, reviewer)
		VALUES('G-001', 'DVDG-1', 'HM-1', 1, ?, 'now', 'r1')`, string(ChildTodo)); err != nil {
		t.Fatal(err)
	}
	st.Close()
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", fi.Mode().Perm())
	}
	st, err = OpenState(path)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	st.QueryRow("SELECT count(*) FROM children WHERE story_key='DVDG-1'").Scan(&n)
	if n != 1 {
		t.Fatalf("children rows %d", n)
	}
	st.Exec("PRAGMA user_version = 7")
	st.Close()
	if _, err := OpenState(path); !errors.Is(err, ErrStateVersion) {
		t.Fatalf("version 7: want ErrStateVersion, got %v", err)
	}
	other := filepath.Join(t.TempDir(), StateFile)
	d := rawDB(t, other)
	if _, err := d.Exec("CREATE TABLE x(a)"); err != nil {
		t.Fatal(err)
	}
	d.Close()
	if _, err := OpenState(other); !errors.Is(err, ErrStateVersion) {
		t.Fatalf("foreign file: want ErrStateVersion, got %v", err)
	}
}

// main: TestStatusFreshHomeAndFactoryDBUntouched
func TestStatusFreshHomeAndFactoryDBUntouched(t *testing.T) {
	env, s := testEnv(t, "")
	engineOn(t, s)
	fpath := env.DBPath()
	before, _ := os.ReadFile(fpath)
	if code, out, errs := run(env, cmdStatus); code != 0 || out != "no runs\n" {
		t.Fatalf("status: %d %q %q", code, out, errs)
	}
	if code, _, errs := run(env, cmdTick); code != 0 {
		t.Fatalf("tick: %d %q", code, errs)
	}
	if after, _ := os.ReadFile(fpath); !bytes.Equal(before, after) {
		t.Fatal("factory.db changed")
	}
	addRun(t, env, testGoal2, testCreated)
	if code, out, _ := run(env, cmdStatus, "--goal", testGoal2); code != 0 || out != "G-002 DVDG-1 huge new ci=github\n" {
		t.Fatalf("status --goal: %d %q", code, out)
	}
}

// main: TestSecondTickExitsAtOnceWhileTheLockIsHeld
func TestSecondTickExitsAtOnceWhileTheLockIsHeld(t *testing.T) {
	env, s := testEnv(t, "")
	engineOn(t, s)
	addRun(t, env, testGoal1, testCreated)
	calls := 0
	defer func(old func(*Engine, Run) error) { advance = old }(advance)
	advance = func(*Engine, Run) error { calls++; return nil }
	unlock, held, err := lock(filepath.Join(env.StateDir(), LockFile))
	if err != nil || held {
		t.Fatalf("first lock: %v %v", held, err)
	}
	if code, _, errs := run(env, cmdTick); code != 0 || calls != 0 {
		t.Fatalf("locked tick: code %d calls %d %q", code, calls, errs)
	}
	unlock()
	if code, _, errs := run(env, cmdTick); code != 0 || calls != 1 {
		t.Fatalf("free tick: code %d calls %d %q", code, calls, errs)
	}
}

// main: TestRecordWritesTheIncidentAndOneBareEvent
func TestRecordWritesTheIncidentAndOneBareEvent(t *testing.T) {
	env, s := testEnv(t, "")
	e := openEngine(t, env)
	id, err := e.Record(Incident{GoalID: testGoal3, ChildKey: "HM-9", Kind: KindRejection, Cause: CauseReviewChanges,
		Actor: "reviewer-1", Round: 2, HeadSHA: "abc", Summary: "two findings", Detail: map[string]any{"findings": "secret text"}})
	if err != nil {
		t.Fatal(err)
	}
	d := rawDB(t, env.DBPath())
	defer d.Close()
	rows, err := d.Query("SELECT actor, entity, entity_id, action, detail FROM events WHERE entity=?", EventEntity)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var a, en, eid, act, det string
		rows.Scan(&a, &en, &eid, &act, &det)
		got = append(got, strings.Join([]string{a, en, eid, act, det}, "|"))
	}
	want := "reviewer-1|workflow|G-003|rejection|cause=review-changes incident=" + itoa(id)
	if len(got) != 1 || got[0] != want {
		t.Fatalf("events %q, want [%q]", got, want)
	}
	var child, round, base any
	e.State.QueryRow("SELECT child_key, round, base_sha FROM incidents WHERE id=?", id).Scan(&child, &round, &base)
	if child != "HM-9" || round != int64(2) || base != nil {
		t.Fatalf("row: %v %v %v", child, round, base)
	}
	_ = s
}

func itoa(n int64) string { b, _ := json.Marshal(n); return string(b) }

// main: TestFailingAdvanceIsRecordedAndOthersStillRun
func TestFailingAdvanceIsRecordedAndOthersStillRun(t *testing.T) {
	env, s := testEnv(t, "")
	engineOn(t, s)
	addRun(t, env, testGoal1, "2026-11-14T10:00:00+01:00")
	addRun(t, env, testGoal2, "2026-11-14T10:01:00+01:00")
	addRun(t, env, testGoal3, "2026-11-14T10:02:00+01:00")
	var seen []string
	defer func(old func(*Engine, Run) error) { advance = old }(advance)
	advance = func(_ *Engine, r Run) error {
		seen = append(seen, r.GoalID)
		switch r.GoalID {
		case testGoal1:
			return errors.New("boom\nsecond line")
		case testGoal2:
			panic("kaputt")
		}
		return nil
	}
	if code, _, errs := run(env, cmdTick); code != 0 {
		t.Fatalf("tick: %d %q", code, errs)
	}
	if strings.Join(seen, ",") != "G-001,G-002,G-003" {
		t.Fatalf("advanced %v", seen)
	}
	code, out, errs := run(env, cmdIncidents, "--json")
	if code != 0 {
		t.Fatalf("incidents: %d %q", code, errs)
	}
	var inc []struct {
		Goal, Kind, Cause, Summary string
		Detail                     map[string]any
	}
	if err := json.Unmarshal([]byte(out), &inc); err != nil {
		t.Fatal(err)
	}
	if len(inc) != 2 || inc[0].Goal != testGoal2 || inc[1].Goal != testGoal1 {
		t.Fatalf("incidents %+v", inc)
	}
	if inc[1].Kind != string(KindFailure) || inc[1].Cause != string(CauseEngineError) ||
		inc[1].Detail["error"] != "boom\nsecond line" || inc[1].Detail["run_state"] != string(RunNew) ||
		inc[1].Summary != "advance failed: boom" || inc[0].Detail["error"] != "panic: kaputt" {
		t.Fatalf("incident content %+v", inc)
	}
}

// main: TestIncidentsJSONKeepsDetailAndOnlyBossOrOwner
func TestIncidentsJSONKeepsDetailAndOnlyBossOrOwner(t *testing.T) {
	env, s := testEnv(t, "")
	e := openEngine(t, env)
	detail := map[string]any{"cmd": "go test", "exit": float64(1), "output": "FAIL x\n\"quoted\"", "nested": map[string]any{"a": []any{"b"}}}
	if _, err := e.Record(Incident{GoalID: "G-1", Kind: KindWarning, Cause: CauseEngineError, Actor: ActorEngine,
		Summary: "s", Detail: detail}); err != nil {
		t.Fatal(err)
	}
	for name, role := range map[string]string{testBossAgent: hm.BossName, testCoderAgent: hm.WorkflowLaunchBuilder} {
		if err := s.AgentLive(name, role, "", "", "", "", "", "", ""); err != nil {
			t.Fatal(err)
		}
	}
	code, out, _ := run(env, cmdIncidents, "--json", "--kind", string(KindWarning))
	var inc []struct{ Detail map[string]any }
	json.Unmarshal([]byte(out), &inc)
	if code != 0 || len(inc) != 1 || mustJSON(inc[0].Detail) != mustJSON(detail) {
		t.Fatalf("owner: %d %q", code, out)
	}
	if code, out, _ := run(env, cmdIncidents, "--kind", string(KindRejection)); code != 0 || out != "no incidents\n" {
		t.Fatalf("filter: %d %q", code, out)
	}
	if code, _, _ := run(env, cmdIncidents, "--kind", "nope"); code != exitUsage {
		t.Fatalf("bad kind: %d", code)
	}
	if code, _, errs := run(as(env, testBossAgent), cmdIncidents); code != 0 {
		t.Fatalf("boss: %d %q", code, errs)
	}
	if code, _, errs := run(as(env, testCoderAgent), cmdIncidents); code != exitRefuse || !strings.Contains(errs, "allowed: owner, boss") {
		t.Fatalf("coder: %d %q", code, errs)
	}
}

func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }

// main: TestUsageErrors
func TestUsageErrors(t *testing.T) {
	env, _ := testEnv(t, "")
	for _, args := range [][]string{{}, {"nope"}, {cmdStatus, "extra"}, {cmdStatus, "--json"}} {
		if code, _, _ := run(env, args...); code != exitUsage {
			t.Errorf("%v: want %d, got %d", args, exitUsage, code)
		}
	}
	if code, out, _ := run(env, cmdVersion); code != 0 || !strings.HasPrefix(out, Bin+" ") {
		t.Fatalf("version: %d %q", code, out)
	}
}

// New (HM-137): a version 2 file gains the four session columns and keeps its rows.
func TestAVersion2StateIsMigratedTo3KeepingRows(t *testing.T) {
	path := StatePath(t.TempDir())
	if _, err := OpenState(path); err != nil {
		t.Fatal(err)
	}
	d := rawDB(t, path)
	for _, q := range []string{"DROP TABLE runs", "DROP TABLE children",
		`CREATE TABLE runs(goal_id TEXT PRIMARY KEY, story_key TEXT NOT NULL, workflow TEXT NOT NULL, task_id TEXT,
		  state TEXT NOT NULL, created TEXT NOT NULL, updated TEXT NOT NULL, ci TEXT NOT NULL DEFAULT 'github')`,
		`CREATE TABLE children(goal_id TEXT NOT NULL, story_key TEXT NOT NULL, child_key TEXT NOT NULL, position INTEGER NOT NULL,
		  state TEXT NOT NULL, rounds INTEGER NOT NULL DEFAULT 0, base_sha TEXT, head_sha TEXT, updated TEXT NOT NULL,
		  PRIMARY KEY(goal_id, child_key))`,
		"INSERT INTO runs VALUES('G-1', 'ST-1', 'huge', 'T-1', 'building', 'x', 'x', 'local')",
		"INSERT INTO children VALUES('G-1', 'ST-1', 'HM-1', 1, 'reviewing', 2, 'a', 'b', 'x')",
		"PRAGMA user_version = 2"} {
		if _, err := d.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	d.Close()
	st, err := OpenState(path)
	if err != nil {
		t.Fatalf("open v2: %v", err)
	}
	defer st.Close()
	var v, rounds int
	var ci, builder, reviewer string
	st.QueryRow("PRAGMA user_version").Scan(&v)
	st.QueryRow("SELECT ci, COALESCE(builder, '-') FROM runs WHERE goal_id='G-1'").Scan(&ci, &builder)
	st.QueryRow("SELECT rounds, COALESCE(reviewer_sid, '-') FROM children WHERE child_key='HM-1'").Scan(&rounds, &reviewer)
	if v != UserVersion || ci != CILocal || builder != "-" || rounds != 2 || reviewer != "-" {
		t.Fatalf("version %d ci %q builder %q rounds %d reviewer_sid %q", v, ci, builder, rounds, reviewer)
	}
}

// New (HM-137): tick, through the command entry, is refused for a session and runs for the owner.
func TestTickIsForTheOwnerOnly(t *testing.T) {
	env, s := testEnv(t, "")
	engineOn(t, s)
	addRun(t, env, testGoal1, testCreated)
	calls := 0
	defer func(old func(*Engine, Run) error) { advance = old }(advance)
	advance = func(*Engine, Run) error { calls++; return nil }
	if err := s.AgentLive(testCoderAgent, hm.WorkflowLaunchBuilder, "", "", "", "", "", "", ""); err != nil {
		t.Fatal(err)
	}
	for _, agent := range []string{testCoderAgent, testBossAgent, "nobody"} {
		if code, _, errs := run(as(env, agent), cmdTick); code != exitRefuse || !strings.Contains(errs, "owner (the timer) only") {
			t.Errorf("%s: %d %q", agent, code, errs)
		}
	}
	if calls != 0 {
		t.Fatalf("a refused tick advanced %d runs", calls)
	}
	for _, owner := range []string{"", ownerActor} {
		if code, _, errs := run(as(env, owner), cmdTick); code != 0 {
			t.Fatalf("owner %q: %d %q", owner, code, errs)
		}
	}
	if calls != 2 {
		t.Fatalf("owner ticks advanced %d runs, want 2", calls)
	}
}

// New (HM-137): with workflow_engine off (its default), tick changes nothing.
func TestTickWithTheEngineOffChangesNothing(t *testing.T) {
	env, _ := testEnv(t, "")
	addRun(t, env, testGoal1, testCreated)
	calls := 0
	defer func(old func(*Engine, Run) error) { advance = old }(advance)
	advance = func(*Engine, Run) error { calls++; return errors.New("must not run") }
	state := StatePath(env.StateDir())
	before, _ := os.ReadFile(state)
	if code, _, errs := run(env, cmdTick); code != 0 || calls != 0 {
		t.Fatalf("tick: %d calls %d %q", code, calls, errs)
	}
	if after, _ := os.ReadFile(state); !bytes.Equal(before, after) {
		t.Fatal("workflow.db changed")
	}
	if _, err := os.Stat(filepath.Join(env.StateDir(), LockFile)); !os.IsNotExist(err) {
		t.Fatalf("the lock was taken: %v", err)
	}
}

// New (HM-137): a build that differs from the installed runner stops tick (one alert an hour) and writing commands.
func TestABuildMismatchStopsTickAndWrites(t *testing.T) {
	env, s := testEnv(t, "")
	engineOn(t, s)
	addRun(t, env, testGoal1, testCreated)
	calls := 0
	defer func(old func(*Engine, Run) error) { advance = old }(advance)
	advance = func(*Engine, Run) error { calls++; return nil }
	defer func(old string) { ownRevision = old }(ownRevision)
	ownRevision = strings.Repeat("a", 40)
	if err := os.MkdirAll(env.StateDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(env.StateDir(), "build.json"), []byte(`{"installed":"`+strings.Repeat("b", 40)+`"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if code, _, errs := run(env, cmdTick); code != 0 {
			t.Fatalf("tick: %d %q", code, errs)
		}
	}
	alerts, _ := os.ReadFile(env.AlertLog())
	if calls != 0 || strings.Count(string(alerts), buildAlertTitle) != 1 {
		t.Fatalf("advanced %d, alerts %q", calls, alerts)
	}
	e := openEngine(t, env)
	var u usageError
	if err := e.checkWrite(); !errors.As(err, &u) || !strings.Contains(err.Error(), "rebuild the engine") {
		t.Fatalf("write check: %v", err)
	}
	ownRevision = strings.Repeat("b", 12) // an abbreviated equal revision passes
	if err := e.checkWrite(); err != nil {
		t.Fatalf("matching build: %v", err)
	}
	if code, _, _ := run(env, cmdTick); code != 0 || calls != 1 {
		t.Fatalf("matching tick advanced %d", calls)
	}
}

// New (HM-137): every text a session reads is embedded.
func TestTheTemplatesAreEmbedded(t *testing.T) {
	for _, rel := range []string{assetStoryBuilder, WorkflowSimple + ".md", WorkflowMedium + ".md", WorkflowHuge + ".md",
		assetPromptsDir + "/builder-kickoff.md", assetPromptsDir + "/child-review.md"} {
		if s, err := template(rel); err != nil || strings.TrimSpace(s) == "" {
			t.Errorf("%s: %v", rel, err)
		}
	}
}
