package hm

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	forkPIEnv     = ".env"
	forkPIEnvTest = ".env.test"
	forkPITsr     = ".tsr"
	forkPIBranch  = "factory/t-0001"
	forkPISecret  = "ZZ_TEST_VALUE=postinit-secret"
)

// forkPIRig: a bare origin, a project checkout of it ignoring .env and .tsr (not .env.test), and a runner with real git.
func forkPIRig(t *testing.T) (*Runner, *Task, string) {
	t.Helper()
	r, _ := testRunner(t, "")
	r.Tools.Git = func(dir string, args ...string) (int, string, string) { // as cloneRunner: a local origin is allowed
		rc, out, errs := run(time.Minute, "", "", nil, append([]string{"git", "-C", dir, "-c", "core.hooksPath=/dev/null"}, args...)...)
		return rc, strings.TrimSpace(out), strings.TrimSpace(errs)
	}
	trustFixtureHome(t, r.Env)
	origin, repo := filepath.Join(t.TempDir(), "origin.git"), t.TempDir()
	mustGit(t, t.TempDir(), "init", "-q", "--bare", "-b", "main", origin)
	mustGit(t, repo, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte(forkPIEnv+"\n"+forkPITsr+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, repo, "add", ".gitignore")
	mustGit(t, repo, "commit", "-q", "-m", "zz-test init")
	mustGit(t, repo, "remote", "add", "origin", origin)
	mustGit(t, repo, "push", "-q", "origin", "main")
	for name, mode := range map[string]os.FileMode{forkPIEnv: 0o600, forkPIEnvTest: 0o644} {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(forkPISecret+"\n"), mode); err != nil {
			t.Fatal(err)
		}
	}
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("zz-outside"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(repo, forkPITsr)); err != nil {
		t.Fatal(err)
	}
	return r, &Task{ID: "T-0001", Goal: "G-001", Project: "www", Base: "main", RepoPath: repo}, outside
}

func TestForkPostInit(t *testing.T) {
	r, task, _ := forkPIRig(t)
	var out bytes.Buffer
	r.Out = &out
	wt, err := r.Clone(task, forkPIBranch)
	if err != nil {
		t.Fatalf("clone: %v", err)
	}
	fi, err := os.Stat(filepath.Join(wt, forkPIEnv))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("the ignored .env: %v %v", fi, err)
	}
	for _, n := range []string{forkPIEnvTest, forkPITsr} { // not ignored; a symlink out of the checkout
		if _, err := os.Lstat(filepath.Join(wt, n)); !os.IsNotExist(err) {
			t.Fatalf("%s was created in the clone: %v", n, err)
		}
	}
	if st := mustGit(t, wt, "status", "--porcelain"); st != "" {
		t.Fatalf("git status lists: %q", st)
	}
	evs := eventsOf(t, r, EvForkPostInit)
	if len(evs) != 1 {
		t.Fatalf("events %+v", evs)
	}
	raw, _ := json.Marshal(evs[0].Data)
	b := string(raw)
	if strings.Contains(b, "postinit-secret") || !strings.Contains(b, forkPIEnv) || !strings.Contains(b, forkPIEnvTest+": "+forkPINotIgnored) ||
		!strings.Contains(b, forkPITsr+": "+forkPINotRegular) || strings.Contains(out.String(), "postinit-secret") {
		t.Fatalf("event %s, output %s", b, out.String())
	}

	// a reused clone gets the newer copy; a missing source is skipped
	newer := "ZZ_TEST_VALUE=newer"
	if err := os.WriteFile(filepath.Join(task.RepoPath, forkPIEnv), []byte(newer), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(task.RepoPath, forkPIEnvTest)); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Clone(task, forkPIBranch); err != nil {
		t.Fatalf("reuse: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(wt, forkPIEnv)); string(b) != newer {
		t.Fatalf("reused clone has %q", b)
	}

	// empty setting: nothing copied
	if err := os.Remove(filepath.Join(wt, forkPIEnv)); err != nil {
		t.Fatal(err)
	}
	if err := r.Store.(*SQLite).SetCfg(ForkPostInitKey, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Clone(task, forkPIBranch); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(wt, forkPIEnv)); !os.IsNotExist(err) {
		t.Fatalf("copied with the setting empty: %v", err)
	}
}

func TestForkPostInitSettingCheck(t *testing.T) {
	for _, bad := range []string{"../x", ".env,../../etc/passwd", "/etc/passwd", "a/../../b", ".env,,.tsr", "a\\b"} {
		if _, err := ForkCheckSetting(ForkPostInitKey, bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	for in, want := range map[string]string{"": "", " .env , config/local.yml ": ".env,config/local.yml", forkPostInitDefault: forkPostInitDefault} {
		if got, err := ForkCheckSetting(ForkPostInitKey, in); err != nil || got != want {
			t.Errorf("%q: %q %v, want %q", in, got, err, want)
		}
	}
}
