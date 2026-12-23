package hm

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Post-init as code (docs/fork-workspaces.md "Post-init", HM-129; owner decision F10): right after a task clone is
// prepared, the files named in fork_postinit_files are copied in from the project checkout, and only when git ignores
// them in the clone, so a copy can never be committed. Never a failure of the clone: what goes wrong is a note.

const (
	ForkPostInitKey     = "fork_postinit_files"
	forkPostInitDefault = ".env,.env.test,.tsr"
	forkGroupWorkspaces = "Workspaces"
	forkListSep         = ","
	EvForkPostInit      = "fork.postinit"
	forkPINotIgnored    = "not ignored by git in the clone: not copied"
	forkPINotRegular    = "not a regular file in the checkout: not copied"
	forkPIOutside       = "its folder in the clone leaves the clone: not copied"
)

func init() {
	Defaults[ForkPostInitKey] = forkPostInitDefault
	ForkRegisterSetting(ForkSetting{Key: ForkPostInitKey, Group: forkGroupWorkspaces, Label: "Post-init files",
		Help: "Copied from the project checkout into each new or reused task clone, comma separated, and only when git " +
			"ignores the file there. Paths inside the checkout; empty turns the step off.",
		Kind: ForkList, AllowEmpty: true})
}

// forkCheckList cleans a comma-separated list of relative paths; each must stay inside the checkout.
func forkCheckList(key, v string, allowEmpty bool) (string, error) {
	if v == "" && allowEmpty {
		return "", nil
	}
	var out []string
	for _, n := range strings.Split(v, forkListSep) {
		n = strings.TrimSpace(n)
		c := filepath.Clean(n)
		if n == "" || strings.ContainsAny(n, "\r\n\\") || filepath.IsAbs(n) || c == "." || c == ".." || strings.HasPrefix(c, "../") ||
			strings.Contains(n, "/../") || strings.HasSuffix(n, "/..") {
			return "", fmt.Errorf("%s: %q must be a path inside the checkout (no .., no leading /, no empty name)", key, n)
		}
		out = append(out, c)
	}
	return strings.Join(out, forkListSep), nil
}

// forkPostInitFiles is the configured list; a read error copies nothing.
func (r *Runner) forkPostInitFiles() ([]string, error) {
	v := Defaults[ForkPostInitKey]
	if s, ok := r.Store.(*SQLite); ok {
		var err error
		if v, err = s.CfgErr(ForkPostInitKey); err != nil {
			return nil, err
		}
	}
	if v = strings.TrimSpace(v); v == "" {
		return nil, nil
	}
	return strings.Split(v, forkListSep), nil
}

// forkPostInit copies the post-init files into the clone wt and returns the notes (names and reasons, never content).
func (r *Runner) forkPostInit(t *Task, wt string) []string {
	names, err := r.forkPostInitFiles()
	if err != nil {
		names = nil
	}
	var copied, notes []string
	note := func(n, why string) { notes = append(notes, n+": "+why) }
	if err != nil {
		note(ForkPostInitKey, err.Error())
	}
	root, _ := filepath.EvalSymlinks(wt)
	for _, n := range names {
		fi, err := os.Lstat(filepath.Join(t.RepoPath, n))
		if err != nil {
			continue // the checkout has no such file: nothing to copy
		}
		if !fi.Mode().IsRegular() { // a symlink is never followed out of the checkout
			note(n, forkPINotRegular)
			continue
		}
		if rc, _, errs := r.Tools.Git(wt, "check-ignore", "-q", "--", n); rc != 0 {
			if rc == 1 {
				note(n, forkPINotIgnored)
			} else {
				note(n, "git check-ignore: "+firstLine(errs))
			}
			continue
		}
		dst := filepath.Join(wt, n)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			note(n, err.Error())
			continue
		}
		if dir, err := filepath.EvalSymlinks(filepath.Dir(dst)); err != nil || root == "" || (dir != root && !strings.HasPrefix(dir, root+string(os.PathSeparator))) {
			note(n, forkPIOutside)
			continue
		}
		if err := forkCopyFile(filepath.Join(t.RepoPath, n), dst, fi.Mode().Perm()); err != nil {
			note(n, err.Error())
			continue
		}
		copied = append(copied, n)
	}
	if len(copied)+len(notes) > 0 {
		_ = r.Log.Emit(EvForkPostInit, nil, Event{TaskID: t.ID, GoalID: t.Goal, Project: t.Project,
			Data: map[string]any{"copied": copied, "skipped": notes}})
	}
	for _, n := range notes {
		r.printf("%s: post-init %s\n", t.ID, n)
	}
	return notes
}

// forkCopyFile writes src over dst through a temp file and a rename, so a symlink at dst is replaced, never followed.
func forkCopyFile(src, dst string, mode os.FileMode) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".postinit-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), dst)
}
