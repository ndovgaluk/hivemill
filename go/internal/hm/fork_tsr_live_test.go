package hm

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"factory/go/internal/tsr"
)

const (
	tsrTestToken    = "tok-SECRET-never-shown"
	tsrTestDesc     = "description-SECRET-never-shown"
	tsrTestKeyPath  = "/api/tasks/key/"
	tsrTestListPath = "/api/tasks"
	tsrTestParentQ  = "parentTaskId"
	tsrTestStory1   = "DEV-1"
	tsrTestStory2   = "DEV-4"
	tsrTestLoose    = "DEV-6"
	tsrTestGone     = "DEV-9"
	tsrTestRated    = "DEV-7" // a task with a size and a complexity (HM-148)
	tsrTestColor    = "#2563eb"
	tsrTestFeedPath = "/socket.io/"
)

// tsrFixture is Taskosaur as the stub serves it: per key the task, per parent id its children.
type tsrFixture struct {
	mu     sync.Mutex
	reads  map[string]int   // TaskByKey calls per key
	status int              // answer every request with this status when set
	feed   http.HandlerFunc // Taskosaur's Socket.IO endpoint, when a test sets it
	srv    *httptest.Server
}

func tsrTaskJSON(id, key, typ, cat, color string) map[string]any {
	return map[string]any{"id": id, "slug": key, "title": "Title " + key, "type": typ, "color": color, "description": tsrTestDesc,
		"status": map[string]any{"name": "Status " + cat, "category": cat}, "project": map[string]any{"workspace": map[string]any{"organization": map[string]any{"id": "org-1"}}}}
}

func newTsrFixture(t *testing.T) *tsrFixture {
	f := &tsrFixture{reads: map[string]int{}}
	tasks := map[string]map[string]any{
		tsrTestStory1: tsrTaskJSON("s1", tsrTestStory1, "STORY", tsr.CategoryInProgress, tsrTestColor),
		tsrTestStory2: tsrTaskJSON("s4", tsrTestStory2, "STORY", tsr.CategoryTodo, ""),
		tsrTestLoose:  tsrTaskJSON("t6", tsrTestLoose, "TASK", tsr.CategoryTodo, tsrTestColor),
		tsrTestRated:  tsrTaskJSON("t7", tsrTestRated, "TASK", tsr.CategoryTodo, ""),
	}
	tasks[tsrTestRated]["size"], tasks[tsrTestRated]["complexity"] = TsrSizeS, 2
	kids := map[string][]map[string]any{
		"s1": {tsrTaskJSON("c2", "DEV-2", "TASK", tsr.CategoryInReview, tsrTestColor), tsrTaskJSON("c3", "DEV-3", "TASK", tsr.CategoryInProgress, "")},
		"s4": {tsrTaskJSON("c5", "DEV-5", "TASK", tsr.CategoryDone, "")},
	}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		st, feed := f.status, f.feed
		f.mu.Unlock()
		if feed != nil && r.URL.Path == tsrTestFeedPath {
			feed(w, r)
			return
		}
		if st != 0 {
			w.WriteHeader(st)
			io.WriteString(w, `{"message":"`+tsrTestDesc+`"}`)
			return
		}
		if key, ok := strings.CutPrefix(r.URL.Path, tsrTestKeyPath); ok {
			f.mu.Lock()
			f.reads[key]++
			f.mu.Unlock()
			if tk, ok := tasks[key]; ok {
				json.NewEncoder(w).Encode(tk)
				return
			}
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.URL.Path == tsrTestListPath {
			json.NewEncoder(w).Encode(map[string]any{"data": kids[r.URL.Query().Get(tsrTestParentQ)], "totalPages": 1})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *tsrFixture) readsOf(key string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reads[key]
}

// tsrRig is the console rig with goal G-001, a temp user home, and Taskosaur's url and token files pointing at base
// ("" writes no files).
func tsrRig(t *testing.T, base string, keys ...string) (*consoleRig, *SQLite, string) {
	t.Helper()
	c, s, sess, _ := controlRig(t)
	c.r.Env.UserHome = t.TempDir()
	if base != "" {
		dir := TsrConfigDir(c.r.Env)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		for name, v := range map[string]string{tsr.URLFile: base + "/api", tsr.TokenFile: tsrTestToken} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(v+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, k := range keys {
		if err := s.ForkTsrLink(k, forkGoalA, "", TsrKindStory); err != nil {
			t.Fatal(err)
		}
	}
	return c, s, sess
}

func tsrGet(t *testing.T, c *consoleRig, sess, extra string) (ForkTsrList, string) {
	t.Helper()
	w := c.do(http.MethodGet, ForkTsrGoalPath+"?"+forkTsrGoalQuery+"="+forkGoalA+extra, nil, sess, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("tsr list: %d %s", w.Code, w.Body.String())
	}
	var l ForkTsrList
	if err := json.Unmarshal(w.Body.Bytes(), &l); err != nil {
		t.Fatal(err)
	}
	return l, w.Body.String()
}

// Two stories and one loose task: three groups in link order with Orca's state rule; the token and a description
// never appear in the answer.
func TestForkTsrGoalGroups(t *testing.T) {
	f := newTsrFixture(t)
	c, _, _ := tsrRig(t, f.srv.URL, tsrTestStory1, tsrTestStory2, tsrTestLoose)
	l, body := tsrGet(t, c, "", "")
	if l.Error != "" || len(l.Groups) != 3 {
		t.Fatalf("groups: %+v", l)
	}
	g1, g2, g3 := l.Groups[0], l.Groups[1], l.Groups[2]
	if g1.Key != tsrTestStory1 || g1.Color != tsrTestColor || g2.Key != tsrTestStory2 || g3.Key != "" || len(g3.Rows) != 1 || g3.Rows[0].Key != tsrTestLoose {
		t.Errorf("order: %+v", l.Groups)
	}
	if r := g1.Rows; len(r) != 2 || r[0].State != ForkTsrStateDone || !r[0].InReview || r[0].Color != tsrTestColor || r[1].State != ForkTsrStateActive || r[1].InReview {
		t.Errorf("story 1 rows: %+v", r)
	}
	if r := g2.Rows; len(r) != 1 || r[0].State != ForkTsrStateDone || r[0].InReview || g3.Rows[0].State != ForkTsrStateTodo {
		t.Errorf("story 2 / loose rows: %+v %+v", r, g3.Rows)
	}
	if strings.Contains(body, tsrTestToken) || strings.Contains(body, tsrTestDesc) {
		t.Errorf("token or description in the answer: %s", body)
	}
}

// Every error gives its code and still lists the linked keys; a 404 marks only its own group.
func TestForkTsrGoalErrors(t *testing.T) {
	keysOnly := func(name string, l ForkTsrList, body, code string) {
		if l.Error != code || len(l.Groups) != 2 || l.Groups[0].Key != tsrTestStory1 || l.Groups[0].Title != "" || len(l.Groups[0].Rows) != 0 {
			t.Errorf("%s: %+v", name, l)
		}
		if strings.Contains(body, tsrTestDesc) || strings.Contains(body, tsrTestToken) {
			t.Errorf("%s: Taskosaur text in the answer: %s", name, body)
		}
	}
	c, _, _ := tsrRig(t, "", tsrTestStory1, tsrTestStory2)
	l, body := tsrGet(t, c, "", "")
	keysOnly("no config", l, body, ForkTsrErrNotConfigured)

	f := newTsrFixture(t)
	f.status = http.StatusUnauthorized
	c, _, _ = tsrRig(t, f.srv.URL, tsrTestStory1, tsrTestStory2)
	l, body = tsrGet(t, c, "", "")
	keysOnly("401", l, body, ForkTsrErrUnauthorized)

	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close() // connection refused
	c, _, _ = tsrRig(t, dead.URL, tsrTestStory1, tsrTestStory2)
	l, body = tsrGet(t, c, "", "")
	keysOnly("refused", l, body, ForkTsrErrUnreachable)

	f = newTsrFixture(t)
	c, _, _ = tsrRig(t, f.srv.URL, tsrTestStory1, tsrTestGone)
	l, _ = tsrGet(t, c, "", "")
	if l.Error != "" || len(l.Groups) != 2 || l.Groups[0].Missing || len(l.Groups[0].Rows) != 2 || !l.Groups[1].Missing || l.Groups[1].Key != tsrTestGone {
		t.Errorf("404: %+v", l)
	}
}

// Two reads within the TTL make one Taskosaur read per key; refresh=1 reads again only when signed in; an
// invalidation by a child's id drops the story and raises the goal's version.
func TestForkTsrGoalCache(t *testing.T) {
	f := newTsrFixture(t)
	c, _, sess := tsrRig(t, f.srv.URL, tsrTestStory1, tsrTestLoose)
	tsrGet(t, c, "", "")
	l, _ := tsrGet(t, c, "", "")
	if f.readsOf(tsrTestStory1) != 1 || f.readsOf(tsrTestLoose) != 1 {
		t.Fatalf("cached reads: %v", f.reads)
	}
	refresh := "&" + forkTsrRefreshQ + "=" + forkTsrRefreshOn
	tsrGet(t, c, "", refresh)
	if n := f.readsOf(tsrTestStory1); n != 1 {
		t.Errorf("anonymous refresh read Taskosaur: %d reads", n)
	}
	tsrGet(t, c, sess, refresh)
	if n := f.readsOf(tsrTestStory1); n != 2 {
		t.Errorf("signed-in refresh: %d reads, want 2", n)
	}
	ForkTsrInvalidate("c3") // a child of DEV-1
	l2, _ := tsrGet(t, c, "", "")
	if f.readsOf(tsrTestStory1) != 3 || f.readsOf(tsrTestLoose) != 2 || l2.Version <= l.Version {
		t.Errorf("after invalidate: reads %v, version %d then %d", f.reads, l.Version, l2.Version)
	}
}

func tsrForm(sess, goal, key, action string) url.Values {
	return forkCtlForm(sess, forkCtlGoalField, goal, forkTsrFieldKey, key, forkCtlAction, action)
}

func tsrLinked(t *testing.T, s *SQLite) string {
	t.Helper()
	links, err := s.ForkTsrLinksOfGoal(forkGoalA)
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprint(links)
}

// Link then unlink, signed in with CSRF, changes the goal's links; every refusal changes nothing.
func TestForkTsrPost(t *testing.T) {
	c, s, sess := tsrRig(t, newTsrFixture(t).srv.URL)
	if _, out := c.postJSON(forkCtlTsr, tsrForm(sess, forkGoalA, "dev-7", forkTsrLinkAct), sess); out[forkPostFlashBad] != false ||
		!strings.Contains(tsrLinked(t, s), tsrTestRated) {
		t.Fatalf("link: %v %s", out, tsrLinked(t, s))
	}
	if links, _ := s.ForkTsrLinksOfGoal(forkGoalA); links[0].TsrEstimate != (TsrEstimate{TsrSizeS, 2}) { // HM-148: read at link time
		t.Fatalf("the link's estimate: %+v", links[0])
	}
	if _, out := c.postJSON(forkCtlTsr, tsrForm(sess, forkGoalA, "DEV-7", forkTsrUnlinkAct), sess); out[forkPostFlashBad] != false || tsrLinked(t, s) != "[]" {
		t.Fatalf("unlink: %v %s", out, tsrLinked(t, s))
	}
	form := tsrForm(sess, forkGoalA, "DEV-8", forkTsrLinkAct)
	if w := c.do(http.MethodPost, forkCtlTsr, form, "", map[string]string{forkTestOrigin: consoleOrigin}); w.Code != http.StatusUnauthorized {
		t.Errorf("signed out: %d", w.Code)
	}
	bad := tsrForm(sess, forkGoalA, "DEV-8", forkTsrLinkAct)
	bad.Set(forkFieldCSRF, "zz-wrong")
	if w := c.do(http.MethodPost, forkCtlTsr, bad, sess, map[string]string{forkTestOrigin: consoleOrigin}); w.Code != http.StatusForbidden {
		t.Errorf("wrong token: %d", w.Code)
	}
	if w := c.do(http.MethodPost, forkCtlTsr, form, sess, map[string]string{forkTestOrigin: forkCtlBadOrigin}); w.Code != http.StatusForbidden {
		t.Errorf("cross-origin: %d", w.Code)
	}
	for _, f := range []url.Values{tsrForm(sess, forkGoalA, "DEV 8; drop", forkTsrLinkAct), tsrForm(sess, "G-999", "DEV-8", forkTsrLinkAct)} {
		if _, out := c.postJSON(forkCtlTsr, f, sess); out[forkPostFlashBad] != true {
			t.Errorf("%v: %v, want a failure flash", f, out)
		}
	}
	if got := tsrLinked(t, s); got != "[]" {
		t.Errorf("a refused post changed the links: %s", got)
	}
}
