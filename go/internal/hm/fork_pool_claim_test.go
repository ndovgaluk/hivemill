package hm

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

const forkPoolLeft = "zz-left.txt"

// forkPoolPooled puts a free pooled clone of the project checkout (origin as the checkout's, unless origin is given)
// at worktrees/pool-1 of r's home, with an untracked leftover and an ignored build folder; the pool is on.
func forkPoolPooled(t *testing.T, r *Runner, s *SQLite, project, origin string) string {
	t.Helper()
	var repo string
	if err := s.db.QueryRow(`SELECT repo_path FROM projects`).Scan(&repo); err != nil {
		t.Fatal(err)
	}
	pool := filepath.Join(r.Env.Home, "worktrees", forkPoolOne)
	if err := os.MkdirAll(filepath.Dir(pool), 0o755); err != nil {
		t.Fatal(err)
	}
	mustGit(t, filepath.Dir(pool), "clone", "-q", "--shared", repo, pool)
	if origin == "" {
		origin = mustGit(t, repo, "remote", "get-url", "origin")
	}
	mustGit(t, pool, "remote", "set-url", "origin", origin)
	zzWrite(t, filepath.Join(pool, ".git", "info", "exclude"), forkPoolBuild+"/\n")
	zzWrite(t, filepath.Join(pool, forkPoolBuild, "dep.js"), "zz-dep\n")
	zzWrite(t, filepath.Join(pool, forkPoolLeft), "zz-left\n")
	if err := s.ForkPoolAdd(pool, project); err != nil {
		t.Fatal(err)
	}
	if err := s.SetCfg(ForkPoolKey, ForkPoolOn); err != nil {
		t.Fatal(err)
	}
	return pool
}

func forkTrusted(t *testing.T, r *Runner, path string) bool {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(r.Env.UserHome, ".claude.json"))
	if err != nil {
		return false
	}
	var cfg struct {
		Projects map[string]map[string]any `json:"projects"`
	}
	_ = json.Unmarshal(b, &cfg)
	key, err := cloneTrustPath(r.Env, path)
	return err == nil && cfg.Projects[key]["hasTrustDialogAccepted"] == true
}

// TestForkPoolClaimStart: Start of a task of www takes www's free pooled clone, reset to its branch at origin/main,
// as a fresh clone would be (path, trust entry, hook, tasks.worktree); the row goes and the reuse is an event.
func TestForkPoolClaimStart(t *testing.T) {
	r, s, _, _ := cloneRunner(t)
	pool := forkPoolPooled(t, r, s, "www", "")
	if err := r.Start("T-0001"); err != nil {
		t.Fatal(err)
	}
	wt := filepath.Join(r.Env.Home, "worktrees", "G-001-T-0001")
	if exists(pool) || !exists(filepath.Join(wt, forkPoolBuild, "dep.js")) || exists(filepath.Join(wt, forkPoolLeft)) {
		t.Fatal("not the pooled clone, or its leftover stayed, or the ignored build folder went")
	}
	if b := mustGit(t, wt, "rev-parse", "--abbrev-ref", "HEAD"); b != "factory/t-0001" {
		t.Fatalf("on %s", b)
	}
	if h, base := mustGit(t, wt, "rev-parse", "HEAD"), mustGit(t, wt, "rev-parse", "origin/main"); h != base {
		t.Fatalf("HEAD %s, want origin/main %s", h, base)
	}
	if !exists(filepath.Join(wt, ".git", "hooks", "pre-push")) || !forkTrusted(t, r, wt) {
		t.Fatal("no pre-push hook or no trust entry")
	}
	if task, _ := s.Task("T-0001"); task.Worktree != wt {
		t.Fatalf("tasks.worktree %q", task.Worktree)
	}
	if rows, _ := s.ForkPoolFree(""); len(rows) != 0 {
		t.Fatalf("rows left %+v", rows)
	}
	evs := eventsOf(t, r, EvForkPoolReused)
	if len(evs) != 1 || evs[0].Data["path"] != pool {
		t.Fatalf("events %+v", evs)
	}
	if line, ok := forkTraceSummary(evs[0]); !ok || line != fmt.Sprintf(forkPoolTrace, forkPoolOne) {
		t.Fatalf("trace line %q", line)
	}
}

// TestForkPoolClaimFallbacks: pool off, another project's clone, a vanished directory or a wrong origin: a fresh clone
// as upstream makes it.
func TestForkPoolClaimFallbacks(t *testing.T) {
	for _, c := range []struct {
		name, project, origin string
		off, vanish, rowStays bool
		failed                string
	}{
		{name: "off", project: "www", off: true, rowStays: true},
		{name: "other project", project: "zz-other", rowStays: true},
		{name: "vanished", project: "www", vanish: true, failed: forkPoolGone},
		{name: "wrong origin", project: "www", origin: "https://github.com/zz-test/other.git", failed: forkPoolOrigin},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, s, _, _ := cloneRunner(t)
			pool := forkPoolPooled(t, r, s, c.project, c.origin)
			if c.off {
				_ = s.SetCfg(ForkPoolKey, ForkPoolOff)
			}
			if c.vanish {
				_ = os.RemoveAll(pool)
			}
			if err := r.Start("T-0001"); err != nil {
				t.Fatal(err)
			}
			wt := filepath.Join(r.Env.Home, "worktrees", "G-001-T-0001")
			if !exists(filepath.Join(wt, ".git")) || exists(filepath.Join(wt, forkPoolBuild)) {
				t.Fatal("no fresh clone, or the pooled one was taken")
			}
			if row, _ := s.ForkPoolGet(pool); (row != nil) != c.rowStays {
				t.Fatalf("row %+v, want kept %v", row, c.rowStays)
			}
			evs := eventsOf(t, r, EvForkPoolFailed)
			if c.failed == "" && len(evs) != 0 || c.failed != "" && (len(evs) != 1 || evs[0].Data["reason"] != c.failed) {
				t.Fatalf("failed events %+v", evs)
			}
		})
	}
}

// TestForkPoolClaimRace: two claims at once on one free row: exactly one wins.
func TestForkPoolClaimRace(t *testing.T) {
	_, s := testRunner(t, "")
	if err := s.ForkPoolAdd("/zz-test/pool-1", "www"); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	got := make([]string, 2)
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i], _ = s.ForkPoolClaim("www", "T-000"+string(rune('1'+i)))
		}()
	}
	wg.Wait()
	if (got[0] == "") == (got[1] == "") {
		t.Fatalf("claims %q: want exactly one", got)
	}
}

// TestForkPoolLifecycle: a clone released by clean is claimed by the project's next task, through upstream's Clone.
func TestForkPoolLifecycle(t *testing.T) {
	f := forkPoolFix(t, ForkPoolOn)
	f.clean(t, false)
	pool := filepath.Join(filepath.Dir(f.wt), forkPoolOne)
	if !exists(pool) {
		t.Fatal("not released")
	}
	next := &Task{ID: "T-0002", Goal: "G-001", Project: "www", Base: "main", RepoPath: f.repo}
	f.r.forkPoolClaim(next, "factory/t-0002")
	wt, err := f.r.Clone(next, "factory/t-0002")
	if err != nil {
		t.Fatal(err)
	}
	if exists(pool) || !exists(filepath.Join(wt, forkPoolBuild, "dep.js")) || zzGit(t, wt, "rev-parse", "--abbrev-ref", "HEAD") != "factory/t-0002" {
		t.Fatal("the next task did not get the released clone on its branch")
	}
	// the earlier task's evidence (.hivemill) and its committed files do not reach the next task; build folders do
	if exists(filepath.Join(wt, ".hivemill", "findings.json")) || exists(filepath.Join(wt, "b.txt")) {
		t.Fatal("the earlier task's findings or files reached the next task")
	}
}

// TestForkPoolDerived: derived.pool on the Machines page only, with the free clones counted per project.
func TestForkPoolDerived(t *testing.T) {
	r, s := testRunner(t, "")
	for _, p := range []string{"/zz-test/pool-1", "/zz-test/pool-2"} {
		if err := s.ForkPoolAdd(p, "www"); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SetCfg(ForkPoolKey, ForkPoolOn); err != nil {
		t.Fatal(err)
	}
	if v := r.forkPoolDerived(&obsPage{Kind: obsKindTask}); v != nil {
		t.Fatalf("on a task page: %+v", v)
	}
	v := r.forkPoolDerived(&obsPage{Kind: obsKindMachines})
	if v == nil || !v.On || v.Cap != 4 || len(v.Free) != 1 || v.Free[0] != (forkPoolCount{Project: "www", Count: 2}) {
		t.Fatalf("derived.pool %+v", v)
	}
}
