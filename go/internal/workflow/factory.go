package workflow

import "factory/go/internal/hm"

// Factory is everything the engine asks of the Go runner, typed (it replaces the old string calls of `factory ...`).
// hmFactory (hmfactory.go) implements it over package hm; tests use a typed fake where the runner is not needed.
type Factory interface {
	// HeadIn reports whether commit sha is HEAD or an ancestor of HEAD in the checkout dir.
	HeadIn(dir, sha string) bool
	// Projects lists the runner's projects.
	Projects() ([]hm.Project, error)
	// NewStory files the story's goal in project and returns its id.
	NewStory(project, title, intent, criteria string) (string, error)
	// AddStoryTask files the story's one task, in status in_progress so upstream never dispatches it.
	AddStoryTask(goal, title, spec, acceptance string) (string, error)
	// Prepare makes or refreshes the task's clone on its work branch and records both on the task.
	Prepare(task string) (clone, branch string, err error)
	// SetBudget raises the task's budget to usd on the owner's words.
	SetBudget(task string, usd float64, ownerWords string) error
	// TsrLink records that the Taskosaur key belongs to goal (kind hm.TsrKindStory or hm.TsrKindChild).
	TsrLink(key, goal, kind string, est hm.TsrEstimate) error
	// PriceWriteBack writes the run's real price to its Taskosaur key (hm.ForkPriceWriteBack, HM-150).
	PriceWriteBack(task string)
	// StartAllowed is the factory's estimate rule for the goal's links (hm.ForkGoalStartAllowed, HM-148).
	StartAllowed(goal string) (bool, string)
	// Slot is why no new builder may start for the task's project now ("" = it may).
	Slot(task string) string
	// Start starts (or, with l.Resume, resumes) a session of the task that has no upstream run, with the task's session
	// environment and the runner's model when l leaves them empty; it returns the session id.
	Start(task string, l hm.Launch) (string, error)
	// Alive reports whether the named session is live; known is false when the terminals could not be listed.
	Alive(name string) (alive, known bool)
	// Idle reports whether the named session is live and waiting for input (idle or done); known as for Alive.
	Idle(name string) (idle, known bool)
	// SessionOf is the newest session id upstream recorded for the agent name on the task, "" when none.
	SessionOf(task, name string) string
	// Checkout is the task's clone, work branch and base branch.
	Checkout(task string) (clone, branch, base string, err error)
	// Git runs git in dir and returns its trimmed output; a non-zero exit is an error with git's message.
	Git(dir string, args ...string) (string, error)
	// Prompt types text into the named session.
	Prompt(name, text string) error
	// Close ends the named session.
	Close(name string)
	// LastText is the last assistant text of the session's transcript.
	LastText(sid string) string
	// OpenPR is the open pull request of the task's work branch and its head SHA ("" when none is open).
	OpenPR(task string) (url, head string, err error)
	// MergeSHA is the merge commit of the task's merged upstream run, "" when it has none.
	MergeSHA(task string) string
	// TestCommand is the argv of the local tests of the task's clone: the project's gate command when it has one, else
	// the runner's own affected run against origin/base.
	TestCommand(task, dir, base string) ([]string, error)
	// Detach starts argv in dir in its own session: its output goes to logPath, then its exit code to rcPath.
	Detach(dir, logPath, rcPath string, argv []string) error
	// MainRun is the state of the base branch's push run: green, red, pending, none or unknown.
	MainRun(task, dir, base string) string
	// Tier is the risk tier of origin/base..head in dir ("" when it cannot be decided).
	Tier(task, dir, base, head string) string
	// MergeCommit makes the merge commit of HEAD onto origin/base in dir (HEAD's tree), with the factory's no-reply
	// identity, and returns its SHA.
	MergeCommit(task, dir, base, title, body string) (string, error)
	// Push pushes sha to the base branch with plain git from the owner's process, hooks on.
	Push(dir, sha, base string) error
	// Landed records a merge without a pull request: the task done and a merged event in upstream's form.
	Landed(task, sha, note string) error
	// Halted reports whether the factory is halted; GoalHeld whether the goal is paused or stopped.
	Halted() bool
	GoalHeld(goal string) bool
	// ReviewNote is the fork's note for a session while the /code-review step is off ("" while it is on).
	ReviewNote() string
	// Handoff gives the task's PR head to upstream's gate (TaskReview).
	Handoff(task, head string) (string, error)
	// RunState is the state of the task's upstream run, "" when it has none.
	RunState(task string) (string, error)
	// Done reports whether the task is done.
	Done(task string) (bool, error)
	// Ask files a question for the boss about the task.
	Ask(task, question string) error
	// Alert tells the owner.
	Alert(title, text string) error
	// Event writes one row of the runner's event log.
	Event(actor, entity, id, action, detail string) error
	// LastAction is the newest of actions logged for entity/id, "" when none is.
	LastAction(entity, id string, actions ...string) string
	// Cfg is a runner setting (its default when unset).
	Cfg(key string) string
	// GoalStatus is the goal's status, "" when it cannot be read.
	GoalStatus(goal string) string
	// TaskPR is the task's pull request, "" when it has none.
	TaskPR(task string) string
	// Role is the agents row's role of name, "" when there is none.
	Role(name string) string
	// InstalledBuild is the installed runner revision, "" when no build record exists.
	InstalledBuild() string
}
