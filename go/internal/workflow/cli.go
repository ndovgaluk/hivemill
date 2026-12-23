package workflow

import (
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"factory/go/internal/hm"
)

// Bin is the name of the built engine.
const Bin = "hivemill-workflow"

// Command names.
const (
	cmdVersion   = "version"
	cmdStatus    = "status"
	cmdTick      = "tick"
	cmdIncidents = "incidents"
	cmdStart     = "start"
	cmdProof     = "proof"
	cmdBlocked   = "blocked"
	cmdBuilt     = "built"
	cmdResume    = "resume"
	cmdTsr       = "tsr"
)

// LockFile is the tick's lock, in the state folder.
const LockFile = "workflow.lock"

// devRevision is what version prints for a build without a commit.
const devRevision = "dev"

const usage = "usage: " + Bin + " {version | status [--goal ID] | tick | incidents [--goal ID] [--kind KIND] [--json] |\n" +
	"  start --story KEY [--story KEY ...] [--workflow simple|medium|huge] [--project ID] [--ci github|local|none]\n" +
	"        [--budget USD [--owner-words WORDS]] | proof CHILD | blocked CHILD --reason TEXT | built |\n" +
	"  resume --goal ID [--fresh-builder] | tsr ...}"

// Exit codes, as on main.
const (
	exitOK     = 0
	exitErr    = 1
	exitUsage  = 2
	exitRefuse = 3
)

// newFactory opens the runner; tests replace it.
var newFactory = newHMFactory

// Main runs one engine command and returns its exit code.
func Main(args []string, env hm.Env, now func() time.Time, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return exitUsage
	}
	fail := func(err error) int {
		fmt.Fprintf(stderr, "%s: %v\n", Bin, err)
		var u usageError
		var r errRole
		switch {
		case errors.As(err, &u):
			return exitUsage
		case errors.As(err, &r):
			return exitRefuse
		}
		return exitErr
	}
	cmd, rest := args[0], args[1:]
	fs := flag.NewFlagSet(Bin+" "+cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	var goal, kind, workflow, project, ci, words, reason *string
	var asJSON, fresh *bool
	var budget *float64
	var stories keyList
	want := 0 // positional arguments before the flags
	switch cmd {
	case cmdStart:
		fs.Var(&stories, "story", "Taskosaur key of a story to build; repeat it for a batch, in the order of work")
		workflow = fs.String("workflow", "", "simple, medium or huge; default: chosen from size and complexity")
		project = fs.String("project", "", "the runner project of the goal; default: the only one")
		ci = fs.String("ci", "", "github, local or none; default: setting "+hm.WorkflowCIKey)
		budget = fs.Float64("budget", 0, "the task's budget in USD (the owner's, or the boss's with --owner-words)")
		words = fs.String("owner-words", "", "the owner's exact words for --budget")
	case cmdProof:
		want = 1
	case cmdBlocked:
		want = 1
		reason = fs.String("reason", "", "one sentence: why the child cannot be built as written")
	case cmdResume:
		goal = fs.String("goal", "", "the run's goal")
		fresh = fs.Bool("fresh-builder", false, "start a new builder session instead of resuming the old one")
	case cmdBuilt, cmdTsr:
	case cmdStatus:
		goal = fs.String("goal", "", "only this goal")
	case cmdIncidents:
		goal = fs.String("goal", "", "only this goal")
		kind = fs.String("kind", "", "only this kind")
		asJSON = fs.Bool("json", false, "print the full detail as JSON")
	case cmdVersion, cmdTick:
	default:
		fmt.Fprintln(stderr, usage)
		return exitUsage
	}
	if cmd == cmdTsr { // its own parser; the engine opens below
		want = len(rest)
	}
	var pos []string
	for len(rest) > 0 && len(pos) < want && !strings.HasPrefix(rest[0], "-") {
		pos, rest = append(pos, rest[0]), rest[1:]
	}
	if cmd == cmdTsr {
		pos, rest = args[1:], nil
	}
	if err := fs.Parse(rest); err != nil || fs.NArg() > 0 || (cmd != cmdTsr && len(pos) != want) ||
		(cmd == cmdStart && len(stories) == 0) || (reason != nil && strings.TrimSpace(*reason) == "") ||
		(cmd == cmdResume && *goal == "") {
		fmt.Fprintln(stderr, usage)
		return exitUsage
	}
	if cmd == cmdVersion {
		rev := ownRevision
		if rev == "" {
			rev = devRevision
		}
		fmt.Fprintf(stdout, "%s %s\n", Bin, rev)
		return exitOK
	}
	st, err := OpenState(StatePath(env.StateDir()))
	if err != nil {
		return fail(err)
	}
	defer st.Close()
	e := &Engine{Env: env, Now: now, State: st}
	if f, closeF, err := newFactory(env); err == nil {
		defer closeF()
		e.F = f
	} else if cmd != cmdStatus { // status prints the runs without the runner; every other command needs it
		return fail(err)
	}
	switch cmd {
	case cmdStatus:
		return status(e, *goal, stdout, fail)
	case cmdTick:
		return tick(e, fail)
	case cmdProof:
		return proof(e, pos[0], stdout, fail)
	case cmdTsr:
		return tsrMain(e, pos, stdout, stderr, fail)
	case cmdResume:
		who, err := e.who("", "", CallerBoss)
		if err != nil {
			return fail(err)
		}
		if err := e.resume(*goal, *fresh, who, stdout); err != nil {
			return fail(err)
		}
		return exitOK
	case cmdBlocked, cmdBuilt:
		r, err := e.builderRun()
		if err != nil {
			return fail(err)
		}
		if cmd == cmdBuilt {
			err = e.built(r, stdout)
		} else if err = e.blocked(r, pos[0], *reason); err == nil {
			fmt.Fprintf(stdout, "run %s: blocked on %s; the boss is asked\n", r.GoalID, pos[0])
		}
		if err != nil {
			return fail(err)
		}
		return exitOK
	case cmdStart:
		return startCmd(e, startArgs{stories: stories, workflow: *workflow, project: *project, ci: *ci, budget: *budget,
			words: *words}, stdout, fail)
	}
	if _, err := e.who("", "", CallerBoss); err != nil {
		return fail(err)
	}
	if *kind != "" && !contains(kindNames(), *kind) {
		return fail(usageError{fmt.Sprintf("unknown kind %q; one of %v", *kind, Kinds)})
	}
	if err := printIncidents(st, *goal, *kind, *asJSON, stdout); err != nil {
		return fail(err)
	}
	return exitOK
}

// tick is the owner's minute step: refused for any session; nothing while workflow_engine is off; nothing but an
// hourly alert while the build check fails; one tick at a time (another running covers this minute).
func tick(e *Engine, fail func(error) int) int {
	// the engine's steps run with the owner's rights, so only the owner (the timer) may start them
	if _, err := e.who("", ""); err != nil {
		return fail(fmt.Errorf("%s tick is for the owner (the timer) only: %w", Bin, err))
	}
	if e.F.Cfg(hm.WorkflowEngineKey) != hm.WorkflowEngineOn {
		return exitOK
	}
	unlock, held, err := lock(filepath.Join(e.Env.StateDir(), LockFile))
	if err != nil {
		return fail(err)
	}
	if held {
		return exitOK
	}
	defer unlock()
	if why := e.buildMismatch(); why != "" {
		if err := e.alertBuild(why); err != nil {
			return fail(err)
		}
		return exitOK
	}
	if err := e.Tick(); err != nil {
		return fail(err)
	}
	return exitOK
}

type startArgs struct {
	stories                      []string
	workflow, project, ci, words string
	budget                       float64
}

// startCmd is the boss's (or the owner's) start of a run. A refusal before anything is made is an incident of no goal.
func startCmd(e *Engine, a startArgs, stdout io.Writer, fail func(error) int) int {
	who, err := e.who("", "", CallerBoss)
	if err != nil {
		return fail(err)
	}
	refuse := func(err error) int {
		e.Record(Incident{GoalID: noGoal, Kind: KindRejection, Cause: CauseStartRefused, Actor: string(who),
			Summary: "start refused: " + firstLine(err.Error()), Detail: map[string]any{"stories": a.stories, "reason": err.Error()}})
		return fail(err)
	}
	switch {
	case a.workflow != "" && !contains(Workflows, a.workflow):
		return refuse(usageError{fmt.Sprintf("--workflow must be one of %v", Workflows)})
	case checkCI(a.ci) != nil:
		return refuse(checkCI(a.ci))
	case a.budget < 0 || (a.budget == 0 && a.words != ""):
		return refuse(usageError{"--owner-words goes with a --budget over 0"})
	}
	p, err := e.planStart(a.stories, a.workflow, a.project)
	var u usageError
	if errors.As(err, &u) {
		return refuse(err)
	}
	if err != nil {
		return fail(err)
	}
	p.ci, p.budget, p.words = e.ciMode(a.ci), a.budget, a.words
	if _, err := e.start(p, stdout); err != nil {
		return fail(err)
	}
	return exitOK
}

// proof is the criterion of one child in the story task's acceptance, run inside the clone: exit 0 once the engine
// recorded the child as reviewed (or later), in the newest run that holds it and was not cancelled, at a head that is
// the checkout's HEAD or one of its ancestors.
func proof(e *Engine, child string, stdout io.Writer, fail func(error) int) int {
	var state, goal, head string
	err := e.State.QueryRow(`SELECT c.state, c.goal_id, COALESCE(c.head_sha, '') FROM children c JOIN runs r ON r.goal_id = c.goal_id
		WHERE c.child_key = ? AND r.state != ? ORDER BY r.created DESC LIMIT 1`, child, string(RunCancelled)).Scan(&state, &goal, &head)
	if errors.Is(err, sql.ErrNoRows) {
		return fail(fmt.Errorf("%s is in no open run", child))
	}
	if err != nil {
		return fail(err)
	}
	if !contains(provedStates, state) {
		return fail(fmt.Errorf("%s in run %s is %s, not reviewed", child, goal, state))
	}
	dir, err := os.Getwd()
	if err != nil {
		return fail(err)
	}
	if head == "" || !e.F.HeadIn(dir, head) {
		return fail(fmt.Errorf("%s was reviewed at %q, which is not in this checkout's history", child, head))
	}
	fmt.Fprintf(stdout, "%s in run %s: %s\n", child, goal, state)
	return exitOK
}

// provedStates are the child states that pass its proof.
var provedStates = []string{string(ChildReviewed), string(ChildReported), string(ChildDone)}

// keyList is a repeatable string flag (--story A --story B).
type keyList []string

func (k *keyList) String() string { return strings.Join(*k, ",") }

func (k *keyList) Set(v string) error {
	if strings.TrimSpace(v) == "" {
		return errors.New("empty key")
	}
	*k = append(*k, strings.TrimSpace(v))
	return nil
}

func status(e *Engine, goal string, stdout io.Writer, fail func(error) int) int {
	runs, err := e.Runs(goal)
	if err != nil {
		return fail(err)
	}
	if len(runs) == 0 {
		fmt.Fprintln(stdout, "no runs")
	}
	for _, r := range runs {
		wf := r.Workflow
		if e.F != nil {
			if o := e.workflowOrigin(r.GoalID); o != "" {
				wf += " (" + o + ")"
			}
		}
		fmt.Fprintf(stdout, "%s %s %s %s ci=%s\n", r.GoalID, r.StoryKey, wf, r.State, r.CI)
		if e.F != nil && contains([]string{string(RunMerging), string(RunLinking), string(RunReporting), string(RunClosing),
			string(RunAnnouncing), string(RunDone)}, string(r.State)) {
			if pr := e.F.TaskPR(r.TaskID); pr != "" {
				fmt.Fprintf(stdout, "  pr: %s\n", pr)
			}
		}
		kids, err := e.children(r.GoalID)
		if err != nil {
			return fail(err)
		}
		if counts := storyCounts(kids); len(counts) > 1 { // a batch; a single story prints as before
			for _, s := range counts {
				fmt.Fprintf(stdout, "  story %s: %d of %d children reviewed\n", s.key, s.done, s.total)
			}
		}
		if goal == "" {
			continue
		}
		for _, c := range kids {
			fmt.Fprintf(stdout, "  %s %s rounds=%d\n", c.key, c.state, c.rounds)
		}
	}
	return exitOK
}

func kindNames() []string {
	out := make([]string, len(Kinds))
	for i, k := range Kinds {
		out[i] = string(k)
	}
	return out
}

// lock takes the engine's non-blocking lock file; held reports that another process has it.
func lock(path string) (unlock func(), held bool, err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, false, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, false, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, true, nil
		}
		return nil, false, err
	}
	return func() { f.Close() }, false, nil
}

func printIncidents(st *sql.DB, goal, kind string, asJSON bool, w io.Writer) error {
	rows, err := st.Query(`SELECT id, goal_id, COALESCE(child_key, ''), kind, cause, actor, COALESCE(round, 0),
		COALESCE(base_sha, ''), COALESCE(head_sha, ''), summary, detail, created FROM incidents
		WHERE (?1 = '' OR goal_id = ?1) AND (?2 = '' OR kind = ?2) ORDER BY id DESC`, goal, kind)
	if err != nil {
		return err
	}
	defer rows.Close()
	type out struct {
		ID      int64           `json:"id"`
		Goal    string          `json:"goal"`
		Child   string          `json:"child,omitempty"`
		Kind    string          `json:"kind"`
		Cause   string          `json:"cause"`
		Actor   string          `json:"actor"`
		Round   int             `json:"round,omitempty"`
		BaseSHA string          `json:"base_sha,omitempty"`
		HeadSHA string          `json:"head_sha,omitempty"`
		Summary string          `json:"summary"`
		Detail  json.RawMessage `json:"detail"`
		Created string          `json:"created"`
	}
	all := []out{}
	for rows.Next() {
		var o out
		var detail string
		if err := rows.Scan(&o.ID, &o.Goal, &o.Child, &o.Kind, &o.Cause, &o.Actor, &o.Round, &o.BaseSHA, &o.HeadSHA,
			&o.Summary, &detail, &o.Created); err != nil {
			return err
		}
		o.Detail = json.RawMessage(detail)
		all = append(all, o)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if asJSON {
		enc := json.NewEncoder(w)
		enc.SetIndent("", " ")
		return enc.Encode(all)
	}
	if len(all) == 0 {
		fmt.Fprintln(w, "no incidents")
	}
	for _, o := range all {
		child := o.Child
		if child == "" {
			child = "-"
		}
		fmt.Fprintf(w, "%d %s %s %s %s/%s %s: %s\n", o.ID, o.Created, o.Goal, child, o.Kind, o.Cause, o.Actor, o.Summary)
	}
	return nil
}
