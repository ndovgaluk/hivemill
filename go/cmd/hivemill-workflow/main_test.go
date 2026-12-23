package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"factory/go/internal/hm"
	"factory/go/internal/workflow"
)

// main: TestBinary (HM-137): the compiled binary on a fresh home prints no runs and makes workflow.db 0600 in the
// runner's state folder; an unknown command is a usage error.
func TestBinary(t *testing.T) {
	bin := filepath.Join(t.TempDir(), workflow.Bin)
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	home := t.TempDir()
	cmd := exec.Command(bin, "status")
	cmd.Env = []string{"FACTORY_HOME=" + home, "HOME=" + home, "PATH=/usr/bin:/bin"}
	out, err := cmd.Output()
	if err != nil || strings.TrimSpace(string(out)) != "no runs" {
		t.Fatalf("status: err %v out %q", err, out)
	}
	state := workflow.StatePath(hm.Env{Home: home}.StateDir())
	if st, err := os.Stat(state); err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("workflow.db: %v %v", st, err)
	}
	cmd = exec.Command(bin, "bogus")
	cmd.Env = []string{"FACTORY_HOME=" + home, "HOME=" + home}
	if err := cmd.Run(); err == nil || err.(*exec.ExitError).ExitCode() != 2 {
		t.Fatalf("bogus: want exit 2, got %v", err)
	}
}
