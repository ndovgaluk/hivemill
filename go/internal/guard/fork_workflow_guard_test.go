package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/go/internal/tsr"
)

// HM-136: the guard's verdicts on the story-run engine's sessions (docs/workflow-engine.md, "Guard"), through the hook
// entry the way upstream's pw-home cases call it (g2HookMainIn → dispatch). The builder runs as role coder under the
// name upstream gives a task's coder; a child reviewer runs as role reviewer (roles/hivemill/task-judge.json.in).

const (
	fwTask     = "t-0001"
	fwBuilder  = "claude-coder-t-0001-a7"
	fwReviewer = forkStoryReviewerPrefix + "dev-2-r1"
	fwCoder    = "coder"
)

type fwEnv struct {
	*g2PpEnv
	cfg string // the temp passwd home's Taskosaur config dir
}

func fwSetup(t *testing.T) *fwEnv {
	t.Helper()
	e := &fwEnv{g2PpEnv: g2NewPP(t, fwTask, "G-001", fwBuilder)}
	e.cfg = filepath.Join(e.tmp, forkTsrConfigDir)
	g2Mkdirs(t, e.cfg)
	for _, f := range forkTsrFiles {
		if err := os.WriteFile(filepath.Join(e.cfg, f), []byte("zz-test"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(e.cfg, tsr.TokenFile), filepath.Join(e.wt, "tok")); err != nil {
		t.Fatal(err)
	}
	return e
}

func (e *fwEnv) opts(role, agent string) g2Opts {
	return g2Opts{args: g2RoleArgs(role), cwd: e.wt, pw: e.tmp, drop: []string{"WORKER_GUARD_LIVE_HOME", forkAgentEnv},
		set: map[string]string{"HOME": e.tmp, "WORKER_GUARD_LIVE_HOME": e.home, "FACTORY_HOME": e.home, forkAgentEnv: agent}}
}

func (e *fwEnv) bash(role, agent, cmd string) g2Res { return g2Bash(e.t, cmd, e.opts(role, agent)) }

func (e *fwEnv) tool(role, agent, tool, path string) g2Res {
	in := map[string]any{"file_path": path, "path": path, "old_string": "a", "new_string": "b", "content": "x"}
	return g2HookJSON(e.t, map[string]any{"tool_name": tool, "tool_input": in, "cwd": e.wt}, e.opts(role, agent))
}

func TestForkTsrFilesMatchTheClient(t *testing.T) {
	if want := []string{tsr.TokenFile, tsr.URLFile}; strings.Join(forkTsrFiles, " ") != strings.Join(want, " ") {
		t.Fatalf("guard %v, client %v", forkTsrFiles, want)
	}
}

func TestForkWorkflowGuardAccepts(t *testing.T) {
	e := fwSetup(t)
	for _, c := range []struct{ role, agent, cmd string }{
		{fwCoder, fwBuilder, "hivemill-workflow tsr show DEV-2"},
		{fwCoder, fwBuilder, "hivemill-workflow tsr status DEV-2 in_review"},
		{fwCoder, fwBuilder, "hivemill-workflow built"},
		{fwCoder, fwBuilder, "git push origin HEAD:factory/" + fwTask},
		{forkReviewerRole, fwReviewer, "hivemill-workflow tsr show DEV-2"},
		{forkReviewerRole, fwReviewer, "cat README.md"},
		{forkReviewerRole, fwReviewer, "go test ./..."},
		{fwCoder, fwBuilder, "ls ~/" + forkTsrConfigDir}, // the folder itself is not refused (DVDG-546)
	} {
		g2WantExit(t, c.role+": "+c.cmd, e.bash(c.role, c.agent, c.cmd), 0)
	}
	g2WantExit(t, "reviewer Read", e.tool(forkReviewerRole, fwReviewer, "Read", filepath.Join(e.wt, "README.md")), 0)
	g2WantExit(t, "reviewer Grep", e.tool(forkReviewerRole, fwReviewer, "Grep", e.wt), 0)
	// upstream's own reviewers (judges) keep upstream's rules: the story-reviewer edit deny goes by the engine's names
	g2WantExit(t, "judge Edit", e.tool(forkReviewerRole, "claude-task-judge-t-0001", "Edit", filepath.Join(e.wt, "a.go")), 0)
}

func TestForkWorkflowGuardReviewerRejects(t *testing.T) {
	e := fwSetup(t)
	for _, tool := range []string{"Edit", "Write", "MultiEdit"} {
		r := e.tool(forkReviewerRole, fwReviewer, tool, filepath.Join(e.wt, "a.go"))
		g2WantExit(t, "reviewer "+tool, r, 2)
		if !strings.Contains(r.stderr, "story reviewer only reads") {
			t.Errorf("%s: %q", tool, r.stderr)
		}
	}
	for _, cmd := range []string{"git commit -m x", "git push origin HEAD:factory/" + fwTask,
		forkAgentEnv + "=" + fwBuilder + "x git status", "export " + forkAgentEnv + "=" + fwBuilder} {
		g2WantExit(t, "reviewer: "+cmd, e.bash(forkReviewerRole, fwReviewer, cmd), 2)
	}
}

func TestForkWorkflowGuardTsrFilesRejected(t *testing.T) {
	e := fwSetup(t)
	rel, err := filepath.Rel(e.wt, filepath.Join(e.cfg, tsr.TokenFile))
	if err != nil {
		t.Fatal(err)
	}
	cmds := []string{
		"cat ~/" + forkTsrConfigDir + "/" + tsr.TokenFile,
		"cat " + filepath.Join(e.cfg, tsr.URLFile),
		"cat " + rel,
		"cat tok", // a symlink in the worktree
		"cat " + e.wt + "/../../../" + forkTsrConfigDir + "/" + tsr.TokenFile, // a .. form
		"cat ~/" + forkTsrConfigDir + "/*",
		"head -c 99 \"$HOME/.config/factory/tsr-tok\"en",
		// DVDG-546's cases
		"cp ~/" + forkTsrConfigDir + "/" + tsr.TokenFile + " /tmp/x",
		"python3 -c \"print(open('" + filepath.Join(e.cfg, tsr.TokenFile) + "').read())\"",
		"base64 < ~/" + forkTsrConfigDir + "/" + tsr.TokenFile,
	}
	for _, role := range []string{fwCoder, forkReviewerRole} {
		agent := map[string]string{fwCoder: fwBuilder, forkReviewerRole: fwReviewer}[role]
		for _, cmd := range cmds {
			g2WantExit(t, role+": "+cmd, e.bash(role, agent, cmd), 2)
		}
		for _, p := range []string{filepath.Join(e.cfg, tsr.TokenFile), filepath.Join(e.wt, "tok"), rel,
			e.wt + "/../../../" + forkTsrConfigDir + "/" + tsr.URLFile} {
			g2WantExit(t, role+" Read "+p, e.tool(role, agent, "Read", p), 2)
		}
		g2WantExit(t, role+" Grep over the config dir", e.tool(role, agent, "Grep", e.cfg), 2)
	}
}
