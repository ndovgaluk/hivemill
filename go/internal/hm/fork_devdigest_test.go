package hm

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const (
	ddTestToken = "dd-secret-token-value"
	ddTestPR    = "https://github.com/zz-test/www/pull/7"
	ddTestHead  = "0123456789abcdef0123456789abcdef01234567"
	ddTestID    = "11111111-2222-3333-4444-555555555555"
	ddTestPage  = "http://devdigest.example.com/repos/r/pulls/7"
)

// ddFake is a DevDigest: POST /gate answers post, each GET /gate/{id} the next of gets (the last repeats).
type ddFake struct {
	t          *testing.T
	post       func(w http.ResponseWriter)
	gets       []devDigestState
	calls      atomic.Int32
	auth, body string
}

func (f *ddFake) start() *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(f.calls.Add(1))
		f.auth = r.Header.Get(devDigestAuthName)
		switch {
		case r.Method == http.MethodPost && r.URL.Path == devDigestRouteGate:
			b := make([]byte, 1024)
			k, _ := r.Body.Read(b)
			f.body = string(b[:k])
			f.post(w)
		case r.Method == http.MethodGet && r.URL.Path == devDigestRouteGate+"/"+ddTestID:
			_ = json.NewEncoder(w).Encode(f.gets[min(n-2, len(f.gets)-1)])
		default:
			f.t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
	}))
	f.t.Cleanup(srv.Close)
	return srv
}

func ddState(state string, blockers ...devDigestBlocker) devDigestState {
	return devDigestState{ID: ddTestID, State: state, HeadSHA: ddTestHead, Reason: state + " reason", Blockers: blockers, URL: ddTestPage}
}

func ddAnswer(st devDigestState) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) { _ = json.NewEncoder(w).Encode(st) }
}

func ddRefuse(status int, code string) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		w.WriteHeader(status)
		fmt.Fprintf(w, `{"error":{"code":%q,"message":"refused: %s"}}`, code, code)
	}
}

// ddRun runs the gate against f and returns the exit code, the output and the waits slept.
func ddRun(t *testing.T, f *ddFake, prURL string, timeout time.Duration) (int, string, []time.Duration) {
	t.Helper()
	srv := f.start()
	var slept []time.Duration
	g := DevDigestGate{Base: srv.URL, Token: ddTestToken, Client: srv.Client(), Timeout: timeout,
		Sleep: func(d time.Duration) { slept = append(slept, d) }}
	var out strings.Builder
	code := g.Run(prURL, ddTestHead, &out)
	if strings.Contains(out.String(), ddTestToken) {
		t.Errorf("the token is in the output: %s", out.String())
	}
	return code, out.String(), slept
}

func TestDevDigestGatePassSendsTheBearerTokenAndThePullRequest(t *testing.T) {
	f := &ddFake{t: t, post: ddAnswer(ddState(devDigestPass))}
	code, out, slept := ddRun(t, f, ddTestPR, DevDigestDefaultTimeout)
	if code != DevDigestExitPass || !strings.Contains(out, ddTestPage) || len(slept) != 0 {
		t.Fatalf("exit %d slept %v out %q", code, slept, out)
	}
	if f.auth != devDigestAuthKind+ddTestToken {
		t.Errorf("auth header %q", f.auth)
	}
	var body map[string]any
	if json.Unmarshal([]byte(f.body), &body) != nil || body["repo"] != "zz-test/www" || body["number"] != float64(7) || body["head_sha"] != ddTestHead {
		t.Errorf("body %s", f.body)
	}
}

func TestDevDigestGateFailPrintsEachBlockerInTheBuildersTail(t *testing.T) {
	var bs []devDigestBlocker
	for i := 0; i < 30; i++ { // more than fit: the tail must still carry the shown ones and say how many are left out
		bs = append(bs, devDigestBlocker{Agent: fmt.Sprintf("agent%d", i), Severity: devDigestWarning, Title: fmt.Sprintf("title %d", i),
			File: "app/x.go", Line: 10 + i, Body: strings.Repeat("why ", 400)})
	}
	bs = append(bs, devDigestBlocker{Agent: "sec", Severity: devDigestCritical, Title: "sql injection", File: "db.go", Line: 3, Body: "line one\nline two"})
	f := &ddFake{t: t, post: ddAnswer(ddState(devDigestFail, bs...))}
	code, out, _ := ddRun(t, f, ddTestPR, DevDigestDefaultTimeout)
	if code != reviewChangesExit {
		t.Fatalf("exit %d, want %d", code, reviewChangesExit)
	}
	tail := truncate(strings.TrimSpace(lastLines(out, devDigestMaxLines)), devDigestMaxChars) // what reviewChanges sends
	if tail != strings.TrimSpace(out) {
		t.Fatalf("the output (%d chars, %d lines) does not fit the builder's tail", len(out), strings.Count(out, "\n"))
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if !strings.HasPrefix(lines[1], "[critical] sec: sql injection") || strings.TrimSpace(lines[2]) != "db.go:3" || strings.TrimSpace(lines[3]) != "line one line two" {
		t.Errorf("the most severe first, one block of three lines: %q", lines[1:4])
	}
	shown := (len(lines) - 2) / 3
	for i := 0; i < shown-1; i++ {
		if !strings.Contains(out, fmt.Sprintf("agent%d: title %d\n  app/x.go:%d\n", i, i, 10+i)) {
			t.Errorf("blocker %d is not in the tail", i)
		}
	}
	if want := fmt.Sprintf("%d blocker(s), %d not shown here: %s", len(bs), len(bs)-shown, ddTestPage); lines[len(lines)-1] != want || shown == len(bs) {
		t.Errorf("last line %q, want %q", lines[len(lines)-1], want)
	}
}

func TestDevDigestGatePendingThenPassPollsWithGrowingWaits(t *testing.T) {
	f := &ddFake{t: t, post: ddAnswer(ddState(devDigestPending)),
		gets: []devDigestState{ddState(devDigestPending), ddState(devDigestPending), ddState(devDigestPending), ddState(devDigestPass)}}
	code, _, slept := ddRun(t, f, ddTestPR, DevDigestDefaultTimeout)
	want := []time.Duration{15 * time.Second, 30 * time.Second, 60 * time.Second, 60 * time.Second}
	if code != DevDigestExitPass || fmt.Sprint(slept) != fmt.Sprint(want) {
		t.Fatalf("exit %d slept %v, want 0 after %v", code, slept, want)
	}
}

func TestDevDigestGateErrorStateAndTimeoutAreFailures(t *testing.T) {
	f := &ddFake{t: t, post: ddAnswer(ddState(devDigestError))}
	if code, out, _ := ddRun(t, f, ddTestPR, DevDigestDefaultTimeout); code != DevDigestExitError || !strings.Contains(out, "error reason") {
		t.Errorf("error state: exit %d out %q", code, out)
	}
	f = &ddFake{t: t, post: ddAnswer(ddState(devDigestPending)), gets: []devDigestState{ddState(devDigestPending)}}
	code, out, slept := ddRun(t, f, ddTestPR, 2*time.Minute)
	if code != DevDigestExitError || !strings.Contains(out, "still pending") || len(slept) == 0 {
		t.Errorf("timeout: exit %d slept %v out %q", code, slept, out)
	}
}

func TestDevDigestGateRefusalsExitOneWithTheCode(t *testing.T) {
	for _, c := range []struct {
		status int
		code   string
	}{{http.StatusConflict, DevDigestHeadMoved}, {http.StatusNotFound, DevDigestRepoNotAdded}, {http.StatusUnauthorized, DevDigestUnauthorized},
		{http.StatusNotFound, DevDigestPullNotFound}, {http.StatusBadGateway, DevDigestGitHubError}} {
		f := &ddFake{t: t, post: ddRefuse(c.status, c.code)}
		if code, out, _ := ddRun(t, f, ddTestPR, DevDigestDefaultTimeout); code != DevDigestExitError || !strings.Contains(out, c.code) {
			t.Errorf("%s: exit %d out %q", c.code, code, out)
		}
	}
}

func TestDevDigestGateWithoutAPullRequestMakesNoCall(t *testing.T) {
	for _, pr := range []string{"", "https://gitlab.com/a/b/-/merge_requests/1", "https://github.com/a/b/issues/3"} {
		f := &ddFake{t: t, post: ddAnswer(ddState(devDigestPass))}
		if code, out, _ := ddRun(t, f, pr, DevDigestDefaultTimeout); code != DevDigestExitError || f.calls.Load() != 0 || !strings.Contains(out, ReviewEnvPRURL) {
			t.Errorf("%q: exit %d calls %d out %q", pr, code, f.calls.Load(), out)
		}
	}
}

func TestDevDigestGateReadsTheFilesTabSettings(t *testing.T) {
	env := Env{UserHome: t.TempDir()}
	if g := LoadDevDigestGate(env); g.Base != devDigestDefaultURL || g.Token != "" {
		t.Fatalf("no files: %q %q", g.Base, g.Token)
	}
	dir := TsrConfigDir(env)
	_ = os.MkdirAll(dir, forkModeDir)
	_ = os.WriteFile(filepath.Join(dir, devDigestURLFile), []byte("http://dd.example.com:9/\n"), forkModePlain)
	_ = os.WriteFile(filepath.Join(dir, devDigestTokenFile), []byte(ddTestToken+"\n"), forkModeSecret)
	if g := LoadDevDigestGate(env); g.Base != "http://dd.example.com:9" || g.Token != ddTestToken {
		t.Errorf("files: %q %q", g.Base, g.Token)
	}
}

// The review stage hands a fail's blockers to the builder (HM-186): a review command printing the gate's text and
// exiting as the gate does reaches the builder's re-prompt.
func TestDevDigestGateFailReachesTheBuilderThroughTheReviewStage(t *testing.T) {
	f := newReviewFix(t)
	report := devDigestReport(ddState(devDigestFail, devDigestBlocker{Agent: "sec", Severity: devDigestCritical, Title: "sql injection", File: "db.go", Line: 3, Body: "use a bound parameter"}))
	p := filepath.Join(f.dir, "report.txt")
	if err := os.WriteFile(p, []byte(report), forkModePlain); err != nil {
		t.Fatal(err)
	}
	var sent []string
	hc := f.r.Tools.HC
	f.r.Tools.HC = func(args ...string) (int, string, string) {
		if len(args) == 3 && args[0] == "send" {
			sent = append(sent, args[2])
		}
		return hc(args...)
	}
	f.set(t, fmt.Sprintf("cat %s; exit %d", p, DevDigestExitFail))
	if !f.settle(t) || f.run.State != Working || len(sent) != 1 {
		t.Fatalf("state %s prompts %d", f.run.State, len(sent))
	}
	for _, want := range []string{"[critical] sec: sql injection", "db.go:3", "use a bound parameter", "1 blocker(s), 0 not shown here: " + ddTestPage} {
		if !strings.Contains(sent[0], want) {
			t.Errorf("the builder's prompt lacks %q:\n%s", want, sent[0])
		}
	}
}
