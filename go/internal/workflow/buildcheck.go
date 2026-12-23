package workflow

import (
	"database/sql"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
	"time"

	"factory/go/internal/hm"
)

// The build check (design section 1): an engine built from another commit than the installed runner would write
// upstream run records with old code, so it does nothing until the two match.
const (
	buildAlertTitle   = "hivemill-workflow-build"
	buildAlertCounter = "build-alert" // counters.name, goal_id buildAlertGoal: unix time of the last alert
	buildAlertGoal    = ""
	vcsRevisionKey    = "vcs.revision"
)

// ownRevision is the commit this binary was built from, "" when the build has none (go test, go run). A variable for
// tests.
var ownRevision = func() string {
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			if s.Key == vcsRevisionKey {
				return s.Value
			}
		}
	}
	return ""
}()

// buildMismatch is why the engine must not act ("" = it may): both revisions known and different. Either may be
// abbreviated, so a prefix matches. A missing build record (tests, dev) or an unknown own revision skips the check.
func (e *Engine) buildMismatch() string {
	installed := e.F.InstalledBuild()
	if installed == "" || ownRevision == "" || strings.HasPrefix(installed, ownRevision) || strings.HasPrefix(ownRevision, installed) {
		return ""
	}
	return fmt.Sprintf("hivemill-workflow is built from %s, the installed runner from %s: rebuild the engine", short(ownRevision), short(installed))
}

func short(sha string) string { return sha[:min(len(sha), 12)] }

// checkWrite refuses a writing command (exit 2) while the build check fails.
func (e *Engine) checkWrite() error {
	if why := e.buildMismatch(); why != "" {
		return usageError{why}
	}
	return nil
}

// alertBuild tells the owner why tick does nothing, at most once per buildAlertEvery.
func (e *Engine) alertBuild(why string) error {
	now := e.Now()
	var last int64
	err := e.State.QueryRow("SELECT value FROM counters WHERE goal_id=? AND name=?", buildAlertGoal, buildAlertCounter).Scan(&last)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err == nil && now.Sub(time.Unix(last, 0)) < e.dur(hm.BIWorkflowBuildAlert, time.Minute) {
		return nil
	}
	if err := e.F.Alert(buildAlertTitle, why); err != nil {
		return err
	}
	_, err = e.State.Exec(`INSERT INTO counters(goal_id, name, value) VALUES(?, ?, ?)
		ON CONFLICT(goal_id, name) DO UPDATE SET value=excluded.value`, buildAlertGoal, buildAlertCounter, now.Unix())
	return err
}
