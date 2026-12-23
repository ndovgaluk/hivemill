package workflow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"factory/go/internal/hm"
	"factory/go/internal/tsr"
)

const tsrTestToken = "tsr_pat_WF-test-secret"

// tsrRig is a started run (story ST-1, children C-1..C-3) whose Taskosaur is a stub server read by the real client,
// with a reviewer recorded on C-1, and the requests the stub got.
type tsrRig struct {
	*startRig
	builder, reviewer hm.Env
	mu                sync.Mutex
	calls             []string // "METHOD path body"
	big               bool     // the download answers MaxAttachmentBytes+1 bytes
}

func newTsrRig(t *testing.T) *tsrRig {
	t.Helper()
	sr, builder := startedRun(t)
	r := &tsrRig{startRig: sr, builder: builder}
	name := hm.WorkflowReviewerName("C-1", 1)
	if err := sr.s.AgentLive(name, hm.WorkflowLaunchReviewer, testTaskOne, testFirstRun, "", "", "", "", ""); err != nil {
		t.Fatal(err)
	}
	sr.state(t).State.Exec("UPDATE children SET reviewer=? WHERE child_key='C-1'", name)
	r.reviewer = as(sr.env, name)
	if err := sr.s.AgentLive(testBossAgent, hm.BossName, "", "", "", "", "", "", ""); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		raw, _ := io.ReadAll(q.Body)
		r.mu.Lock()
		r.calls = append(r.calls, strings.TrimSpace(q.Method+" "+q.URL.Path+" "+string(raw)))
		r.mu.Unlock()
		if q.Header.Get("Authorization") != "Bearer "+tsrTestToken {
			w.WriteHeader(401)
			return
		}
		switch q.URL.Path {
		case "/api/tasks/key/C-1":
			io.WriteString(w, `{"id":"t-1","slug":"C-1","title":"Do it","type":"TASK","size":"S","complexity":2,
				"description":"## Acceptance criteria\n- [ ] works","e2eTests":"none","projectId":"p-1",
				"status":{"id":"s0","name":"To Do","category":"TODO"},"project":{"workspace":{"organization":{"id":"o-1"}}}}`)
		case "/api/tasks/key/HM-77":
			io.WriteString(w, `{"id":"t-77","slug":"HM-77","title":"Other","projectId":"p-1"}`)
		case "/api/tasks":
			io.WriteString(w, `{"data":[{"id":"c1","slug":"HM-2","title":"Child","status":{"name":"In Review"}}],"totalPages":1}`)
		case "/api/task-attachments/task/t-1":
			io.WriteString(w, `[{"id":"a-1","fileName":"../../evil.png","fileSize":5,"mimeType":"image/png"}]`)
		case "/api/task-attachments/a-1":
			io.WriteString(w, `{"id":"a-1","taskId":"t-1","fileName":"../../evil.png"}`)
		case "/api/task-attachments/a-9": // belongs to a task outside the run
			io.WriteString(w, `{"id":"a-9","taskId":"t-other","fileName":"x.png"}`)
		case "/api/task-attachments/a-1/download":
			if r.big {
				w.Write(bytes.Repeat([]byte{'x'}, tsr.MaxAttachmentBytes+1))
				return
			}
			io.WriteString(w, "PNG!!")
		default:
			if strings.HasPrefix(q.URL.Path, "/api/task-attachments/task/") {
				io.WriteString(w, `[]`)
				return
			}
			if strings.HasPrefix(q.URL.Path, "/api/tasks/key/") {
				io.WriteString(w, `{"id":"t-x","slug":"`+strings.TrimPrefix(q.URL.Path, "/api/tasks/key/")+`"}`)
				return
			}
			io.WriteString(w, `{}`)
		}
	}))
	t.Cleanup(srv.Close)
	cfg := hm.TsrConfigDir(sr.env)
	os.MkdirAll(cfg, 0o700)
	os.WriteFile(filepath.Join(cfg, tsr.URLFile), []byte(srv.URL+"/api\n"), 0o600)
	os.WriteFile(filepath.Join(cfg, tsr.TokenFile), []byte(tsrTestToken+"\n"), 0o600)
	newTracker = func(env hm.Env) (Tracker, error) { return tsr.Load(hm.TsrConfigDir(env)) } // the real client
	return r
}

func (r *tsrRig) run(t *testing.T, env hm.Env, args ...string) (int, string, string) {
	t.Helper()
	code, out, errs := run(env, append([]string{cmdTsr}, args...)...)
	if strings.Contains(out+errs, tsrTestToken) {
		t.Fatalf("token leaked in output of %v", args)
	}
	return code, out, errs
}

func (r *tsrRig) writes() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var w []string
	for _, c := range r.calls {
		if !strings.HasPrefix(c, "GET ") {
			w = append(w, c)
		}
	}
	return w
}

// main: TestTsrIsScopedToTheCallersRun
func TestTsrIsScopedToTheCallersRun(t *testing.T) {
	r := newTsrRig(t)
	f := filepath.Join(t.TempDir(), "c.md")
	os.WriteFile(f, []byte("note"), 0o600)
	stranger := as(r.env, testCoderAgent)
	r.s.AgentLive(testCoderAgent, hm.WorkflowLaunchBuilder, "", "", "", "", "", "", "")
	for _, c := range []struct {
		env  hm.Env
		args []string
	}{
		{r.reviewer, []string{tsrShow, "HM-77"}}, {r.builder, []string{tsrChildren, "HM-77"}},
		{r.builder, []string{tsrComment, "HM-77", "--file", f}}, {stranger, []string{tsrShow, "C-1"}},
	} {
		if code, _, errs := r.run(t, c.env, c.args...); code != exitRefuse {
			t.Fatalf("%v: %d %q", c.args, code, errs)
		}
	}
	wd, _ := os.Getwd()
	os.Chdir(t.TempDir())
	defer os.Chdir(wd)
	if code, _, errs := r.run(t, r.builder, tsrAttachment, "a-9", "--out", "x.png"); code != exitRefuse ||
		!strings.Contains(errs, "attachment a-9 is not part of your story run") {
		t.Fatalf("foreign attachment: %d %q", code, errs)
	}
	if len(r.writes()) != 0 {
		t.Fatalf("writes %v", r.writes())
	}
	for _, env := range []hm.Env{as(r.env, testBossAgent), r.env} { // the boss and the owner are not limited
		if code, _, errs := r.run(t, env, tsrShow, "HM-77"); code != 0 {
			t.Fatalf("%q show HM-77: %d %q", env.Actor, code, errs)
		}
	}
	if code, _, errs := r.run(t, r.reviewer, tsrShow, testStory); code != 0 { // the run's story is in scope
		t.Fatalf("story: %d %q", code, errs)
	}
}

// main: TestTsrShowChildrenAndComment
func TestTsrShowChildrenAndComment(t *testing.T) {
	r := newTsrRig(t)
	code, out, errs := r.run(t, r.reviewer, tsrShow, "C-1")
	if code != 0 || !strings.Contains(out, "C-1 Do it") || !strings.Contains(out, "- [ ] works") ||
		!strings.Contains(out, "## E2E tests\n\nnone") || !strings.Contains(out, "a-1\t5\timage/png\t../../evil.png") {
		t.Fatalf("show: %d %q %q", code, out, errs)
	}
	if code, out, _ := r.run(t, as(r.env, testBossAgent), tsrChildren, "C-1"); code != 0 || out != "HM-2\tIn Review\tChild\n" {
		t.Fatalf("children: %d %q", code, out)
	}
	if code, _, _ := r.run(t, as(r.env, testBossAgent), tsrComment, "C-1", "--file", "x"); code != exitRefuse {
		t.Fatalf("boss comment: %d", code)
	}
	f := filepath.Join(t.TempDir(), "c.md")
	os.WriteFile(f, []byte("found **two** issues\n"), 0o600)
	if code, _, errs := r.run(t, r.reviewer, tsrComment, "C-1", "--file", f); code != 0 {
		t.Fatalf("comment: %d %q", code, errs)
	}
	w := r.writes()
	var body map[string]string
	json.Unmarshal([]byte(strings.TrimPrefix(w[0], "POST /api/task-comments ")), &body)
	if len(w) != 1 || body["taskId"] != "t-1" || body["content"] != Bin+" agent "+r.reviewer.Actor+":\n\nfound **two** issues\n" {
		t.Fatalf("comment write %v", w)
	}
}

// main: TestTsrAttachmentPathRules
func TestTsrAttachmentPathRules(t *testing.T) {
	r := newTsrRig(t)
	wd, _ := os.Getwd()
	work := t.TempDir()
	os.Chdir(work)
	defer os.Chdir(wd)

	if code, out, _ := r.run(t, r.builder, tsrAttachments, "C-1"); code != 0 || out != "a-1\t5\timage/png\t../../evil.png\n" {
		t.Fatalf("attachments: %d %q", code, out)
	}
	code, out, errs := r.run(t, r.builder, tsrAttachment, "a-1", "--out", "shot.png")
	target := filepath.Join(work, "shot.png")
	if real, err := filepath.EvalSymlinks(work); err == nil {
		target = filepath.Join(real, "shot.png")
	}
	if code != 0 || strings.TrimSpace(out) != target {
		t.Fatalf("save: %d %q %q", code, out, errs)
	}
	if b, _ := os.ReadFile(target); string(b) != "PNG!!" {
		t.Fatalf("content %q", b)
	}
	if st, _ := os.Stat(target); st.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", st.Mode().Perm())
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(filepath.Dir(work)), "evil.png")); err == nil {
		t.Fatal("server file name used as a path")
	}
	if code, _, errs := r.run(t, r.builder, tsrAttachment, "a-1", "--out", "shot.png"); code != exitUsage || !strings.Contains(errs, "not overwritten") {
		t.Fatalf("overwrite: %d %q", code, errs)
	}
	outside := filepath.Join(t.TempDir(), "x.png")
	if code, _, errs := r.run(t, r.builder, tsrAttachment, "a-1", "--out", outside); code != exitUsage || !strings.Contains(errs, "must be inside") {
		t.Fatalf("outside: %d %q", code, errs)
	}
	if code, _, _ := r.run(t, r.builder, tsrAttachment, "a-1", "--out", "../escape.png"); code != exitUsage {
		t.Fatalf("dotdot: %d", code)
	}
	r.big = true
	if code, _, errs := r.run(t, r.builder, tsrAttachment, "a-1", "--out", "big.png"); code != exitErr || !strings.Contains(errs, "larger than") {
		t.Fatalf("big: %d %q", code, errs)
	}
	left, _ := os.ReadDir(work)
	if len(left) != 1 {
		t.Fatalf("partial files left: %v", names(left))
	}
}

func names(es []os.DirEntry) string {
	var n []string
	for _, e := range es {
		n = append(n, e.Name())
	}
	return fmt.Sprint(n)
}

// main: TestTsrRefusesAnUnsafeTokenFile
func TestTsrRefusesAnUnsafeTokenFile(t *testing.T) {
	r := newTsrRig(t)
	os.Chmod(filepath.Join(hm.TsrConfigDir(r.env), tsr.TokenFile), 0o644)
	code, _, errs := r.run(t, r.builder, tsrShow, "C-1")
	if code != exitErr || !strings.Contains(errs, tsr.TokenFile) || !strings.Contains(errs, "mode 0600") || len(r.calls) != 0 {
		t.Fatalf("0644: %d %q", code, errs)
	}
}
