// Package workflow is the story-run engine on the Go runner (docs/workflow-engine.md, story HM-134): it runs a
// Taskosaur story with one builder, a review per child and one finish (github, local or none). It keeps its own state in
// workflow.db under the runner's state folder and reaches the runner only through the typed Factory (factory.go).
package workflow

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"factory/go/internal/hm"
	_ "modernc.org/sqlite" // pure-Go SQLite driver, as hm
)

// RunState is runs.state.
type RunState string

// ChildState is children.state.
type ChildState string

const (
	RunNew      RunState = "new"
	RunStarting RunState = hm.WorkflowRunStarting // goal made, builder not started yet
	RunBuilding RunState = hm.WorkflowRunBuilding
	RunBlocked  RunState = hm.WorkflowRunBlocked
	RunBuilt    RunState = hm.WorkflowRunBuilt
	RunFailed   RunState = hm.WorkflowRunFailed // start stopped part-way; see the incident
	// After every child is reviewed: the builder opens the one PR and the factory's gate merges it. Each finish step is
	// a state of its own, so a step that succeeded is never repeated after a failure later on (the done_step counter).
	RunMerging    RunState = hm.WorkflowRunMerging    // the builder was told to open the PR; the factory's gate has it
	RunGating     RunState = hm.WorkflowRunGating     // CI mode local (HM-54): the branch head's affected tests run on this machine
	RunLanding    RunState = hm.WorkflowRunLanding    // CI mode local or none (HM-54): merging the branch into the base and pushing
	RunLinking    RunState = hm.WorkflowRunLinking    // merged: linking commits (idempotent in Taskosaur)
	RunReporting  RunState = hm.WorkflowRunReporting  // commenting on the story (once)
	RunClosing    RunState = hm.WorkflowRunClosing    // moving children, then stories, to Done
	RunAnnouncing RunState = hm.WorkflowRunAnnouncing // telling the boss (once)
	RunDone       RunState = hm.WorkflowRunDone
	RunCancelled  RunState = hm.WorkflowRunCancelled // the run's goal was cancelled in the factory; its stories may start again

	ChildTodo      ChildState = "todo"
	ChildInReview  ChildState = "in_review"              // built; waiting for a reviewer
	ChildReviewing ChildState = "reviewing"              // a reviewer is on it
	ChildReviewed  ChildState = hm.WorkflowChildReviewed // passed
	ChildFixing    ChildState = hm.WorkflowChildFixing   // changes requested; back with the builder
	ChildStuck     ChildState = hm.WorkflowChildStuck    // MaxFixRounds reached; the run waits for hivemill-workflow resume
	ChildBlocked   ChildState = hm.WorkflowChildBlocked
	ChildReported  ChildState = hm.WorkflowChildReported // merged; its story's closing comment is posted (so a retry skips that story)
	ChildDone      ChildState = hm.WorkflowChildDone     // merged and Done in Taskosaur
)

// Limits by convergence (owner decision of 2026-11-13); cost is never a stop.
const (
	ReviewerSessionFresh   = hm.WorkflowReviewerFresh
	ReviewerSessionKeep    = hm.WorkflowReviewerKeep
	cfgReviewerSession     = hm.WorkflowReviewerKey
	defaultReviewerSession = ReviewerSessionFresh
)

// Workflow names (`hivemill-workflow start --workflow`); HM-27 chooses one from size and complexity.
const (
	WorkflowSimple = hm.WorkflowSimple
	WorkflowMedium = hm.WorkflowMedium
	WorkflowHuge   = hm.WorkflowHuge
)

// Workflows lists the accepted names.
var Workflows = []string{WorkflowSimple, WorkflowMedium, WorkflowHuge}

// Kind is incidents.kind: what went wrong, in four classes.
type Kind string

const (
	KindRejection  Kind = hm.WorkflowKindRejection
	KindFailure    Kind = hm.WorkflowKindFailure
	KindWarning    Kind = hm.WorkflowKindWarning
	KindEscalation Kind = hm.WorkflowKindEscalation
)

// Kinds lists every Kind, for validating --kind.
var Kinds = []Kind{KindRejection, KindFailure, KindWarning, KindEscalation}

// Cause is incidents.cause: a short structured reason. Later steps add theirs here.
type Cause string

const (
	CauseEngineError    Cause = "engine-error"
	CauseStartFailed    Cause = "start-failed"    // a start step after the goal was made failed
	CauseSpawnRefused   Cause = "spawn-refused"   // factory spawn of the builder failed
	CauseBuilderBlocked Cause = "builder-blocked" // hivemill-workflow blocked

	CauseReviewChanges          Cause = "review-changes"                 // a reviewer asked for changes; detail holds the notes
	CauseRoundLimit             Cause = "round-limit"                    // MaxFixRounds reached on one child
	CauseSameReason             Cause = "same-reason"                    // a child's changes repeat the previous round's reason (HM-149)
	CauseReviewerEndedSilently  Cause = "reviewer-ended-silently"        // a reviewer ended without hivemill-workflow review
	CauseReviewerResumeFallback Cause = "reviewer-resume-fallback"       // keep mode could not resume; this review ran fresh
	CauseBuilderResumed         Cause = "builder-resumed"                // the builder ended early and was resumed
	CauseBuilderResumeLimit     Cause = "builder-resume-limit"           // MaxBuilderResumes used, no session id, or resume refused
	CauseOwnerResumed           Cause = hm.WorkflowCauseOwnerResumed     // hivemill-workflow resume: the counters of early ends start over
	CauseTaskosaurError         Cause = "taskosaur-error"                // a finish step failed and is retried next tick
	CauseStaleMerging           Cause = "stale-merging"                  // merging with no agent, no PR, no change for StaleMergingAfter
	CauseStartRefused           Cause = "start-refused"                  // hivemill-workflow start refused before anything was made
	CauseBuilderWoken           Cause = "builder-woken"                  // an ended builder resumed to get new work; not limited
	CauseSpawnRetryLimit        Cause = "spawn-retry-limit"              // MaxSpawnRetries refusals in a row for one agent name
	CauseClosedWithoutMerge     Cause = "closed-without-merge"           // the run's task is done with no merged event
	CauseHandoffRefused         Cause = "handoff-refused"                // TaskReview refused the PR head; retried up to MaxHandoffRefusals
	CauseHandoffEnded           Cause = "handoff-ended"                  // the runner's run of the task ended without a merge
	CauseGoalCancelled          Cause = "goal-cancelled"                 // the run's goal is cancelled in the factory: the run is closed
	CausePendingFailed          Cause = "pending-failed"                 // a queued comment, mark or mail failed; retried next tick
	CauseCILocalNotBuilt        Cause = "ci-local-not-built"             // a run in CI mode local reached its end before HM-54 exists (no longer recorded)
	CauseLandRefused            Cause = "land-refused"                   // HM-54: the builder's checkout is dirty or unpushed, or the base moved
	CauseLocalTestsFailed       Cause = hm.WorkflowCauseLocalTestsFailed // HM-54: the affected tests of the branch head failed
	CauseLocalTestsError        Cause = "local-tests-error"              // HM-54: the affected run could not start or ran too long
	CauseLocalTestsLimit        Cause = "local-tests-limit"              // HM-54: MaxLocalTestFailures reached; the run waits for the owner
	CausePushRefused            Cause = "push-refused"                   // HM-54: the push of the merge was refused; retried up to MaxPushRefusals
	CauseBaseRed                Cause = "base-red"                       // local or none: the base branch's push run is red; the landing waits
	CauseTierRefused            Cause = "tier-refused"                   // local or none: the sensitive tier lands only through a pull request
)

// HM-54 limits of the finish without a pull request.
const (
	failedTestsMax = 20 // failing packages and tests named in an event, incident or prompt
)

// CI modes of a run (HM-67): what clears the run's change before it reaches main. Chosen at start (`--ci`) or from
// config workflow_ci, stored on the run, never changed after.
const (
	CIGithub  = hm.WorkflowCIGitHub // one pull request; upstream's gate, CI, judge and merge clear it (TaskReview)
	CILocal   = hm.WorkflowCILocal  // the project's tests on this machine, then the engine lands the branch itself
	CINone    = hm.WorkflowCINone   // no pull request and no tests: the engine lands the branch itself
	cfgCI     = hm.WorkflowCIKey
	defaultCI = CIGithub
)

// CIModes lists the accepted modes, for validating --ci and the config.
var CIModes = []string{CIGithub, CILocal, CINone}

// UserVersion is the PRAGMA user_version of workflow.db. Version 1: runs, run_stories, children, incidents
// (child_commits, pending and counters added by HM-35 before any release). Version 2 (HM-67): runs.ci. Version 3
// (HM-137): the session each run and child is tied to, so a verdict or an early end is read only from the session the
// engine started (runs.builder, runs.builder_sid, children.reviewer, children.reviewer_sid).
const UserVersion = hm.WorkflowStateVersion

// v3Columns are the steps from version 2 to 3: the session columns, then main's queued mails turned into the Go
// runner's actions (a mail to the boss becomes an ask, any other a prompt to that session; HM-139).
var v3Columns = []string{
	"ALTER TABLE runs ADD COLUMN builder TEXT",
	"ALTER TABLE runs ADD COLUMN builder_sid TEXT",
	"ALTER TABLE children ADD COLUMN reviewer TEXT",
	"ALTER TABLE children ADD COLUMN reviewer_sid TEXT",
	"UPDATE pending SET action='" + pendingAsk + "' WHERE action='" + pendingMailV2 + "' AND json_extract(payload, '$.To')='" + hm.BossName + "'",
	"UPDATE pending SET action='" + pendingPrompt + "' WHERE action='" + pendingMailV2 + "'",
}

const schema = hm.WorkflowSchema

// ErrStateVersion means workflow.db is not a database of UserVersion.
var ErrStateVersion = errors.New("workflow: workflow.db has an unexpected user_version")

// StateFile is the engine's database file name, in the runner's state folder (hm.Env.StateDir).
const StateFile = hm.WorkflowStateFile

// StatePath is workflow.db in the state folder stateDir.
func StatePath(stateDir string) string { return filepath.Join(stateDir, StateFile) }

// OpenState opens workflow.db, creating it (mode 0600, schema, UserVersion) when missing, with the runner's pragmas
// (hm.OpenSQLite); a version 1 or 2 file is migrated to 3. Any other user_version, or an unversioned file that already
// holds tables, is refused.
func OpenState(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	if f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600); err == nil {
		f.Close()
	} else if !errors.Is(err, os.ErrExist) {
		return nil, err
	}
	q := url.Values{}
	q.Set("mode", "rw")
	q.Add("_pragma", "busy_timeout(30000)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "foreign_keys(1)")
	d, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Path: path, RawQuery: q.Encode()}).String())
	if err != nil {
		return nil, err
	}
	d.SetMaxOpenConns(1) // one connection, so BEGIN IMMEDIATE below and the statements after it share it
	if err := initState(d); err != nil {
		d.Close()
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return d, nil
}

// initState creates the schema on a new file under a write lock (two first runs cannot both create it), then checks
// user_version.
func initState(d *sql.DB) (err error) {
	if _, err = d.Exec("BEGIN IMMEDIATE"); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			d.Exec("ROLLBACK")
		}
	}()
	var v, tables int
	if err = d.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		return err
	}
	if err = d.QueryRow("SELECT count(*) FROM sqlite_master").Scan(&tables); err != nil {
		return err
	}
	switch {
	case v == 0 && tables == 0:
		if _, err = d.Exec(schema); err != nil {
			return err
		}
		if _, err = d.Exec(fmt.Sprintf("PRAGMA user_version = %d", UserVersion)); err != nil {
			return err
		}
	case v == 1 || v == 2:
		steps := v3Columns
		if v == 1 { // HM-67: runs started before the CI mode existed went through GitHub
			steps = append([]string{"ALTER TABLE runs ADD COLUMN ci TEXT NOT NULL DEFAULT 'github'"}, steps...)
		}
		for _, q := range steps {
			if _, err = d.Exec(q); err != nil {
				return err
			}
		}
		if _, err = d.Exec(fmt.Sprintf("PRAGMA user_version = %d", UserVersion)); err != nil {
			return err
		}
	case v != UserVersion:
		return fmt.Errorf("%w: has %d (%d tables), engine expects %d", ErrStateVersion, v, tables, UserVersion)
	}
	_, err = d.Exec("COMMIT")
	return err
}

// Limits of the engine (owner decision of 2026-11-13; cost is never a stop), config keys since HM-174
// (fork_settings_builtin.go). These are the defaults; the engine reads the live value with e.lim.
var (
	MaxFixRounds          = hm.BuiltinInt(nil, hm.BIWorkflowFixRounds)    // changes results per child before the run stops
	MaxBuilderResumes     = hm.BuiltinInt(nil, hm.BIWorkflowResumes)      // early ends of the builder resumed per run
	MaxSilentReviewerEnds = hm.BuiltinInt(nil, hm.BIWorkflowSilentMax)    // reviewer ends with no result before the run stops
	MaxLocalTestFailures  = hm.BuiltinInt(nil, hm.BIWorkflowTestFails)    // failed affected runs before it stops for the owner
	MaxSpawnRetries       = hm.BuiltinInt(nil, hm.BIWorkflowSpawnRetries) // spawn refusals in a row retried before the engine acts
	MaxPushRefusals       = hm.BuiltinInt(nil, hm.BIWorkflowPushRefusals) // refused landing pushes since the last resume
	MaxHandoffRefusals    = hm.BuiltinInt(nil, hm.BIWorkflowHandoffMax)   // refused handoffs since the last resume
)

// lim is the live value of an int engine limit: the factory's config, else the default.
func (e *Engine) lim(key string) int {
	if e.F == nil {
		return hm.BuiltinInt(nil, key)
	}
	return hm.BuiltinInt(e.F, key)
}

// dur is an int engine setting in unit.
func (e *Engine) dur(key string, unit time.Duration) time.Duration {
	return time.Duration(e.lim(key)) * unit
}
