package hm

// HM-135: the bridge the fork's story-run engine (go/internal/workflow, binary hivemill-workflow) uses into the runner.
// The engine builds a story with sessions it starts itself, under a task in status in_progress that has no run record,
// then hands the PR head to TaskReview (github mode). Everything here is a one-line export of an unexported runner
// function, so no upstream file changes; fork_workflow_test.go pins the runner behaviour the engine relies on.
// docs/workflow-engine.md lists what each export relies on.

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Launch roles, session roles and names of the engine's sessions.
const (
	// WorkflowLaunchBuilder is the builder's launch role: upstream's task settings, guard role coder.
	WorkflowLaunchBuilder = "task"
	// WorkflowLaunchReviewer is a child reviewer's launch role: upstream's read-only judge settings, guard role reviewer.
	WorkflowLaunchReviewer = "task-judge"
	// WorkflowSessReview is the reviewer's session role: coding spend, not the judge's budget.
	WorkflowSessReview = "story-review"
	// WorkflowTaskStatus is the story task's status while the engine builds: upstream dispatches only todo tasks.
	WorkflowTaskStatus = "in_progress"

	workflowBuilderPrefix  = "claude-coder-"
	workflowBuilderSuffix  = "-a7"
	workflowReviewerPrefix = "claude-story-review-"
	workflowReviewerRound  = "-r"
)

// Engine settings (group "Workflow engine" on the settings page).
const (
	WorkflowEngineKey   = "workflow_engine"
	WorkflowCIKey       = "workflow_ci"
	WorkflowReviewerKey = "workflow_reviewer_session"

	WorkflowEngineOff = forkSwitchOff
	WorkflowEngineOn  = forkSwitchOn

	WorkflowCIGitHub = "github"
	WorkflowCILocal  = "local"
	WorkflowCINone   = "none"

	WorkflowReviewerFresh = "fresh"
	WorkflowReviewerKeep  = "keep"

	forkGroupWorkflow = "Workflow engine"
)

func init() {
	Defaults[WorkflowEngineKey] = WorkflowEngineOff
	Defaults[WorkflowCIKey] = WorkflowCIGitHub
	Defaults[WorkflowReviewerKey] = WorkflowReviewerFresh
	ForkRegisterSetting(ForkSetting{Key: WorkflowEngineKey, Group: forkGroupWorkflow, Label: "Story-run engine",
		Help: "On: the hivemill-workflow timer runs Taskosaur stories child by child. Off: its tick does nothing.", Kind: ForkSwitch})
	ForkRegisterSetting(ForkSetting{Key: WorkflowCIKey, Group: forkGroupWorkflow, Label: "How a story finishes",
		Help: "GitHub: a pull request through the gate, CI, judge and merge. Local: the project's tests here, then a direct landing. None: a direct landing without tests.",
		Kind: ForkChoice, Options: []ForkOption{{WorkflowCIGitHub, "GitHub pull request"}, {WorkflowCILocal, "Local tests, then land"}, {WorkflowCINone, "Land without tests"}}})
	ForkRegisterSetting(ForkSetting{Key: WorkflowReviewerKey, Group: forkGroupWorkflow, Label: "Child reviewer session",
		Help: "Fresh: a new reviewer for every child and round. Keep: the last reviewer is resumed.",
		Kind: ForkChoice, Options: []ForkOption{{WorkflowReviewerFresh, "Fresh each time"}, {WorkflowReviewerKeep, "Keep and resume"}}})
}

// WorkflowBuilderName is the builder's agent name: the one TaskReview gives the run's agent, so a judge REJECT or a red
// CI after the handoff resumes this same session.
func WorkflowBuilderName(task string) string {
	return workflowBuilderPrefix + strings.ToLower(task) + workflowBuilderSuffix
}

// WorkflowReviewerName is the reviewer of one child in one round; it cannot push (the guard's coder names start
// with coder-t-).
func WorkflowReviewerName(child string, round int) string {
	return workflowReviewerPrefix + strings.ToLower(child) + workflowReviewerRound + strconv.Itoa(round)
}

// ForkStartSession starts an engine session for a task that has no run: the run record it passes is never saved, it
// only lets the session's agents row carry the goal and its prompts be saved under the task. It returns the session id.
func (r *Runner) ForkStartSession(task, goal, project string, l Launch) (string, error) {
	return r.StartSession(&Run{Task: task, Goal: goal, Project: project, Agent: l.Name, Worktree: l.Cwd, Model: l.Model, Effort: l.Effort}, l)
}

// ForkCloseWorkflowSessions closes the engine's live sessions of goal ("" = of every goal): the builders and child
// reviewers it started under story tasks that have no active upstream run (a handed-off run's builder is stopped by
// Stop, as any run). The fork's goal pause and stop and its halt call it (HM-143); it returns the names closed.
func (r *Runner) ForkCloseWorkflowSessions(goal string) []string {
	s, err := r.forkSQLite()
	if err != nil {
		return nil
	}
	rows, err := s.db.Query(`SELECT a.name, COALESCE(a.task_id, '') FROM agents a JOIN tasks t ON t.id = a.task_id
		WHERE a.status='live' AND t.status=? AND (?='' OR a.goal_id=?) AND (a.name LIKE ? OR a.name LIKE ?) ORDER BY a.name`,
		WorkflowTaskStatus, goal, goal, workflowBuilderPrefix+"%"+workflowBuilderSuffix, workflowReviewerPrefix+"%")
	if err != nil {
		return nil
	}
	type live struct{ name, task string }
	var found []live
	for rows.Next() {
		var x live
		if rows.Scan(&x.name, &x.task) == nil {
			found = append(found, x)
		}
	}
	rows.Close()
	var closed []string
	for _, x := range found {
		if run, err := s.Run(x.task); err == nil && run != nil && Active(run.State) {
			continue
		}
		r.Close(x.name)
		closed = append(closed, x.name)
	}
	return closed
}

// ForkTaskEnv is the environment of a task session: noreply identity, scrub terms, the run marker.
func (r *Runner) ForkTaskEnv(run *Run) map[string]string { return r.taskEnv(run) }

// ForkAlive reports whether the listed terminal name is a live agent session.
func ForkAlive(list []Terminal, ok bool, name string) bool { return alive(list, ok, name) }

// ForkSlot is why no new engine builder may start now ("" = it may): usage caps, the drains, max_concurrent.
func (r *Runner) ForkSlot(project string) string {
	c := r.ReadCaps(time.Now())
	if why := c.DispatchBlock(r.Store, project); why != "" {
		return why
	}
	if r.Draining() || r.ProjectDraining(project) {
		return "draining"
	}
	return r.runCapBlock()
}

// ForkWorkBranch is the task's work branch, the one TaskReview looks for.
func (r *Runner) ForkWorkBranch(t *Task) string { return r.workBranch(t) }

// ForkStoryPR is the open PR of the task's work branch and its head ("" when none is open).
func (r *Runner) ForkStoryPR(id string) (string, string, error) {
	t, err := r.Store.Task(id)
	if err != nil {
		return "", "", err
	}
	url := r.findPR(&Run{Repo: t.GHRepo, Branch: r.workBranch(t)}, t)
	if url == "" {
		return "", "", nil
	}
	pr, err := PRView(r.Tools, url)
	if err != nil || pr.State != "OPEN" {
		return "", "", err
	}
	return url, pr.HeadRefOid, nil
}

// ForkReviewGate sets the gate TaskReview runs in place of EvalGate (nil: EvalGate again). For the workflow engine's
// tests, as upstream's own TaskReview tests set reviewGate: the full gate needs a real clone and the project's gate.
func (r *Runner) ForkReviewGate(g func(*Run) *GateRecord) { r.reviewGate = g }

// ForkKickoffNote is the fork's note for a session while the /code-review step is off ("" while it is on).
func (r *Runner) ForkKickoffNote() string { return r.forkKickoffNote() }

// ForkFindPR is the open PR of the run's branch, "" when none.
func (r *Runner) ForkFindPR(run *Run, t *Task) string { return r.findPR(run, t) }

// ForkProjectGate is the project's own gate command and its time limit ("" = none).
func (r *Runner) ForkProjectGate(project string) (string, time.Duration) {
	return r.projectGate(project)
}

// ForkMainRun is the state of the base branch's push run on GitHub.
func (r *Runner) ForkMainRun(slug, wt, base string) string { return r.mainRun(slug, wt, base) }

// ForkTier is the risk tier of base..head.
func (r *Runner) ForkTier(project, wt, base, head string) string {
	return r.tierOf(project, wt, base, head)
}

// ForkTaskBudgetReason is why the task is over its budget ("" = it is not).
func (r *Runner) ForkTaskBudgetReason(task string) string { return r.taskBudgetReason(task) }

// ForkLastText is the last assistant text of the session's transcript, "" when there is none.
func (r *Runner) ForkLastText(sid string) string {
	paths, _ := filepath.Glob(filepath.Join(r.Env.UserHome, ".claude", "projects", "*", sid+".jsonl"))
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		text := transcriptText(f)
		f.Close()
		if text != "" {
			return text
		}
	}
	return ""
}

// ForkTestsRan is how many tests a test log reports as run (upstream's gate count; zero is a failure).
func ForkTestsRan(text string) int {
	n := 0
	for _, m := range ranRe.FindAllStringSubmatch(text, -1) {
		v, _ := strconv.Atoi(m[1] + m[2])
		n += v
	}
	return n
}

// ForkInstalledBuild is the installed hivemill revision from build.json, "" when there is none (tests, dev).
func ForkInstalledBuild(e Env) string {
	rec, err := readBuildRecord(e.StateDir())
	if err != nil {
		return ""
	}
	return rec.Installed
}

// ForkLastEventDetail is the detail of the newest event of entity/id with action, "" when there is none.
func (s *SQLite) ForkLastEventDetail(entity, id, action string) string {
	var detail string
	_ = s.db.QueryRow(`SELECT COALESCE(detail, '') FROM events WHERE entity=? AND entity_id=? AND action=? ORDER BY id DESC LIMIT 1`,
		entity, id, action).Scan(&detail)
	return detail
}

// ForkLastAction is the newest of actions logged for entity/id ("" when none is): LastEvent reads only task rows.
func (s *SQLite) ForkLastAction(entity, id string, actions ...string) string {
	if len(actions) == 0 {
		return ""
	}
	args := []any{entity, id}
	for _, a := range actions {
		args = append(args, a)
	}
	var action string
	_ = s.db.QueryRow(`SELECT action FROM events WHERE entity=? AND entity_id=? AND action IN (?`+strings.Repeat(",?", len(actions)-1)+
		`) ORDER BY id DESC LIMIT 1`, args...).Scan(&action)
	return action
}
