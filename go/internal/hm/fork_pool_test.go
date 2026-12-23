package hm

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	forkPoolBuild = "node_modules"
	forkPoolOne   = "pool-1"
)

// forkPoolFix is upstream's clean fixture (a done task's clone, its work pushed) with the pool on, an ignored build
// folder and a .hivemill file in the clone.
func forkPoolFix(t *testing.T, on string) *cleanFix {
	t.Helper()
	f := newCleanFix(t)
	if err := f.s.SetCfg(ForkPoolKey, on); err != nil {
		t.Fatal(err)
	}
	zzWrite(t, filepath.Join(f.wt, ".git", "info", "exclude"), forkPoolBuild+"/\n/.hivemill/\n")
	zzWrite(t, filepath.Join(f.wt, forkPoolBuild, "dep.js"), "zz-dep\n")
	zzWrite(t, filepath.Join(f.wt, ".hivemill", "findings.json"), "{}\n")
	return f
}

func (f *cleanFix) poolRows(t *testing.T) []ForkPoolRow {
	t.Helper()
	rows, err := f.s.ForkPoolFree("")
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestForkPoolRelease(t *testing.T) {
	f := forkPoolFix(t, ForkPoolOn)
	pool := filepath.Join(filepath.Dir(f.wt), forkPoolOne)

	rep := f.clean(t, true) // dry run: listed, nothing changes
	if !exists(f.wt) || exists(pool) || len(f.poolRows(t)) != 0 || !strings.Contains(forkKeptReasons(rep), forkPoolWould) {
		t.Fatalf("dry run: kept %+v", rep.Kept)
	}

	rep = f.clean(t, false)
	if exists(f.wt) || !exists(pool) {
		t.Fatalf("not pooled: kept %+v removed %+v", rep.Kept, rep.Removed)
	}
	rows := f.poolRows(t)
	if len(rows) != 1 || rows[0].Path != pool || rows[0].State != ForkPoolFreeSt || rows[0].Project != "www" {
		t.Fatalf("rows %+v", rows)
	}
	if head, base := zzGit(t, pool, "rev-parse", "HEAD"), zzGit(t, pool, "rev-parse", "origin/main"); head != base {
		t.Fatalf("pooled clone at %s, want origin/main %s", head, base)
	}
	if exists(filepath.Join(pool, "b.txt")) || exists(filepath.Join(pool, ".hivemill")) || !exists(filepath.Join(pool, forkPoolBuild, "dep.js")) {
		t.Fatal("reset: the task's files or .hivemill stayed, or the ignored build folder went")
	}
	if evs := f.events(t, EvForkPoolRel); len(evs) != 1 || evs[0].Data["path"] != pool {
		t.Fatalf("events %+v", evs)
	}
	// a pool-* directory survives the next walk
	f.clean(t, false)
	if !exists(pool) || len(f.poolRows(t)) != 1 {
		t.Fatal("the pooled clone did not survive a clean walk")
	}
	// the pool off: free clones go
	if err := f.s.SetCfg(ForkPoolKey, ForkPoolOff); err != nil {
		t.Fatal(err)
	}
	f.clean(t, false)
	if exists(pool) || len(f.poolRows(t)) != 0 {
		t.Fatal("a free pooled clone stays with the pool off")
	}
}

func forkKeptReasons(rep *CleanReport) string {
	var b strings.Builder
	for _, k := range rep.Kept {
		b.WriteString(k.Reason + "\n")
	}
	return b.String()
}

// TestForkPoolNotPooled: upstream's rules and removal win when the pool is off or full, the clone is dirty, a reset
// step fails, or the disk is under pressure (which also removes free pooled clones).
func TestForkPoolNotPooled(t *testing.T) {
	removed := func(t *testing.T, f *cleanFix) {
		t.Helper()
		f.clean(t, false)
		if exists(f.wt) || exists(filepath.Join(filepath.Dir(f.wt), forkPoolOne)) || len(f.poolRows(t)) != 0 {
			t.Fatalf("pooled, or not removed as upstream: %v", f.poolRows(t))
		}
	}
	t.Run("off", func(t *testing.T) { removed(t, forkPoolFix(t, ForkPoolOff)) })
	t.Run("full", func(t *testing.T) {
		f := forkPoolFix(t, ForkPoolOn)
		other := filepath.Join(filepath.Dir(f.wt), "pool-9")
		zzWrite(t, filepath.Join(other, "x"), "x")
		if err := f.s.SetCfg(ForkPoolMaxKey, "1"); err != nil {
			t.Fatal(err)
		}
		if err := f.s.ForkPoolAdd(other, "www"); err != nil {
			t.Fatal(err)
		}
		f.clean(t, false)
		if exists(f.wt) || exists(filepath.Join(filepath.Dir(f.wt), forkPoolOne)) || !exists(other) {
			t.Fatal("pooled beyond the cap, or the pooled clone went")
		}
	})
	t.Run("dirty", func(t *testing.T) {
		f := forkPoolFix(t, ForkPoolOn)
		zzWrite(t, filepath.Join(f.wt, "new.txt"), "work\n")
		f.wantKept(t, "uncommitted changes")
		if len(f.poolRows(t)) != 0 {
			t.Fatal("a dirty clone was pooled")
		}
	})
	t.Run("reset fails", func(t *testing.T) {
		f := forkPoolFix(t, ForkPoolOn)
		git := f.r.Tools.Git
		f.r.Tools.Git = func(dir string, args ...string) (int, string, string) {
			if args[0] == "reset" {
				return 1, "", "zz-test reset refused"
			}
			return git(dir, args...)
		}
		rep, err := f.r.Clean(t.Context(), false, time.Now())
		if err != nil || exists(f.wt) || len(f.poolRows(t)) != 0 || !strings.Contains(strings.Join(rep.Errors, "\n"), "zz-test reset refused") {
			t.Fatalf("err %v, errors %v, rows %v", err, rep.Errors, f.poolRows(t))
		}
	})
	t.Run("pressure", func(t *testing.T) {
		f := forkPoolFix(t, ForkPoolOn)
		free := filepath.Join(filepath.Dir(f.wt), "pool-9")
		zzWrite(t, filepath.Join(free, "x"), "x")
		if err := f.s.ForkPoolAdd(free, "www"); err != nil {
			t.Fatal(err)
		}
		f.r.DiskFree = func(string) (uint64, uint64, error) { return 1000 << 30, 10 << 30, nil } // 99% used
		if _, err := f.r.Clean(t.Context(), false, time.Now()); err != nil {
			t.Fatal(err)
		}
		if exists(filepath.Join(filepath.Dir(f.wt), forkPoolOne)) || exists(free) || len(f.poolRows(t)) != 0 {
			t.Fatal("pooled under pressure, or a free pooled clone stays")
		}
	})
}

// TestForkPoolSettings: off by default; the switch takes off or on, the cap 1 to 50; a fresh DB has the table.
func TestForkPoolSettings(t *testing.T) {
	if Defaults[ForkPoolKey] != ForkPoolOff {
		t.Fatalf("fork_pool ships %q", Defaults[ForkPoolKey])
	}
	for key, bad := range map[string][]string{ForkPoolKey: {"yes", ""}, ForkPoolMaxKey: {"0", "51", "x"}} {
		for _, v := range bad {
			if _, err := ForkCheckSetting(key, v); err == nil {
				t.Errorf("%s %q accepted", key, v)
			}
		}
	}
	_, s := testRunner(t, "")
	if rows, err := s.ForkPoolFree(""); err != nil || len(rows) != 0 {
		t.Fatalf("fresh pool table: %v %v", rows, err)
	}
	if p, err := s.ForkPoolClaim("www", "T-0001"); p != "" || err != nil {
		t.Fatalf("claim from an empty pool: %q %v", p, err)
	}
}
