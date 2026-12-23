package workflow

import (
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"

	"factory/go/internal/hm"
)

// eventDetails are the details of the engine's events of action on the run's goal, oldest first.
func (r *startRig) eventDetails(t *testing.T, action string) []string {
	t.Helper()
	d, err := sql.Open("sqlite", r.env.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	rows, err := d.Query("SELECT COALESCE(detail, '') FROM events WHERE entity=? AND entity_id=? AND action=? ORDER BY id",
		EventEntity, testFirstRun, action)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		rows.Scan(&s)
		out = append(out, s)
	}
	return out
}

func (r *startRig) testLog(t *testing.T) string {
	t.Helper()
	_, logPath, _, _ := r.state(t).testFiles(testFirstRun, r.git.head)
	return logPath
}

func appendLog(t *testing.T, path, text string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	f.WriteString(text)
}

// HM-76: while the local tests run, each tick that finds more packages finished records one progress event (packages
// done, failed packages, elapsed); a tick with nothing new records none. The pass names ran, packages and elapsed.
func TestARunningLocalTestRunReportsProgressOncePerChange(t *testing.T) {
	r := builtCI(t, CILocal)
	r.testsRunning, r.testsLog = true, ""
	run(r.env, cmdTick)
	logPath := r.testLog(t)
	if got := r.eventDetails(t, eventLocalTestsStarted); len(got) != 1 || !strings.Contains(got[0], "log="+logPath) {
		t.Fatalf("started %v", got)
	}
	appendLog(t, logPath, "ok  \tfactory/a\t1.0s\n")
	run(r.env, cmdTick)
	run(r.env, cmdTick)
	appendLog(t, logPath, "FAIL\tfactory/b\t2.0s\n?   \tfactory/c\t[no test files]\n")
	run(r.env, cmdTick)
	got := r.eventDetails(t, eventLocalTestsProgress)
	if len(got) != 2 || !strings.Contains(got[0], "packages=1 failed=-") || !strings.Contains(got[1], "packages=3 failed=factory/b") ||
		!strings.Contains(got[1], "elapsed=0s") {
		t.Fatalf("progress %v", got)
	}
	if st, _ := r.runState(t); st != string(RunGating) {
		t.Fatalf("state %s", st)
	}
}

// HM-76: a red run names its failing packages and tests and the log in the event, the incident and the builder's
// prompt.
func TestARedLocalRunNamesTheFailingPackageTestAndLog(t *testing.T) {
	r := builtCI(t, CILocal)
	r.testsCode, r.testsLog = 1, "--- FAIL: TestX (0.00s)\n    x_test.go:9: want 2\nFAIL\tfactory/x\t0.1s\nok  \tfactory/y\t1s\n"
	run(r.env, cmdTick)
	logPath := r.testLog(t)
	run(r.env, cmdTick)
	run(r.env, cmdTick)
	got := r.eventDetails(t, eventLocalTestsFailed)
	if len(got) != 1 || !strings.Contains(got[0], "packages=factory/x tests=TestX log="+logPath) {
		t.Fatalf("failed events %v", got)
	}
	var detail string
	r.state(t).State.QueryRow("SELECT detail FROM incidents WHERE cause=?", string(CauseLocalTestsFailed)).Scan(&detail)
	if !strings.Contains(detail, `"failed_packages":["factory/x"]`) || !strings.Contains(detail, `"failed_tests":["TestX"]`) {
		t.Fatalf("incident detail %s", detail)
	}
	if last := r.prompts[len(r.prompts)-1]; !strings.Contains(last, "failing: TestX") || !strings.Contains(last, logPath) {
		t.Fatalf("prompt %q", last)
	}
}

// HM-76: a run with no result after localTestsStaleAfter is an error (warning, retried), not a 3-hour wait; before
// that it is waited for.
func TestALocalRunWithNoResultIsAnErrorAfterTheStaleLimit(t *testing.T) {
	r := builtCI(t, CILocal)
	r.testsRunning = true
	run(r.env, cmdTick)
	logPath := r.testLog(t)
	old := fixedNow.Add(-localTestsStaleAfter + time.Minute)
	os.Chtimes(logPath, old, old)
	run(r.env, cmdTick)
	if n := r.incidents(t, CauseLocalTestsError); n != 0 {
		t.Fatalf("errors before the limit: %d", n)
	}
	old = fixedNow.Add(-localTestsStaleAfter - time.Minute)
	os.Chtimes(logPath, old, old)
	run(r.env, cmdTick)
	if n := r.incidents(t, CauseLocalTestsError); n != 1 {
		t.Fatalf("errors after the limit: %d", n)
	}
}

// localTestsStaleAfter is the default of workflow_tests_stale_min (HM-174).
var localTestsStaleAfter = time.Duration(hm.BuiltinInt(nil, hm.BIWorkflowTestsStale)) * time.Minute
