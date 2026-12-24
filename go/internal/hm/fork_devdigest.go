package hm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// HM-186: `hivemill devdigest-gate`, a project's review command (review.go) that asks DevDigest's gate
// (POST /gate, GET /gate/{id}) whether a pull request's head may merge. docs/fork-devdigest.md.

const (
	DevDigestGateWord       = "devdigest-gate"
	DevDigestDefaultTimeout = 20 * time.Minute

	devDigestURLFile    = "devdigest-url"
	devDigestTokenFile  = "devdigest-token"
	devDigestDefaultURL = "http://127.0.0.1:3101"

	devDigestRouteGate = "/gate"
	devDigestAuthName  = "Authorization"
	devDigestAuthKind  = "Bearer "
	devDigestJSONType  = "application/json"
	devDigestTypeName  = "Content-Type"

	devDigestPending = "pending"
	devDigestPass    = "pass"
	devDigestFail    = "fail"
	devDigestError   = "error"

	// the error codes of DevDigest's contract (api/specs/http-api.md, Rules and Gate)
	DevDigestHeadMoved      = "head_moved"
	DevDigestRepoNotAdded   = "repo_not_imported"
	DevDigestPullNotFound   = "pull_not_found"
	DevDigestGitHubError    = "github_error"
	DevDigestUnauthorized   = "unauthorized"
	devDigestUnknownCode    = "unknown"
	devDigestCritical       = "critical"
	devDigestWarning        = "warning"
	devDigestSuggestion     = "suggestion"
	devDigestFirstWait      = 15 * time.Second
	devDigestMaxWait        = 60 * time.Second
	devDigestRequestTimeout = 60 * time.Second

	// exit codes: pass, changes requested (reviewChangesExit) and an infrastructure failure
	DevDigestExitPass  = 0
	DevDigestExitFail  = reviewChangesExit
	DevDigestExitError = 1

	// the review stage's environment (review.go reviewStage)
	ReviewEnvPRURL = "HIVEMILL_PR_URL"
	ReviewEnvHead  = "HIVEMILL_HEAD"

	// the review stage hands the builder the last 60 lines, at most 6000 characters (review.go reviewChanges)
	devDigestMaxLines = 60
	devDigestMaxChars = 6000
	devDigestCutText  = 200
	devDigestCutBody  = 300
)

var (
	devDigestPRURL = regexp.MustCompile(`^https://github\.com/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)/pull/(\d+)/?$`)
	devDigestRank  = map[string]int{devDigestCritical: 3, devDigestWarning: 2, devDigestSuggestion: 1}
)

// DevDigestGate is one gate call. Sleep is time.Sleep outside tests.
type DevDigestGate struct {
	Base, Token string
	Client      *http.Client
	Sleep       func(time.Duration)
	Timeout     time.Duration
}

type devDigestBlocker struct {
	Agent    string `json:"agent"`
	Severity string `json:"severity"`
	Title    string `json:"title"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Body     string `json:"body"`
}

type devDigestState struct {
	ID       string             `json:"id"`
	State    string             `json:"state"`
	HeadSHA  string             `json:"head_sha"`
	Reason   string             `json:"reason"`
	Blockers []devDigestBlocker `json:"blockers"`
	URL      string             `json:"url"`
}

type devDigestErr struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// LoadDevDigestGate reads the address and token the Files tab saves (TsrConfigDir: devdigest-url, devdigest-token).
// No address file is the default address; no token file sends no token (a DevDigest without one needs none).
func LoadDevDigestGate(env Env) DevDigestGate {
	dir := TsrConfigDir(env)
	base, ok := forkReadTrim(filepath.Join(dir, devDigestURLFile))
	if !ok || base == "" {
		base = devDigestDefaultURL
	}
	token, _ := forkReadTrim(filepath.Join(dir, devDigestTokenFile))
	return DevDigestGate{Base: strings.TrimRight(base, "/"), Token: token, Client: &http.Client{Timeout: devDigestRequestTimeout},
		Sleep: time.Sleep, Timeout: DevDigestDefaultTimeout}
}

// Run gates the pull request at prURL on head and prints the outcome; the exit code is the review stage's.
func (g DevDigestGate) Run(prURL, head string, out io.Writer) int {
	m := devDigestPRURL.FindStringSubmatch(prURL)
	if m == nil || head == "" {
		fmt.Fprintf(out, "devdigest-gate: %s must be a GitHub pull request address and %s a commit (got %q, %q)\n",
			ReviewEnvPRURL, ReviewEnvHead, prURL, head)
		return DevDigestExitError
	}
	number, _ := strconv.Atoi(m[2])
	body, _ := json.Marshal(map[string]any{"repo": m[1], "number": number, "head_sha": head})
	st, err := g.call(http.MethodPost, devDigestRouteGate, body)
	// shortcut: the timeout counts the waits between polls, not the requests; review_timeout_s still ends the job.
	waited, wait := time.Duration(0), devDigestFirstWait
	for err == nil && st.State == devDigestPending {
		if waited >= g.Timeout {
			fmt.Fprintf(out, "devdigest-gate: still pending after %s: %s %s\n", g.Timeout, st.Reason, st.URL)
			return DevDigestExitError
		}
		g.Sleep(wait)
		waited += wait
		wait = min(2*wait, devDigestMaxWait)
		st, err = g.call(http.MethodGet, devDigestRouteGate+"/"+url.PathEscape(st.ID), nil)
	}
	if err != nil {
		fmt.Fprintln(out, "devdigest-gate:", err)
		return DevDigestExitError
	}
	switch st.State {
	case devDigestPass:
		fmt.Fprintf(out, "DevDigest gate: pass: %s %s\n", st.Reason, st.URL)
		return DevDigestExitPass
	case devDigestFail:
		fmt.Fprint(out, devDigestReport(st))
		return DevDigestExitFail
	}
	fmt.Fprintf(out, "devdigest-gate: state %s: %s %s\n", st.State, st.Reason, st.URL)
	return DevDigestExitError
}

// call does one request; an answer other than 200 is an error carrying DevDigest's code and message.
func (g DevDigestGate) call(method, route string, body []byte) (devDigestState, error) {
	var st devDigestState
	req, err := http.NewRequest(method, g.Base+route, bytes.NewReader(body))
	if err != nil {
		return st, err
	}
	if body != nil {
		req.Header.Set(devDigestTypeName, devDigestJSONType)
	}
	if g.Token != "" {
		req.Header.Set(devDigestAuthName, devDigestAuthKind+g.Token)
	}
	resp, err := g.Client.Do(req)
	if err != nil {
		return st, fmt.Errorf("%s %s: %w", method, route, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		var e devDigestErr
		_ = json.Unmarshal(b, &e)
		return st, fmt.Errorf("%s %s: HTTP %d %s: %s", method, route, resp.StatusCode, or(e.Error.Code, devDigestUnknownCode), e.Error.Message)
	}
	if err := json.Unmarshal(b, &st); err != nil {
		return st, fmt.Errorf("%s %s: not a gate answer: %w", method, route, err)
	}
	return st, nil
}

// devDigestReport is a fail's text, sized for the builder's re-prompt: most severe first, three lines a blocker,
// as many as fit, then a line with the count and the page.
func devDigestReport(st devDigestState) string {
	bs := append([]devDigestBlocker(nil), st.Blockers...)
	sort.SliceStable(bs, func(i, j int) bool { return devDigestRank[bs[i].Severity] > devDigestRank[bs[j].Severity] })
	flat := func(s string, n int) string { return truncate(strings.Join(strings.Fields(s), " "), n) }
	head := fmt.Sprintf("DevDigest gate: fail: %s\n", flat(st.Reason, devDigestCutText))
	foot := func(shown int) string {
		return fmt.Sprintf("%d blocker(s), %d not shown here: %s\n", len(bs), len(bs)-shown, flat(st.URL, devDigestCutText))
	}
	var b strings.Builder
	b.WriteString(head)
	lines, shown := 1, 0
	for _, x := range bs {
		where := x.File
		if x.Line > 0 {
			where += ":" + strconv.Itoa(x.Line)
		}
		block := fmt.Sprintf("[%s] %s: %s\n  %s\n  %s\n", flat(x.Severity, devDigestCutText), flat(x.Agent, devDigestCutText),
			flat(x.Title, devDigestCutText), flat(where, devDigestCutText), flat(x.Body, devDigestCutBody))
		if lines+3+1 > devDigestMaxLines || b.Len()+len(block)+len(foot(shown+1)) > devDigestMaxChars {
			break
		}
		b.WriteString(block)
		lines, shown = lines+3, shown+1
	}
	b.WriteString(foot(shown))
	return b.String()
}
