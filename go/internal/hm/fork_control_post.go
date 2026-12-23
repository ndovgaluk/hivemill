package hm

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// The console's stop controls (docs/fork-stop-and-pause.md "In the console", HM-114): POST /act/fork/halt,
// /act/fork/start and /act/fork/goal, reached through one seam in console() after upstream's origin, session and form
// token checks. Halt, goal pause and goal stop answer a confirm step first.

const (
	forkCtlHalt        = "/act/fork/halt"
	forkCtlStart       = "/act/fork/start"
	forkCtlGoal        = "/act/fork/goal"
	forkCtlReason      = "reason"
	forkCtlGoalField   = "goal"
	forkCtlAction      = "action"
	forkCtlReasonMax   = 200
	forkCtlFlashName   = "hm_fork_ctl"
	forkCtlFlashAge    = 60
	forkCtlFactory     = "factory"
	forkCtlRunning     = "running"
	forkCtlStateStop   = "stopped"
	forkCtlOpenPR      = "open PR"
	forkCtlLeftOpen    = "left open"
	forkCtlPRClosed    = "closed, branch kept"
	forkCtlFlashSep    = "."
	forkCtlFlashHalt   = "halted"
	forkCtlFlashStart  = "started"
	forkCtlFlashFailed = "failed"
	// the steps' own lines go to the server's output, not to the browser
	forkCtlStepsFailed = "Some steps failed; the rest ran. The factory's log names the failed steps: use the same control again, " +
		"or run the command on the factory's machine."
)

// forkCtlFlashText is every flash a control may set: a code (with a goal id for the goal controls), never request text.
var forkCtlFlashText = map[string]string{
	forkCtlFlashHalt:   "Factory halted: every running session stopped. Nothing starts until Start again.",
	forkCtlFlashStart:  "Factory started: what the halt stopped is back.",
	forkCtlFlashFailed: forkCtlStepsFailed,
	forkGoalPauseAct:   "Goal %s paused: its sessions stopped; branches and pull requests kept.",
	forkGoalResumeAct:  "Goal %s resumed: its stopped work starts on the next pass.",
	forkGoalStopAct:    "Goal %s stopped and cancelled; open pull requests were left open.",
	forkRestartAct:     "Goal %s restarted from scratch: a new goal with the same text is filed; its pull requests closed, branches kept.",
	forkTsrFlashLinked: "Taskosaur key linked to the goal.",
	forkTsrFlashUnlink: "Taskosaur key unlinked from the goal.",
	forkTsrFlashBadKey: "Not a Taskosaur key: letters or digits, a dash, then digits (for example DEV-12).",
	forkTsrFlashNoGoal: "No such goal.",
	forkTsrFlashNoRead: "Not linked: Taskosaur could not be read, so the task's size and complexity are unknown.",
}

const (
	forkGoalPauseAct  = "pause"
	forkGoalResumeAct = "resume"
	forkGoalStopAct   = "stop"
)

// forkCtlConfirm: a confirm of the stop controls, which the app draws as destructive.
func forkCtlConfirm(action string) bool {
	return action == forkCtlHalt || action == forkCtlGoal
}

// forkCtlFlash sets the control's flash code, only for the JSON answer: forkPostWriter reads it and drops it, so it never
// reaches the browser.
func forkCtlFlash(w http.ResponseWriter, req *http.Request, code string) {
	if forkPostWants(req) {
		http.SetCookie(w, &http.Cookie{Name: forkCtlFlashName, Value: code, Path: "/", MaxAge: forkCtlFlashAge, HttpOnly: true,
			SameSite: http.SameSiteStrictMode, Secure: req.TLS != nil})
	}
}

// forkCtlFlashOf is the sentence of a flash code ("" for anything not on the list), and whether it reports a failure.
func forkCtlFlashOf(code string) (string, bool) {
	return forkCtlFlashLine(code), code == forkCtlFlashFailed || code == forkTsrFlashBadKey || code == forkTsrFlashNoGoal || code == forkTsrFlashNoRead
}

func forkCtlFlashLine(code string) string {
	kind, goal, _ := strings.Cut(code, forkCtlFlashSep)
	text, ok := forkCtlFlashText[kind]
	switch {
	case !ok:
		return ""
	case goal == "":
		if strings.Contains(text, "%s") {
			return ""
		}
		return text
	case goalDepRe.MatchString(goal) && strings.Contains(text, "%s"):
		return fmt.Sprintf(text, goal)
	}
	return ""
}

// forkControlPost answers the three control routes (seam in console()); false: not one of them.
func (s *obsServer) forkControlPost(w http.ResponseWriter, req *http.Request, sess string) bool {
	path := req.URL.Path
	if path == forkCtlProjectGate { // the merge gate per project (fork_project_gate.go)
		s.forkProjectGatePost(w, req)
		return true
	}
	if path == forkCtlTsr { // link or unlink a Taskosaur key (fork_tsr_live.go)
		s.forkTsrPost(w, req)
		return true
	}
	if path != forkCtlHalt && path != forkCtlStart && path != forkCtlGoal {
		return false
	}
	f := req.PostForm
	reason := strings.TrimSpace(f.Get(forkCtlReason))
	if len([]rune(reason)) > forkCtlReasonMax {
		http.Error(w, fmt.Sprintf("reason: at most %d characters", forkCtlReasonMax), http.StatusBadRequest)
		return true
	}
	back := safeBack(f.Get(forkFieldBack))
	confirmed := f.Get(forkFieldConfirm) == forkFieldYes
	goal, action := strings.ToUpper(strings.TrimSpace(f.Get(forkCtlGoalField))), f.Get(forkCtlAction)
	if path == forkCtlGoal {
		if !goalDepRe.MatchString(goal) {
			http.Error(w, "goal: not a goal id", http.StatusBadRequest)
			return true
		}
		if action != forkGoalPauseAct && action != forkGoalResumeAct && action != forkGoalStopAct && action != forkRestartAct {
			http.Error(w, "action: pause, resume, stop or restart", http.StatusBadRequest)
			return true
		}
	}
	verb := action
	if path != forkCtlGoal {
		verb = strings.TrimPrefix(path, "/act/fork/")
	}
	if reason == "" {
		reason = forkOwner + ": " + verb + " (console)"
	}
	needs := path == forkCtlHalt || (path == forkCtlGoal && action != forkGoalResumeAct)
	if needs && !confirmed {
		s.forkControlConfirm(w, req, sess, path, goal, action, reason, back)
		return true
	}
	var err error
	code := ""
	switch path {
	case forkCtlHalt:
		err, code = s.r.ForkHalt(reason, s.forkActor(req)), forkCtlFlashHalt
	case forkCtlStart:
		err, code = s.r.ForkStart(reason, s.forkActor(req)), forkCtlFlashStart
	case forkCtlGoal:
		switch action {
		case forkGoalPauseAct:
			err = s.r.ForkGoalPause(goal, reason, s.forkActor(req))
		case forkGoalResumeAct:
			err = s.r.ForkGoalResume(goal, reason, s.forkActor(req))
		case forkRestartAct:
			_, err = s.r.ForkGoalRestart(goal, reason, s.forkActor(req))
		default:
			err = s.r.ForkGoalStop(goal, reason, s.forkActor(req))
		}
		code = action + forkCtlFlashSep + goal
	}
	if err != nil && !errors.Is(err, ErrForkStopFailed) {
		code := http.StatusConflict
		if !errors.Is(err, ErrRefused) {
			code = http.StatusInternalServerError
		}
		http.Error(w, err.Error(), code)
		return true
	}
	what := forkCtlFactory
	if path == forkCtlGoal {
		what = HoldScopeGoal + " " + goal
	}
	s.consoleAudit(req, what, "", verb)
	if err != nil { // some step failed; the rest ran: a failure flash, and the page is read again to show what changed
		code = forkCtlFlashFailed
	}
	forkCtlFlash(w, req, code)
	http.Redirect(w, req, back, http.StatusSeeOther)
	return true
}

// forkControlConfirm answers the confirm step: the sessions that stop, the pull requests left open, the same fields
// to post again.
func (s *obsServer) forkControlConfirm(w http.ResponseWriter, req *http.Request, sess, path, goal, action, reason, back string) {
	runs, err := s.r.Store.Runs()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var changes []setChange
	for _, x := range runs {
		if !Active(x.State) || (goal != "" && x.Goal != goal) {
			continue
		}
		title := x.Task
		if t, err := s.r.Store.Task(x.Task); err == nil && t != nil {
			title = t.Title
		}
		changes = append(changes, setChange{Key: x.Task, Name: title, Old: forkCtlRunning, New: forkCtlStateStop})
		if x.PRURL != "" {
			changes = append(changes, setChange{Key: x.Task, Name: x.PRURL, Old: forkCtlOpenPR, New: forkCtlLeftOpen})
		}
	}
	verb, what := "Halt the factory", fmt.Sprintf("%d running session(s) stop, then the planner and the boss. Branches and pull requests stay. "+
		"Nothing starts again until Start again (or `hivemill start`).", forkCtlSessions(changes))
	fields := [][2]string{{forkCtlReason, reason}, {forkFieldBack, back}}
	if path == forkCtlGoal {
		fields = append(fields, [2]string{forkCtlGoalField, goal}, [2]string{forkCtlAction, action})
		if action == forkRestartAct {
			changes = append(changes, s.forkRestartPRs(goal, changes)...)
			verb, what = "Restart "+goal+" from scratch", fmt.Sprintf("%d running session(s) of %s stop, its open tasks and the goal are cancelled, "+
				"their open pull requests are closed (branches kept; worktrees go with hivemill clean), and a new goal with the same text is filed. "+
				"Refused if anything of the goal is merged.", forkCtlSessions(changes), goal)
		} else if action == forkGoalPauseAct {
			verb, what = "Pause "+goal, fmt.Sprintf("%d running session(s) of %s stop; branches and pull requests stay. Resume restarts them without counting a retry.",
				forkCtlSessions(changes), goal)
		} else {
			verb, what = "Stop "+goal, fmt.Sprintf("%d running session(s) of %s stop, then its open tasks and the goal are cancelled. Open pull requests are left open, never closed.",
				forkCtlSessions(changes), goal)
		}
	}
	cv := &consoleView{Signed: true, CSRF: csrfToken(sess), Confirm: &setConfirm{Action: path, Verb: verb, Back: back, What: what,
		Changes: changes, Fields: fields}}
	s.settingsPage(w, req, cv, "Confirm", http.StatusOK)
}

func forkCtlSessions(c []setChange) int {
	n := 0
	for _, x := range c {
		if x.Old == forkCtlRunning {
			n++
		}
	}
	return n
}

// derived.control on every page: the halt, the goals' holds and how many runs are active.
const forkDerivedControl = "control"

type forkHaltView struct {
	On      bool   `json:"on"`
	Reason  string `json:"reason"`
	Since   string `json:"since"`
	By      string `json:"by"`
	Closing int    `json:"closing"` // runs still active while halted: their stop failed
}

type forkHoldView struct {
	Hold   string `json:"hold"`
	Reason string `json:"reason"`
	Since  string `json:"since"`
}

type forkControlView struct {
	Halt    *forkHaltView           `json:"halt"`
	Holds   map[string]forkHoldView `json:"holds"`
	Running int                     `json:"running"`
}

// forkControlDerived reads the holds and the active runs; a store that is not the factory database, or a failed read,
// gives an empty view.
func (r *Runner) forkControlDerived() forkControlView {
	v := forkControlView{Holds: map[string]forkHoldView{}}
	s, ok := r.Store.(*SQLite)
	if !ok {
		return v
	}
	if runs, err := r.Store.Runs(); err == nil {
		for _, x := range runs {
			if Active(x.State) {
				v.Running++
			}
		}
	}
	holds, _ := s.ForkHolds()
	for _, h := range holds {
		switch h.Scope {
		case HoldScopeFactory:
			v.Halt = &forkHaltView{On: true, Reason: h.Reason, Since: h.Since, By: h.By, Closing: v.Running}
		case HoldScopeGoal:
			v.Holds[h.ID] = forkHoldView{Hold: h.Hold, Reason: h.Reason, Since: h.Since}
		}
	}
	return v
}

// forkCtlFlashDrop removes the control's flash cookie from a JSON answer: read once there, never sent on.
func forkCtlFlashDrop(h http.Header) {
	keep := h.Values("Set-Cookie")[:0:0]
	for _, c := range h.Values("Set-Cookie") {
		if !strings.HasPrefix(c, forkCtlFlashName+"=") {
			keep = append(keep, c)
		}
	}
	h.Del("Set-Cookie")
	for _, c := range keep {
		h.Add("Set-Cookie", c)
	}
}

// forkRestartPRs lists the open PRs of goal's open tasks that a restart closes, beyond those already listed as running.
func (s *obsServer) forkRestartPRs(goal string, listed []setChange) []setChange {
	sq, ok := s.r.Store.(*SQLite)
	if !ok {
		return nil
	}
	tasks, err := sq.Tasks(goal, "")
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	for i := range listed { // a running task's PR is closed too, not left open
		if listed[i].Old == forkCtlOpenPR {
			listed[i].New, seen[listed[i].Key] = forkCtlPRClosed, true
		}
	}
	var out []setChange
	for _, t := range tasks {
		if t.PRURL == "" || t.Status == forkTaskDone || t.Status == forkTaskCancelled || seen[t.ID] {
			continue
		}
		out = append(out, setChange{Key: t.ID, Name: t.PRURL, Old: forkCtlOpenPR, New: forkCtlPRClosed})
	}
	return out
}
