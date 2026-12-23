package hm

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// A pool of reused task clones (docs/fork-workspaces.md "Pool", HM-130; owner decision D5): opt-in. With it on, the
// clean step resets an ended, clean, saved plain clone and moves it to worktrees/pool-{n} instead of removing it, while
// fewer than fork_pool_max are free for the project. Ignored build folders stay on purpose: they make a reuse fast.
// Under disk pressure, or with the pool off, nothing is pooled and free pooled clones are removed.

const (
	ForkPoolKey      = "fork_pool"
	ForkPoolMaxKey   = "fork_pool_max"
	ForkPoolOff      = "off"
	ForkPoolOn       = "on"
	ForkPoolFreeSt   = "free"
	ForkPoolClaimed  = "claimed"
	forkPoolPrefix   = "pool-"
	forkPoolTable    = "fork_pool"
	EvForkPoolRel    = "fork.pool_released"
	EvForkPoolDrop   = "fork.pool_removed"
	forkPoolSchemaQ  = `CREATE TABLE IF NOT EXISTS ` + forkPoolTable + ` (path TEXT PRIMARY KEY, project TEXT NOT NULL, state TEXT NOT NULL, released TEXT NOT NULL, claimed_by TEXT NOT NULL DEFAULT '', claimed TEXT NOT NULL DEFAULT '')`
	forkPoolCols     = `path, project, state, released, claimed_by, claimed`
	forkPoolWould    = "would keep in pool"
	forkPoolKeptWhy  = "kept in pool (%d of %d free for %s)"
	forkPoolNoRow    = "pool clone without a pool row"
	forkPoolShrunk   = "free pool clone removed: %s"
	forkPoolPressure = "disk pressure"
	forkPoolIsOff    = ForkPoolKey + " off"
)

func init() {
	Defaults[ForkPoolKey], Defaults[ForkPoolMaxKey] = ForkPoolOff, "4"
	ForkRegisterSetting(ForkSetting{Key: ForkPoolKey, Group: forkGroupWorkspaces, Label: "Reuse task clones",
		Help: "on: an ended, clean task clone is reset and kept for the next task of its project, with its ignored build " +
			"folders (installed dependencies). off (the default): ended clones are removed, as upstream does.",
		Kind: ForkChoice, Options: []ForkOption{{ForkPoolOff, "Off: remove ended clones"}, {ForkPoolOn, "On: keep a pool"}}})
	ForkRegisterSetting(ForkSetting{Key: ForkPoolMaxKey, Group: forkGroupWorkspaces, Label: "Pooled clones per project",
		Help: "How many free clones the pool keeps for one project; a clone beyond it is removed.", Kind: ForkInt, Min: 1, Max: 50})
}

// ForkPoolRow is one pooled clone.
type ForkPoolRow struct {
	Path, Project, State, Released, ClaimedBy, Claimed string
}

func scanForkPool(rows *sql.Rows) ([]ForkPoolRow, error) {
	defer rows.Close()
	var out []ForkPoolRow
	for rows.Next() {
		var p ForkPoolRow
		if err := rows.Scan(&p.Path, &p.Project, &p.State, &p.Released, &p.ClaimedBy, &p.Claimed); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ForkPoolAdd records a free pooled clone at path.
func (s *SQLite) ForkPoolAdd(path, project string) error {
	_, err := s.db.Exec(`INSERT INTO `+forkPoolTable+`(path, project, state, released) VALUES(?,?,?,?)`, path, project, ForkPoolFreeSt, s.now())
	return err
}

// ForkPoolFree lists the free pooled clones of project ("" = every project), oldest first.
func (s *SQLite) ForkPoolFree(project string) ([]ForkPoolRow, error) {
	rows, err := s.db.Query(`SELECT `+forkPoolCols+` FROM `+forkPoolTable+` WHERE state=? AND (?='' OR project=?) ORDER BY released, path`,
		ForkPoolFreeSt, project, project)
	if err != nil {
		return nil, err
	}
	return scanForkPool(rows)
}

// ForkPoolGet is the row of path, nil when there is none.
func (s *SQLite) ForkPoolGet(path string) (*ForkPoolRow, error) {
	rows, err := s.db.Query(`SELECT `+forkPoolCols+` FROM `+forkPoolTable+` WHERE path=?`, path)
	if err != nil {
		return nil, err
	}
	ps, err := scanForkPool(rows)
	if err != nil || len(ps) == 0 {
		return nil, err
	}
	return &ps[0], nil
}

// ForkPoolClaim marks the oldest free clone of project claimed by task in one statement, so one caller wins; "" when
// none is free.
func (s *SQLite) ForkPoolClaim(project, task string) (string, error) {
	var path string
	err := s.db.QueryRow(`UPDATE `+forkPoolTable+` SET state=?, claimed_by=?, claimed=? WHERE state=? AND path=(SELECT path FROM `+
		forkPoolTable+` WHERE project=? AND state=? ORDER BY released, path LIMIT 1) RETURNING path`,
		ForkPoolClaimed, task, s.now(), ForkPoolFreeSt, project, ForkPoolFreeSt).Scan(&path)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return path, err
}

// ForkPoolDrop forgets the row of path.
func (s *SQLite) ForkPoolDrop(path string) error {
	_, err := s.db.Exec(`DELETE FROM `+forkPoolTable+` WHERE path=?`, path)
	return err
}

// forkPoolOn is the pool switch and cap; a read error is off.
func (r *Runner) forkPoolOn() (*SQLite, int, bool) {
	s, ok := r.Store.(*SQLite)
	if !ok {
		return nil, 0, false
	}
	on, err := s.CfgErr(ForkPoolKey)
	if err != nil || on != ForkPoolOn {
		return s, 0, false
	}
	max, err := strconv.Atoi(strings.TrimSpace(s.Cfg(ForkPoolMaxKey)))
	if err != nil || max < 1 {
		return s, 0, false
	}
	return s, max, true
}

// forkPoolRelease keeps the ended plain clone wt of t in the pool (true: upstream's removal is skipped). False, so
// upstream removes it as before, when the pool is off or full, under disk pressure, when wt is no plain clone of the
// project, or when a step fails. mergedHead is upstream's merged head of the clone ("": not merged).
func (r *Runner) forkPoolRelease(t *Task, wt, mergedHead string, rep *CleanReport) bool {
	s, max, on := r.forkPoolOn()
	if !on || rep.DiskPressure || t.RepoPath == "" {
		return false
	}
	free, err := s.ForkPoolFree(t.Project)
	if err != nil || len(free) >= max {
		return false
	}
	g := r.Tools.Git
	_, want, _ := g(t.RepoPath, "remote", "get-url", "origin")
	if fi, err := os.Lstat(filepath.Join(wt, ".git")); err != nil || !fi.IsDir() {
		return false
	}
	if rc, got, _ := g(wt, "remote", "get-url", "origin"); rc != 0 || strings.TrimSpace(want) == "" || strings.TrimSpace(got) != strings.TrimSpace(want) {
		return false
	}
	if rep.DryRun {
		rep.Kept = append(rep.Kept, CleanItem{Kind: cleanWorktrees, Path: wt, Reason: forkPoolWould})
		return true
	}
	branch := "" // upstream deletes a merged task branch of the project checkout with the clone; so does the pool
	if mergedHead != "" && strings.HasPrefix(t.Branch, "factory/") && t.Branch != t.Base {
		if rc, tip, _ := g(t.RepoPath, "rev-parse", "--verify", "-q", "refs/heads/"+t.Branch); rc == 0 && r.contains(wt, mergedHead, strings.TrimSpace(tip)) {
			branch = t.Branch
		}
	}
	for _, step := range [][]string{{"fetch", "-q", "origin"}, {"checkout", "-q", "-f", "--detach", "origin/" + t.Base},
		{"reset", "-q", "--hard", "origin/" + t.Base}, {"clean", "-q", "-f", "-d"}} {
		if rc, _, errs := g(wt, step...); rc != 0 {
			rep.Errors = append(rep.Errors, fmt.Sprintf("pool %s: git %s: %s", wt, step[0], firstLine(errs)))
			return false
		}
	}
	if err := os.RemoveAll(filepath.Join(wt, ".hivemill")); err != nil {
		return false
	}
	trustKey, trustErr := cloneTrustPath(r.Env, wt)
	dest := forkPoolFreeName(filepath.Dir(wt))
	if dest == "" || os.Rename(wt, dest) != nil {
		return false
	}
	if err := s.ForkPoolAdd(dest, t.Project); err != nil {
		if os.Rename(dest, wt) != nil { // cannot go back: remove it, nothing references it
			makeWritable(dest)
			_ = os.RemoveAll(dest)
			return true
		}
		return false
	}
	if trustErr == nil {
		trustErr = updateTrustJSON(filepath.Join(r.Env.UserHome, ".claude.json"), trustKey, false, os.Lstat)
	}
	if trustErr != nil && !errors.Is(trustErr, os.ErrNotExist) {
		rep.Errors = append(rep.Errors, "remove clone trust: "+trustErr.Error())
	}
	rel := filepath.Base(wt)
	_ = s.SetMeta("kept:"+rel, "")
	_ = s.SetMeta(staleRemoving+rel, "")
	_ = s.SetMeta(staleSaved+t.ID, "")
	if branch != "" {
		if rc, _, errs := g(t.RepoPath, "branch", "-D", branch); rc != 0 {
			rep.Errors = append(rep.Errors, "delete branch "+branch+": "+firstLine(errs))
		}
	}
	rep.Kept = append(rep.Kept, CleanItem{Kind: cleanWorktrees, Path: dest, Reason: fmt.Sprintf(forkPoolKeptWhy, len(free)+1, max, t.Project)})
	_ = r.Log.Emit(EvForkPoolRel, nil, Event{TaskID: t.ID, GoalID: t.Goal, Project: t.Project,
		Data: map[string]any{"path": dest, "project": t.Project, "task": t.ID, "free": len(free) + 1, "cap": max}})
	return true
}

// forkPoolFreeName is the first pool-{n} under dir that does not exist ("" past a thousand).
func forkPoolFreeName(dir string) string {
	for n := 1; n <= 1000; n++ {
		p := filepath.Join(dir, forkPoolPrefix+strconv.Itoa(n))
		if _, err := os.Lstat(p); errors.Is(err, os.ErrNotExist) {
			return p
		}
	}
	return ""
}

// forkPoolEntry handles a pool-* entry of the clean walk (true: it was one); upstream's unknown-entry rules never
// see it. A free one is removed under disk pressure or with the pool off (forkPoolShrink); one without a row is removed.
func (r *Runner) forkPoolEntry(name, path string, rep *CleanReport) bool {
	if !strings.HasPrefix(name, forkPoolPrefix) {
		return false
	}
	s, ok := r.Store.(*SQLite)
	if !ok {
		rep.Kept = append(rep.Kept, CleanItem{Kind: cleanWorktrees, Path: path, Reason: "pool clone"})
		return true
	}
	row, err := s.ForkPoolGet(path)
	_, _, on := r.forkPoolOn()
	switch {
	case err != nil:
		rep.Kept = append(rep.Kept, CleanItem{Kind: cleanWorktrees, Path: path, Reason: "pool row: " + err.Error()})
	case row == nil:
		r.forkPoolShrink(s, path, forkPoolNoRow, rep)
	case row.State == ForkPoolFreeSt && rep.DiskPressure:
		r.forkPoolShrink(s, path, forkPoolPressure, rep)
	case row.State == ForkPoolFreeSt && !on:
		r.forkPoolShrink(s, path, forkPoolIsOff, rep)
	default:
		rep.Kept = append(rep.Kept, CleanItem{Kind: cleanWorktrees, Path: path, Reason: "pool clone, " + row.State})
	}
	return true
}

// forkPoolShrink removes a pooled clone: the row first, so no claim takes it while it goes.
func (r *Runner) forkPoolShrink(s *SQLite, path, why string, rep *CleanReport) {
	item := CleanItem{Kind: cleanWorktrees, Path: path, Reason: fmt.Sprintf(forkPoolShrunk, why)}
	if rep.DryRun {
		rep.Removed = append(rep.Removed, item)
		return
	}
	if err := s.ForkPoolDrop(path); err != nil {
		rep.Kept = append(rep.Kept, CleanItem{Kind: cleanWorktrees, Path: path, Reason: "pool row: " + err.Error()})
		return
	}
	makeWritable(path)
	if err := os.RemoveAll(path); err != nil {
		rep.Errors = append(rep.Errors, "remove "+path+": "+err.Error())
		return
	}
	rep.Removed = append(rep.Removed, item)
	_ = r.Log.Emit(EvForkPoolDrop, nil, Event{Data: map[string]any{"path": path, "why": why}})
}

const (
	EvForkPoolReused = "fork.pool_reused"
	EvForkPoolFailed = "fork.pool_reuse_failed"
	forkPoolGone     = "the pooled clone is gone or is no clone"
	forkPoolOrigin   = "its origin is not the project's"
)

// forkPoolClaim gives the task a free pooled clone of its project at the path upstream's Clone computes, reset to the
// task's branch, before Start clones (seam S81). Pool off, nothing free, or that path already there: nothing happens.
// Any failure drops the row (and, after the rename, the directory), so Clone makes a fresh clone; Start never sees an error.
func (r *Runner) forkPoolClaim(t *Task, branch string) {
	s, _, on := r.forkPoolOn()
	wt := filepath.Join(r.Env.Home, "worktrees", t.Goal+"-"+t.ID)
	if !on || t.RepoPath == "" {
		return
	}
	if _, err := os.Lstat(wt); !errors.Is(err, os.ErrNotExist) {
		return
	}
	path, err := s.ForkPoolClaim(t.Project, t.ID)
	if err != nil || path == "" {
		return
	}
	row, _ := s.ForkPoolGet(path)
	failed := func(why string) {
		_ = s.ForkPoolDrop(path)
		_ = r.Log.Emit(EvForkPoolFailed, nil, Event{TaskID: t.ID, GoalID: t.Goal, Project: t.Project, Data: map[string]any{"path": path, "reason": why}})
	}
	if fi, err := os.Lstat(filepath.Join(path, ".git")); err != nil || !fi.IsDir() {
		failed(forkPoolGone)
		return
	}
	g := r.Tools.Git
	_, want, _ := g(t.RepoPath, "remote", "get-url", "origin")
	if rc, got, _ := g(path, "remote", "get-url", "origin"); rc != 0 || strings.TrimSpace(want) == "" || strings.TrimSpace(got) != strings.TrimSpace(want) {
		failed(forkPoolOrigin) // the directory stays; without its row the next clean removes it
		return
	}
	if err := os.Rename(path, wt); err != nil {
		failed("rename: " + err.Error())
		return
	}
	g(wt, "fetch", "-q", "origin")
	start := "origin/" + t.Base // as Clone: a task that pushed before goes on from its branch
	if rc, _, _ := g(wt, "rev-parse", "--verify", "-q", "refs/remotes/origin/"+branch); rc == 0 {
		start = "origin/" + branch
	}
	for _, step := range [][]string{{"checkout", "-q", "-f", "-B", branch, start}, {"reset", "-q", "--hard", start}, {"clean", "-q", "-f", "-f", "-d"}} {
		if rc, _, errs := g(wt, step...); rc != 0 {
			makeWritable(wt)
			_ = os.RemoveAll(wt)
			failed("git " + step[0] + ": " + firstLine(errs))
			return
		}
	}
	_ = s.ForkPoolDrop(path)
	released := ""
	if row != nil {
		released = row.Released
	}
	_ = r.Log.Emit(EvForkPoolReused, nil, Event{TaskID: t.ID, GoalID: t.Goal, Project: t.Project,
		Data: map[string]any{"path": path, "project": t.Project, "task": t.ID, "released": released}})
}

// derived.pool on the Machines page: the switch, the cap and the free clones per project.
const forkDerivedPool = "pool"

type forkPoolCount struct {
	Project string `json:"project"`
	Count   int    `json:"count"`
}

type forkPoolView struct {
	On   bool            `json:"on"`
	Cap  int             `json:"cap"`
	Free []forkPoolCount `json:"free"`
}

func (r *Runner) forkPoolDerived(p *obsPage) *forkPoolView {
	if p.Kind != obsKindMachines {
		return nil
	}
	s, max, on := r.forkPoolOn()
	v := &forkPoolView{On: on, Cap: max, Free: []forkPoolCount{}}
	if s == nil {
		return v
	}
	rows, err := s.ForkPoolFree("")
	if err != nil {
		return v
	}
	for _, x := range rows {
		if i := slices.IndexFunc(v.Free, func(c forkPoolCount) bool { return c.Project == x.Project }); i >= 0 {
			v.Free[i].Count++
		} else {
			v.Free = append(v.Free, forkPoolCount{Project: x.Project, Count: 1})
		}
	}
	return v
}
