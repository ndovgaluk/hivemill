package hm

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// the rework brief's parts (port of test_rework_brief_skill_names_every_part on main)
var forkBriefParts = []string{"**Where:**", "**What breaks:**", "**What correct looks like:**", "**Proof:**", "RESOLVED, OPEN or DECLINED"}

func forkJudgeHome(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "roles", "hivemill")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestForkJudgePromptFile(t *testing.T) {
	dir := forkJudgeHome(t)
	up := filepath.Join(dir, forkJudgeUpstream)
	builtIn, err := Asset(forkJudgeUpstream)
	if err != nil {
		t.Fatal(err)
	}
	for _, home := range [][]byte{nil, []byte("zz-test judge prompt v1\n"), []byte("zz-test judge prompt v2\n")} {
		want := builtIn // no home file: upstream's built-in copy
		if home != nil {
			want = home // a home file, changed between calls, is read again
			if err := os.WriteFile(up, home, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		got := forkJudgePrompt(up)
		b, err := os.ReadFile(got)
		if err != nil || got != filepath.Join(dir, forkJudgeFile) || !bytes.Equal(b, append(append([]byte{}, want...), forkJudgeAddendum...)) {
			t.Fatalf("%q: %s %v\n%.200s", home, got, err, b)
		}
	}
	if task := filepath.Join(dir, "task.md"); forkJudgePrompt(task) != task {
		t.Error("another prompt was changed")
	}
	_ = os.Remove(filepath.Join(dir, forkJudgeFile))
	if err := os.Chmod(dir, 0o555); err != nil { // must reject: an unwritable home still starts the judge with upstream's prompt
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(dir, 0o755) }()
	if got := forkJudgePrompt(up); got != up {
		t.Errorf("unwritable home: %s", got)
	}
}

func TestForkJudgeAddendumNamesEveryPart(t *testing.T) {
	for _, part := range forkBriefParts {
		if !bytes.Contains(forkJudgeAddendum, []byte(part)) {
			t.Errorf("addendum lacks %q", part)
		}
	}
}

// A judge StartJudge launches, and its resumed session, get upstream's prompt and the addendum (the spawn prompt file
// the launch writes).
func TestForkJudgeStartedWithTheBrief(t *testing.T) {
	r, s, _, _ := cloneRunner(t)
	newFakePRs(r)
	if err := s.SetCfg("session_machines", ""); err != nil {
		t.Fatal(err)
	}
	if err := r.Start("T-0001"); err != nil {
		t.Fatal(err)
	}
	run := mustRun(t, s)
	if err := os.WriteFile(filepath.Join(run.Worktree, "zz.txt"), []byte("example\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	mustGit(t, run.Worktree, "add", "zz.txt")
	mustGit(t, run.Worktree, "commit", "-qm", "change")
	run.Head = mustGit(t, run.Worktree, "rev-parse", "HEAD")
	if err := r.StartJudge(run); err != nil || len(run.Judges) != 1 {
		t.Fatalf("no judge: %v %s %q", err, run.State, run.MergeHold)
	}
	b, err := os.ReadFile(filepath.Join(r.Env.StateDir(), "spawn", run.Judges[0]+".prompt.md"))
	up, _ := readRoleFile(filepath.Join(r.Env.Home, "roles", "hivemill", forkJudgeUpstream))
	if err != nil || !bytes.HasPrefix(b, up) || !bytes.HasSuffix(b, forkJudgeAddendum) {
		t.Fatalf("judge prompt: %v (%d bytes)", err, len(b))
	}
	// the judge's lost session resumed (resumeSession) gets it too
	spawn := filepath.Join(r.Env.StateDir(), "spawn", run.Judges[0]+".prompt.md")
	_ = os.Remove(spawn)
	_ = os.Remove(filepath.Join(r.Env.Home, "roles", "hivemill", forkJudgeFile))
	if err := r.resumeSession(run, run.Judges[0], ""); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(spawn); err != nil || !bytes.HasSuffix(b, forkJudgeAddendum) {
		t.Fatalf("resumed judge prompt: %v (%d bytes)", err, len(b))
	}
}

// A four-line reason parses and reaches the session's re-prompt with its lines intact.
func TestForkJudgeBriefReachesTheSession(t *testing.T) {
	brief := "Where: a.go:1 (criterion 1).\nWhat breaks: x gives y.\nWhat correct looks like: z.\nProof: go test -run TestZ"
	v, err := ParseVerdict("```json\n" + `{"verdict": "REJECT", "reasons": ["Where: a.go:1 (criterion 1).\nWhat breaks: x gives y.\nWhat correct looks like: z.\nProof: go test -run TestZ"], "criteria_assessed": [{"id": 1, "proven": false, "note": "n"}], "changes": [{"change": "c", "criterion": "r"}]}` + "\n```")
	if err != nil || len(v.Reasons) != 1 || v.Reasons[0] != brief {
		t.Fatalf("parse: %v %+v", err, v)
	}
	r, run, sent := promptRunner(t)
	r.resume(run, "The reasons:\n- "+strings.Join(v.Reasons, "\n- "))
	if len(*sent) != 1 || !strings.Contains((*sent)[0], brief) {
		t.Fatalf("sent %q", *sent)
	}
}
