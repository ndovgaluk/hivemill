package hm

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
)

// The merge gate per project (docs/fork-gates.md, HM-128): projects.ci_gate, which upstream reads (ciMode) but has no
// setter for. "" follows the factory's judge_ci_gate, pr reads GitHub's checks, none tests on the box. A change applies
// to runs dispatched after it (Run.CINone keeps the mode a run started with).

const (
	ForkCIGateFollow = ""     // follow the factory's judge_ci_gate
	ForkCIGatePR     = "pr"   // GitHub's PR checks
	ForkCIGateLocal  = "none" // local tests (gate_cmd)
	ForkCIGateWord   = "default"

	forkCIGateFactoryKey = "judge_ci_gate"
	forkCIGateEntity     = "project"
	forkCIGateAction     = "ci-gate"
	forkCtlProjectGate   = "/act/fork/project-gate"
	forkPGFieldProject   = "project"
	forkPGFieldMode      = "mode"
	forkPGAudit          = "project %s ci_gate"
	forkPGAnchor         = "pg-"
)

var forkCIGateModes = []string{ForkCIGateFollow, ForkCIGatePR, ForkCIGateLocal}

// ForkSetProjectCIGate sets a project's merge gate; by names the writer in the DB event.
func (r *Runner) ForkSetProjectCIGate(project, mode, by string) (old string, err error) {
	s, ok := r.Store.(*SQLite)
	if !ok {
		return "", fmt.Errorf("%w: the merge gate needs the factory DB", ErrRefused)
	}
	if !forkCIGateValid(mode) {
		return "", fmt.Errorf("%w: merge gate %q: one of %s, %s or %s", ErrRefused, mode, ForkCIGatePR, ForkCIGateLocal, ForkCIGateWord)
	}
	if err := s.db.QueryRow(`SELECT ci_gate FROM projects WHERE id=?`, project).Scan(&old); errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("%w: no project %s", ErrRefused, project)
	} else if err != nil {
		return "", err
	}
	if old == mode {
		return old, nil
	}
	if _, err := s.db.Exec(`UPDATE projects SET ci_gate=? WHERE id=?`, mode, project); err != nil {
		return old, err
	}
	return old, s.Event(by, forkCIGateEntity, project, forkCIGateAction, fmt.Sprintf("%q -> %q", old, mode))
}

func forkCIGateValid(mode string) bool {
	for _, m := range forkCIGateModes {
		if mode == m {
			return true
		}
	}
	return false
}

// forkProjectGates is forkSettingsPage.ProjectGates: the group "Merge gate per project".
type forkProjectGates struct {
	Factory string               `json:"factory"` // the factory value a project with "" follows
	Rows    []forkProjectGateRow `json:"rows"`
	Action  string               `json:"action"`
}

type forkProjectGateRow struct {
	Project string `json:"project"`
	Name    string `json:"name"`
	Mode    string `json:"mode"`
}

func (s *obsServer) forkProjectGatesView() *forkProjectGates {
	v := &forkProjectGates{Factory: or(s.r.Store.FactoryCfg(forkCIGateFactoryKey), consoleFactoryFlags[forkCIGateFactoryKey]),
		Rows: []forkProjectGateRow{}, Action: forkCtlProjectGate}
	st, ok := s.r.Store.(*SQLite)
	if !ok {
		return v
	}
	rows, err := st.db.Query(`SELECT id, name, ci_gate FROM projects ORDER BY id`)
	if err != nil {
		return v
	}
	defer rows.Close()
	for rows.Next() {
		var x forkProjectGateRow
		if rows.Scan(&x.Project, &x.Name, &x.Mode) == nil {
			v.Rows = append(v.Rows, x)
		}
	}
	return v
}

// forkProjectGatePost answers POST /act/fork/project-gate (from forkControlPost, after upstream's console checks).
func (s *obsServer) forkProjectGatePost(w http.ResponseWriter, req *http.Request) {
	project := strings.TrimSpace(req.PostForm.Get(forkPGFieldProject))
	mode := strings.TrimSpace(req.PostForm.Get(forkPGFieldMode))
	old, err := s.r.ForkSetProjectCIGate(project, mode, s.forkActor(req))
	if err != nil {
		code := http.StatusInternalServerError
		if errors.Is(err, ErrRefused) {
			code = http.StatusUnprocessableEntity
		}
		http.Error(w, err.Error(), code)
		return
	}
	if old != mode {
		s.consoleAudit(req, fmt.Sprintf(forkPGAudit, project), old, mode)
	}
	settingsRedirect(w, req, forkSettingsPath+forkSetSavedOne+forkSetAnchor+forkPGAnchor+project)
}

// derived.gate of the Task page: whether the code-review step was required for the run's last gate, and the hand-merge
// mark of fork.hand_merge (fork_handmerge.go).
const (
	forkDerivedGate      = "gate"
	ForkReviewRequired   = "required"
	ForkReviewNotNeeded  = "not_required"
	ForkReviewUnknownYet = "unknown"
)

type forkGateView struct {
	Review    string             `json:"review"`
	HandMerge *forkHandMergeView `json:"hand_merge"`
}

type forkHandMergeView struct {
	Verified bool   `json:"verified"`
	Why      string `json:"why"`
}

// forkGateDerived is derived.gate for a task page (nil on any other page).
func (r *Runner) forkGateDerived(p *obsPage) *forkGateView {
	if p.Kind != obsKindTask || p.Task == nil {
		return nil
	}
	v := &forkGateView{Review: ForkReviewUnknownYet}
	if run, err := r.Store.Run(p.Task.Task); err == nil && run != nil && run.LastGate != nil {
		switch c, ok := run.LastGate.Checks[forkReviewCheck]; {
		case ok && c == forkReviewSkipped:
			v.Review = ForkReviewNotNeeded
		case ok:
			v.Review = ForkReviewRequired
		}
	}
	for _, e := range p.Events {
		if e.Event == forkHandMergeEvent {
			ok, _ := e.Data[forkHMKeyVerified].(bool)
			why, _ := e.Data[forkHMKeyWhy].(string)
			v.HandMerge = &forkHandMergeView{Verified: ok, Why: why}
		}
	}
	return v
}

// forkTraceSummary is the trace line of the fork's events (seam S77 in traceSummary); false: not a fork event.
func forkTraceSummary(e Event) (string, bool) {
	if e.Event == EvForkPoolReused {
		path, _ := e.Data["path"].(string)
		return fmt.Sprintf(forkPoolTrace, filepath.Base(path)), true
	}
	if e.Event != forkHandMergeEvent {
		return "", false
	}
	why, _ := e.Data[forkHMKeyWhy].(string)
	if ok, _ := e.Data[forkHMKeyVerified].(bool); ok {
		return fmt.Sprintf(forkHMTraceOK, why), true
	}
	return fmt.Sprintf(forkHMTraceBad, why), true
}

const (
	forkHMTraceOK  = "merged by hand on GitHub: %s"
	forkHMTraceBad = "merged by hand on GitHub, not verified: %s"
	forkPoolTrace  = "reused the pooled clone %s (fork_pool on)"
)
