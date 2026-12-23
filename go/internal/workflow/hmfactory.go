package workflow

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"syscall"

	"factory/go/internal/hm"
)

// storyPriority is the priority of the story's task row (it is never dispatched, so the value only sorts lists).
const storyPriority = 1

// taskStatusDone is tasks.status of a finished task (upstream has no constant for it).
const taskStatusDone = "done"

// noDeps is tasks.depends_on of a story task.
const noDeps = "[]"

// askToBoss is hm.Ask.To of the engine's escalations.
const askToBoss = hm.BossName

// newRunner opens the runner with its real tools; a test gives it stubbed ones.
var newRunner = func(env hm.Env) (*hm.Runner, error) { return hm.NewRunner(env, io.Discard) }

// HeadIn reports whether commit sha is HEAD or an ancestor of HEAD in the checkout dir.
func (f hmFactory) HeadIn(dir, sha string) bool {
	code, _, _ := f.r.Tools.Git(dir, "merge-base", "--is-ancestor", sha, "HEAD")
	return code == 0
}

func (f hmFactory) Idle(name string) (bool, bool) {
	list, ok := hm.Terminals(f.r.Tools)
	for _, t := range list {
		if ok && t.Name == name && hm.ForkAlive(list, ok, name) {
			return t.Status == hcStatusIdle || t.Status == hcStatusDone, true
		}
	}
	return false, ok
}

// Terminal statuses of a session waiting for input.
const (
	hcStatusIdle = "idle"
	hcStatusDone = "done"
)

func (f hmFactory) SessionOf(task, name string) string {
	ss, err := f.s.Sessions(task)
	if err != nil {
		return ""
	}
	sid := ""
	for _, s := range ss { // oldest first: the last match is the newest
		if s.Agent == name {
			sid = s.SID
		}
	}
	return sid
}

func (f hmFactory) Checkout(task string) (string, string, string, error) {
	t, err := f.s.Task(task)
	if err != nil {
		return "", "", "", err
	}
	if t.Worktree == "" {
		return "", "", "", fmt.Errorf("task %s has no clone yet", task)
	}
	branch := t.Branch
	if branch == "" {
		branch = f.r.ForkWorkBranch(t)
	}
	return t.Worktree, branch, t.Base, nil
}

func (f hmFactory) Git(dir string, args ...string) (string, error) {
	code, out, errs := f.r.Tools.Git(dir, args...)
	if code != 0 {
		return "", fmt.Errorf("git %s: exit %d: %s", strings.Join(args, " "), code, strings.TrimSpace(errs))
	}
	return strings.TrimSpace(out), nil
}

// hmFactory is the Factory of the Go runner: package hm in-process, never its CLI.
type hmFactory struct {
	r *hm.Runner
	s *hm.SQLite
}

// newHMFactory opens the runner of env; close releases its database.
func newHMFactory(env hm.Env) (Factory, func(), error) {
	r, err := newRunner(env)
	if err != nil {
		return nil, nil, err
	}
	s, ok := r.Store.(*hm.SQLite)
	if !ok {
		return nil, nil, errors.New("workflow: the runner has no SQLite store")
	}
	return hmFactory{r: r, s: s}, func() { s.Close() }, nil
}

func (f hmFactory) Projects() ([]hm.Project, error) { return f.s.Projects() }

func (f hmFactory) NewStory(project, title, intent, criteria string) (string, error) {
	return f.s.NewGoal(project, title, intent, criteria, storyPriority)
}

func (f hmFactory) SetBudget(task string, usd float64, ownerWords string) error {
	f.r.OwnerWords = ownerWords
	defer func() { f.r.OwnerWords = "" }()
	return f.r.SetTaskBudget(task, usd)
}

func (f hmFactory) TsrLink(key, goal, kind string, est hm.TsrEstimate) error {
	return f.s.ForkTsrLinkEstimated(key, goal, "", kind, &est)
}

func (f hmFactory) PriceWriteBack(task string) { f.r.ForkPriceWriteBack(task) }

func (f hmFactory) StartAllowed(goal string) (bool, string) { return f.r.ForkGoalStartAllowed(goal) }

func (f hmFactory) AddStoryTask(goal, title, spec, acceptance string) (string, error) {
	return f.s.AddTask(goal, title, spec, acceptance, hm.WorkflowTaskStatus, noDeps, storyPriority)
}

func (f hmFactory) Prepare(task string) (string, string, error) {
	t, err := f.s.Task(task)
	if err != nil {
		return "", "", err
	}
	branch := f.r.ForkWorkBranch(t)
	clone, err := f.r.Clone(t, branch)
	if err != nil {
		return "", "", err
	}
	return clone, branch, f.s.TaskClone(task, clone, branch)
}

func (f hmFactory) Slot(task string) string {
	t, err := f.s.Task(task)
	if err != nil {
		return err.Error()
	}
	return f.r.ForkSlot(t.Project)
}

// builderRisky picks the runner's risk_model for engine sessions: a story run is several children of work.
const builderRisky = true

func (f hmFactory) Start(task string, l hm.Launch) (string, error) {
	t, err := f.s.Task(task)
	if err != nil {
		return "", err
	}
	if l.Model == "" {
		if l.Model, l.Effort, err = f.r.ModelFor(builderRisky); err != nil {
			return "", err
		}
	}
	if l.Env == nil {
		l.Env = f.r.ForkTaskEnv(&hm.Run{Task: t.ID, Goal: t.Goal, Project: t.Project, Repo: t.GHRepo, Base: t.Base,
			Worktree: l.Cwd, Branch: t.Branch, Agent: l.Name})
	}
	return f.r.ForkStartSession(t.ID, t.Goal, t.Project, l)
}

func (f hmFactory) Alive(name string) (bool, bool) {
	list, ok := hm.Terminals(f.r.Tools)
	return hm.ForkAlive(list, ok, name), ok
}

func (f hmFactory) Prompt(name, text string) error { return f.r.Prompt(name, text) }

func (f hmFactory) Close(name string) { f.r.Close(name) }

func (f hmFactory) LastText(sid string) string { return f.r.ForkLastText(sid) }

func (f hmFactory) Handoff(task, head string) (string, error) { return f.r.TaskReview(task, head) }

func (f hmFactory) OpenPR(task string) (string, string, error) { return f.r.ForkStoryPR(task) }

// MergeSHA is the merged upstream run's merge commit; a run landed without a pull request has no upstream run, and its
// merged event carries the full SHA.
func (f hmFactory) MergeSHA(task string) string {
	if run, err := f.s.Run(task); err == nil && run != nil && run.State == hm.Merged {
		return run.MergeSHA
	}
	if m := landedSHARE.FindStringSubmatch(f.s.ForkLastEventDetail(taskEntity, task, eventMerged)); m != nil {
		return m[1]
	}
	return ""
}

// Names the landing uses on this machine.
const (
	shell          = "bash"
	shellCmdFlag   = "-c"
	affectedCmd    = "affected"
	originRef      = "origin/"
	envInvocation  = "INVOCATION_ID" // set by systemd for a unit's processes
	envFactoryHome = "FACTORY_HOME"
	gitEnvPrefix   = "GIT_"
	// the base run's states (ForkMainRun)
	mainGreen   = "green"
	mainRed     = "red"
	mainUnknown = "unknown"
)

// agentEnvVars mark an agent session; the landing runs without them, as the owner.
var agentEnvVars = []string{"FACTORY_AGENT", "FACTORY_ROLE", "CLAUDECODE", "HERDR_PANE_ID"}

var landedSHARE = regexp.MustCompile(`^@([0-9a-f]{40})\b`)

func (f hmFactory) TestCommand(task, dir, base string) ([]string, error) {
	t, err := f.s.Task(task)
	if err != nil {
		return nil, err
	}
	if cmd, _ := f.r.ForkProjectGate(t.Project); cmd != "" {
		return []string{shell, shellCmdFlag, cmd}, nil
	}
	self, err := hm.SelfBinary()
	if err != nil {
		return nil, err
	}
	return []string{self, affectedCmd, "--root", dir, "--base", originRef + base, "--run"}, nil
}

// detachedScript runs "$@", writes its output to $LOG and then its exit code to $RC (through a temporary name, so a
// reader never sees half a file).
const detachedScript = `"$@" > "$LOG" 2>&1; echo $? > "$RC.tmp" && mv "$RC.tmp" "$RC"`

func (f hmFactory) Detach(dir, logPath, rcPath string, argv []string) error {
	env := append(ownerEnv(), "LOG="+logPath, "RC="+rcPath)
	args := append([]string{shellCmdFlag, detachedScript, affectedCmd}, argv...)
	if os.Getenv(envInvocation) != "" {
		// a child would be killed with the tick's unit (KillMode=control-group): give it its own transient unit; a
		// unit gets the manager's environment, so pass what the tests need
		unit := []string{"--user", "--collect", "--quiet", "--working-directory=" + dir}
		for _, kv := range env {
			switch kv[:strings.IndexByte(kv+"=", '=')] {
			case "PATH", "HOME", envFactoryHome, "LOG", "RC":
				unit = append(unit, "--setenv="+kv)
			}
		}
		return exec.Command("systemd-run", append(append(unit, "--", shell), args...)...).Run()
	}
	cmd := exec.Command(shell, args...)
	cmd.Dir, cmd.Env = dir, env
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // its own session: it outlives this process
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func (f hmFactory) MainRun(task, dir, base string) string {
	t, err := f.s.Task(task)
	if err != nil {
		return mainUnknown
	}
	return f.r.ForkMainRun(t.GHRepo, dir, base)
}

func (f hmFactory) Tier(task, dir, base, head string) string {
	t, err := f.s.Task(task)
	if err != nil {
		return ""
	}
	return f.r.ForkTier(t.Project, dir, base, head)
}

func (f hmFactory) MergeCommit(task, dir, base, title, body string) (string, error) {
	env := ownerEnv()
	for k, v := range f.r.ForkTaskEnv(&hm.Run{Task: task}) {
		if strings.HasPrefix(k, gitEnvPrefix) { // the no-reply author and committer
			env = append(env, k+"="+v)
		}
	}
	return plainGit(dir, env, "commit-tree", "HEAD^{tree}", "-p", originRef+base, "-p", "HEAD", "-m", title, "-m", body)
}

func (f hmFactory) Push(dir, sha, base string) error {
	_, err := plainGit(dir, ownerEnv(), pushArgs(sha, base)...)
	return err
}

func (f hmFactory) Landed(task, sha, note string) error {
	if err := f.s.TaskStatus(task, taskStatusDone, note); err != nil {
		return err
	}
	return f.s.Event(ActorEngine, taskEntity, task, eventMerged, fmt.Sprintf("@%s by=%s: %s", sha, Bin, note))
}

// pushArgs is the landing push: a plain fast-forward of the base, hooks on (no hooks-off option, no --no-verify), so
// the clone's pre-push check runs; never --force.
func pushArgs(sha, base string) []string {
	return []string{"push", "origin", sha + ":refs/heads/" + base}
}

// plainGit runs git in dir with env and the user's own git configuration and hooks (the runner's git turns hooks off).
func plainGit(dir string, env []string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %v: %s", args[0], err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

// ownerEnv is this process's environment without any agent identity or GIT_ variable: the landing runs as the owner.
func ownerEnv() []string {
	var out []string
	for _, kv := range os.Environ() {
		k := kv[:strings.IndexByte(kv+"=", '=')]
		if strings.HasPrefix(k, gitEnvPrefix) || slices.Contains(agentEnvVars, k) {
			continue
		}
		out = append(out, kv)
	}
	return out
}

func (f hmFactory) Halted() bool { return f.r.ForkHalted() != nil }

func (f hmFactory) GoalHeld(goal string) bool {
	h, err := f.s.ForkHold(hm.HoldScopeGoal, goal)
	return err != nil || h != nil // an unreadable hold counts as held: nothing starts on a guess
}

func (f hmFactory) ReviewNote() string { return f.r.ForkKickoffNote() }

func (f hmFactory) RunState(task string) (string, error) {
	run, err := f.s.Run(task)
	if err != nil || run == nil {
		return "", err
	}
	return run.State, nil
}

func (f hmFactory) Done(task string) (bool, error) {
	t, err := f.s.Task(task)
	if err != nil {
		return false, err
	}
	return t.Status == taskStatusDone, nil
}

func (f hmFactory) Ask(task, question string) error {
	_, err := f.r.AskAdd(hm.Ask{Task: task, Question: question, AskedBy: ActorEngine, To: askToBoss})
	return err
}

func (f hmFactory) Alert(title, text string) error {
	_, err := f.r.Alert(title, text)
	return err
}

func (f hmFactory) Event(actor, entity, id, action, detail string) error {
	return f.s.Event(actor, entity, id, action, detail)
}

func (f hmFactory) LastAction(entity, id string, actions ...string) string {
	return f.s.ForkLastAction(entity, id, actions...)
}

func (f hmFactory) Cfg(key string) string { return f.s.Cfg(key) }

func (f hmFactory) GoalStatus(goal string) string {
	g, err := f.s.Goal(goal)
	if err != nil || g == nil {
		return ""
	}
	return g.Status
}

func (f hmFactory) TaskPR(task string) string {
	t, err := f.s.Task(task)
	if err != nil || t == nil {
		return ""
	}
	return t.PRURL
}

func (f hmFactory) Role(name string) string { return f.s.AgentRole(name) }

func (f hmFactory) InstalledBuild() string { return hm.ForkInstalledBuild(f.r.Env) }
