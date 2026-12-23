package workflow

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"factory/go/internal/hm"
	"factory/go/internal/tsr"
)

// Tracker is the Taskosaur client the engine uses (tsr.Client implements it; tests stub it).
type Tracker interface {
	TaskByKey(key string) (tsr.Task, error)
	Children(task tsr.Task) ([]tsr.Task, error)
	Comment(taskID, markdown string) error
	Statuses(projectID string) ([]tsr.Status, error)
	SetStatus(taskID, statusID string) error
	Attachments(taskID string) ([]tsr.Attachment, error)
	AttachmentByID(id string) (tsr.Attachment, error)
	Download(attachmentID string, w io.Writer) (int64, error)
	AgentCheck(taskID string, kind tsr.CheckKind, result *tsr.CheckResult, agentName, ref string) error
	LinkCommit(taskIDs []string, sha, message string) error
}

// Subcommands of `hivemill-workflow tsr`.
const (
	tsrShow        = "show"
	tsrChildren    = "children"
	tsrComment     = "comment"
	tsrStatus      = "status"
	tsrAttachments = "attachments"
	tsrAttachment  = "attachment"
)

const tsrUsage = "usage: " + Bin + " " + cmdTsr + " {show KEY | children KEY | comment KEY --file PATH | status KEY in_progress|in_review" +
	" | attachments KEY | attachment ID --out PATH}"

// The two statuses a builder may set.
const (
	statusInProgress = "in_progress"
	statusInReview   = "in_review"
)

// Who may run each kind of tsr command (the owner always may, except status).
var (
	tsrReaders    = []Caller{CallerBuilder, CallerReviewer, CallerBoss}
	tsrCommenters = []Caller{CallerBuilder, CallerReviewer}
)

// tsrCaller is the caller of a tsr command and, for an engine session, the keys of its own run.
type tsrCaller struct {
	who   Caller
	run   Run
	inRun map[string]bool // nil: not limited (owner, boss)
}

// tsrCaller resolves the caller from the agents row and workflow.db: the builder of a run (launch role task, recorded
// in runs.builder), a reviewer of a run (task-judge, recorded in children.reviewer), the boss, or the owner.
func (e *Engine) tsrCaller() (tsrCaller, error) {
	actor := e.Env.Actor
	if actor == "" || actor == ownerActor {
		return tsrCaller{who: CallerOwner}, nil
	}
	role := e.F.Role(actor)
	switch {
	case actor == hm.BossName && role == hm.BossName:
		return tsrCaller{who: CallerBoss}, nil
	case role == hm.WorkflowLaunchBuilder:
		if r, err := scanRun(e.State.QueryRow(`SELECT `+runCols+` FROM runs WHERE builder=? ORDER BY created DESC LIMIT 1`, actor)); err == nil {
			return e.withKeys(CallerBuilder, r)
		}
	case role == hm.WorkflowLaunchReviewer:
		var goal string
		if err := e.State.QueryRow("SELECT goal_id FROM children WHERE reviewer=? ORDER BY updated DESC LIMIT 1", actor).Scan(&goal); err == nil {
			if r, err := scanRun(e.State.QueryRow(`SELECT `+runCols+` FROM runs WHERE goal_id=?`, goal)); err == nil {
				return e.withKeys(CallerReviewer, r)
			}
		}
	}
	if role == "" {
		role = "unknown"
	}
	return tsrCaller{}, errRole{fmt.Sprintf("%s (role %s) is not part of a story run", actor, role)}
}

func (e *Engine) withKeys(c Caller, r Run) (tsrCaller, error) {
	keys, err := e.runKeys(r.GoalID)
	return tsrCaller{who: c, run: r, inRun: keys}, err
}

// tsrMain is `hivemill-workflow tsr ...`. The engine process reads the token; the caller never sees it.
func tsrMain(e *Engine, args []string, stdout, stderr io.Writer, fail func(error) int) int {
	usage := func() int { fmt.Fprintln(stderr, tsrUsage); return exitUsage }
	if len(args) < 2 {
		return usage()
	}
	cmd, arg, rest := args[0], args[1], args[2:]
	allowed := tsrReaders
	switch cmd {
	case tsrComment:
		allowed = tsrCommenters
	case tsrStatus:
		allowed = []Caller{CallerBuilder}
	case tsrShow, tsrChildren, tsrAttachments, tsrAttachment:
	default:
		return usage()
	}
	fs := flag.NewFlagSet(Bin+" "+cmdTsr+" "+cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	var file, out *string
	switch cmd {
	case tsrComment:
		file = fs.String("file", "", "markdown file with the comment")
	case tsrAttachment:
		out = fs.String("out", "", "where to save the file (inside the current directory or the scratch directory)")
	}
	var pos []string
	if cmd == tsrStatus && len(rest) > 0 {
		pos, rest = rest[:1], rest[1:]
	}
	if err := fs.Parse(rest); err != nil || fs.NArg() > 0 || (cmd == tsrStatus && len(pos) != 1) ||
		(file != nil && *file == "") || (out != nil && *out == "") {
		return usage()
	}
	c, err := e.tsrCaller()
	if err != nil {
		return fail(err)
	}
	if c.who == CallerOwner && cmd == tsrStatus {
		return fail(errRole{cmdTsr + " status is for the builder of a story run"})
	}
	if c.who != CallerOwner && !contains(callerNames(allowed), string(c.who)) {
		return fail(errRole{fmt.Sprintf("%s may not run %s %s; allowed: %v", c.who, cmdTsr, cmd, allowed)})
	}
	if c.inRun != nil && cmd != tsrAttachment && !c.inRun[strings.ToUpper(arg)] {
		return fail(errRole{fmt.Sprintf("%s is not part of your story run", arg)})
	}
	var markdown string
	if file != nil {
		b, err := os.ReadFile(*file)
		if err != nil {
			return fail(usageError{err.Error()})
		}
		if strings.TrimSpace(string(b)) == "" {
			return fail(usageError{fmt.Sprintf("%s is empty", *file)})
		}
		markdown = fmt.Sprintf("%s agent %s:\n\n%s", Bin, e.Env.Actor, b)
	}
	var target string
	if out != nil {
		if target, err = outPath(*out); err != nil {
			return fail(usageError{err.Error()})
		}
	}
	tr, err := e.tracker()
	if err != nil {
		return fail(err)
	}
	if cmd == tsrStatus {
		if err := e.builderStatus(c.run, arg, pos[0], stdout); err != nil {
			var nr errNotReady
			if errors.As(err, &nr) {
				return fail(usageError{err.Error()})
			}
			return fail(err)
		}
		return exitOK
	}
	if cmd == tsrAttachment {
		if c.inRun != nil {
			ok, err := attachmentInRun(tr, arg, c.inRun)
			if err != nil {
				return fail(err)
			}
			if !ok {
				return fail(errRole{fmt.Sprintf("attachment %s is not part of your story run", arg)})
			}
		}
		if err := saveAttachment(tr, arg, target); err != nil {
			return fail(err)
		}
		fmt.Fprintln(stdout, target)
		return exitOK
	}
	t, err := tr.TaskByKey(arg)
	if err != nil {
		return fail(err)
	}
	switch cmd {
	case tsrShow:
		err = printTask(tr, t, stdout)
	case tsrChildren:
		var kids []tsr.Task
		if kids, err = tr.Children(t); err == nil {
			for _, k := range kids {
				fmt.Fprintf(stdout, "%s\t%s\t%s\n", k.Key, k.Status.Name, k.Title)
			}
		}
	case tsrAttachments:
		err = printAttachments(tr, t, stdout)
	case tsrComment:
		if err = tr.Comment(t.ID, markdown); err == nil {
			fmt.Fprintf(stdout, "commented on %s\n", t.Key)
		}
	}
	if err != nil {
		return fail(err)
	}
	return exitOK
}

func callerNames(cs []Caller) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = string(c)
	}
	return out
}

// printTask shows a task the way an agent needs it: header, description with the criteria, tests field, attachments.
func printTask(c Tracker, t tsr.Task, w io.Writer) error {
	fmt.Fprintf(w, "%s %s\n", t.Key, t.Title)
	fmt.Fprintf(w, "type %s · status %s · size %s · complexity %d\n", t.Type, t.Status.Name, orDash(t.Size), t.Complexity)
	fmt.Fprintf(w, "\n## Description (with the acceptance criteria)\n\n%s\n", orDash(t.Description))
	fmt.Fprintf(w, "\n## E2E tests\n\n%s\n", orDash(t.E2ETests))
	atts, err := c.Attachments(t.ID)
	if err != nil {
		return err
	}
	if len(atts) > 0 {
		fmt.Fprintf(w, "\n## Attachments (%s %s attachment ID --out PATH)\n\n", Bin, cmdTsr)
		writeAttachments(atts, w)
	}
	return nil
}

func printAttachments(c Tracker, t tsr.Task, w io.Writer) error {
	atts, err := c.Attachments(t.ID)
	if err == nil {
		writeAttachments(atts, w)
	}
	return err
}

func writeAttachments(atts []tsr.Attachment, w io.Writer) {
	for _, a := range atts {
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\n", a.ID, a.FileSize, a.MimeType, a.FileName)
	}
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}

// runKeys are the run's story and child keys, upper case.
func (e *Engine) runKeys(goal string) (map[string]bool, error) {
	rows, err := e.State.Query(`SELECT story_key FROM run_stories WHERE goal_id=?1 UNION
		SELECT child_key FROM children WHERE goal_id=?1`, goal)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	keys := map[string]bool{}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		keys[strings.ToUpper(k)] = true
	}
	return keys, rows.Err()
}

// attachmentInRun reports whether the attachment belongs to a task of the run.
func attachmentInRun(c Tracker, id string, keys map[string]bool) (bool, error) {
	a, err := c.AttachmentByID(id)
	if err != nil {
		return false, err
	}
	for k := range keys {
		t, err := c.TaskByKey(k)
		if err != nil {
			return false, err
		}
		if t.ID == a.TaskID {
			return true, nil
		}
	}
	return false, nil
}

// builderStatus moves one child of the builder's run; in_review records its commits first.
func (e *Engine) builderStatus(r Run, key, kind string, w io.Writer) error {
	if kind != statusInProgress && kind != statusInReview {
		return usageError{fmt.Sprintf("status must be %s or %s, not %q", statusInProgress, statusInReview, kind)}
	}
	kids, err := e.children(r.GoalID)
	if err != nil {
		return err
	}
	var child *childRow
	for i := range kids {
		if strings.EqualFold(kids[i].key, key) {
			child = &kids[i]
		}
	}
	if child == nil {
		return usageError{fmt.Sprintf("%s is a story of the run, not a child; set its children", key)}
	}
	if kind == statusInReview {
		if err := e.recordInReview(r, *child); err != nil {
			return err
		}
	}
	tr, err := e.tracker()
	if err != nil {
		return err
	}
	t, err := tr.TaskByKey(child.key)
	if err != nil {
		return err
	}
	return moveTask(tr, t, kind, w)
}

// moveTask sets the first status of the project that means kind: in_review is the review status, in_progress an
// in-progress status without a user action.
func moveTask(c Tracker, t tsr.Task, kind string, w io.Writer) error {
	sts, err := c.Statuses(t.ProjectID)
	if err != nil {
		return err
	}
	var best *tsr.Status
	for i := range sts {
		s := &sts[i]
		review := s.UserAction != nil && *s.UserAction == tsr.UserActionReview
		ok := (kind == statusInReview && review) || (kind == statusInProgress && s.Category == tsr.CategoryInProgress && s.UserAction == nil)
		if ok && (best == nil || s.Position < best.Position) {
			best = s
		}
	}
	if best == nil {
		return fmt.Errorf("the project of %s has no %s status", t.Key, kind)
	}
	if err := c.SetStatus(t.ID, best.ID); err != nil {
		return err
	}
	fmt.Fprintf(w, "%s -> %s\n", t.Key, best.Name)
	return nil
}

// outPath is where `tsr attachment --out` may write: a new file inside the current directory or the scratch folder,
// with symlinks resolved, never an existing file.
func outPath(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", fmt.Errorf("--out %s: %v", p, err)
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(abs))
	if err != nil {
		return "", fmt.Errorf("--out: folder of %s: %v", p, err)
	}
	target := filepath.Join(dir, filepath.Base(abs))
	var roots []string
	if wd, err := os.Getwd(); err == nil {
		roots = append(roots, wd)
	}
	roots = append(roots, filepath.Join(os.TempDir(), fmt.Sprintf("claude-%d", os.Getuid())))
	inside := false
	for _, r := range roots {
		if rr, err := filepath.EvalSymlinks(r); err == nil {
			r = rr
		}
		if rel, err := filepath.Rel(r, target); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
			inside = true
		}
	}
	if !inside {
		return "", fmt.Errorf("--out %s: must be inside the current directory or %s", p, roots[len(roots)-1])
	}
	if _, err := os.Lstat(target); err == nil {
		return "", fmt.Errorf("--out %s: exists; not overwritten", p)
	}
	return target, nil
}

// saveAttachment downloads into a temp file next to target (mode 0600) and links it into place only when complete,
// so a failed or oversized download leaves nothing behind and an existing file is never replaced.
func saveAttachment(c Tracker, id, target string) error {
	tmp, err := os.CreateTemp(filepath.Dir(target), ".tsr-download-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, derr := c.Download(id, tmp)
	if cerr := tmp.Close(); derr == nil {
		derr = cerr
	}
	if derr != nil {
		return derr
	}
	if err := os.Link(tmp.Name(), target); err != nil {
		return fmt.Errorf("--out %s: %v", target, err)
	}
	return nil
}
