package hm

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"factory/go/internal/tsr"
)

// tsrFeedStub is Taskosaur's /events namespace: it accepts the token, says connected, records the join, then sends
// every packet put on push.
func tsrFeedStub(t *testing.T, push chan string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		ctx := r.Context()
		send := func(s string) { _ = c.Write(ctx, websocket.MessageText, []byte(s)) }
		send(`0{"sid":"s","pingInterval":25000,"pingTimeout":20000}`)
		if _, b, err := c.Read(ctx); err != nil || !strings.Contains(string(b), tsrTestToken) {
			return
		}
		send("40" + tsr.FeedNamespace + `,{"sid":"n"}`)
		send("42" + tsr.FeedNamespace + `,["` + tsr.FeedEventConnected + `",{}]`)
		go func() { // the join and anything else the client says
			for {
				if _, _, err := c.Read(ctx); err != nil {
					return
				}
			}
		}()
		for {
			select {
			case p := <-push:
				send(p)
			case <-ctx.Done():
				return
			}
		}
	}
}

func tsrWaitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("never: %s", what)
}

// The feed starts for the organization of the listed keys, the list says live, tasks:changed with a child's id
// reads only that story again, and stopping the server stops the feed.
func TestForkTsrFeedWiring(t *testing.T) {
	f := newTsrFixture(t)
	push := make(chan string, 4)
	f.feed = tsrFeedStub(t, push)
	c, _, _ := tsrRig(t, f.srv.URL, tsrTestStory1, tsrTestLoose)
	s := c.h.(*obsServer)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.forkTsrFeedRun(ctx); close(done) }()
	defer func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("the feeds outlived the server")
		}
	}()
	if l, _ := tsrGet(t, c, "", ""); l.Live {
		t.Fatal("live before any feed connected")
	}
	tsrWaitFor(t, "the list says live", func() bool { l, _ := tsrGet(t, c, "", ""); return l.Live })
	before, _ := tsrGet(t, c, "", "")
	story, loose := f.readsOf(tsrTestStory1), f.readsOf(tsrTestLoose)
	changed := func(id string) string {
		return "42" + tsr.FeedNamespace + `,["` + tsr.FeedEventTasksChanged + `",{"organizationId":"org-1","taskIds":["` + id + `"]}]`
	}
	push <- changed("unrelated-id") // handled before the next one: it must change nothing
	push <- changed("c3")
	var after ForkTsrList
	tsrWaitFor(t, "the story is read again", func() bool { after, _ = tsrGet(t, c, "", ""); return f.readsOf(tsrTestStory1) > story })
	if f.readsOf(tsrTestStory1) != story+1 || f.readsOf(tsrTestLoose) != loose || after.Version <= before.Version {
		t.Errorf("reads %v (story was %d, loose %d), version %d then %d", f.reads, story, loose, before.Version, after.Version)
	}
	cancel()
	<-done
	if l, _ := tsrGet(t, c, "", ""); l.Live {
		t.Error("still live after the server stopped")
	}
}

// The event stream sends the version first and again when it rises, refuses the 33rd stream, and ends when the
// server stops.
func TestForkTsrEventStream(t *testing.T) {
	f := newTsrFixture(t)
	c, _, _ := tsrRig(t, f.srv.URL, tsrTestStory1)
	s := c.h.(*obsServer)
	tsrGet(t, c, "", "") // the goal's answer now uses DEV-1
	srv := httptest.NewServer(s)
	defer srv.Close()
	url := srv.URL + ForkTsrEventsPath + "?" + forkTsrGoalQuery + "=" + forkGoalA
	res, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != forkTsrStreamType {
		t.Fatalf("stream: %d %q", res.StatusCode, res.Header.Get("Content-Type"))
	}
	lines := bufio.NewScanner(res.Body)
	next := func() uint64 {
		t.Helper()
		for lines.Scan() {
			if d, ok := strings.CutPrefix(lines.Text(), "data: "); ok {
				var e struct{ Version uint64 }
				if err := json.Unmarshal([]byte(d), &e); err != nil {
					t.Fatal(err)
				}
				return e.Version
			}
		}
		t.Fatal("the stream ended")
		return 0
	}
	v1 := next()
	ForkTsrInvalidate("c3")
	if v2 := next(); v2 <= v1 {
		t.Fatalf("version %d after %d", v2, v1)
	}
	m := s.forkTsrFeeds()
	m.streams.Add(forkTsrMaxStreams - 1) // with the open one: full
	if r2, err := http.Get(url); err != nil || r2.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("33rd stream: %v %v", r2.StatusCode, err)
	}
	m.streams.Add(-(forkTsrMaxStreams - 1))
	if r3, _ := http.Get(srv.URL + ForkTsrEventsPath + "?" + forkTsrGoalQuery + "=nope"); r3.StatusCode != http.StatusBadRequest {
		t.Errorf("bad goal: %d", r3.StatusCode)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s.forkTsrFeedRun(ctx) // a stopped server
	for lines.Scan() {
	}
}

// Without the config files no feed starts and the list still answers, not live.
func TestForkTsrFeedNoConfig(t *testing.T) {
	c, _, _ := tsrRig(t, "", tsrTestStory1)
	s := c.h.(*obsServer)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.forkTsrFeedRun(ctx); close(done) }()
	if l, _ := tsrGet(t, c, "", ""); l.Live || l.Error != ForkTsrErrNotConfigured {
		t.Fatalf("list without config: live %v, error %q", l.Live, l.Error)
	}
	m := s.forkTsrFeeds()
	m.kickNow()
	time.Sleep(50 * time.Millisecond)
	m.mu.Lock()
	n := len(m.run)
	m.mu.Unlock()
	cancel()
	<-done
	if n != 0 {
		t.Fatalf("%d feeds without config", n)
	}
}

// The stream answers a loopback Host only, as every page.
func TestForkTsrEventStreamHost(t *testing.T) {
	c, _, _ := tsrRig(t, "", tsrTestStory1)
	req := httptest.NewRequest(http.MethodGet, ForkTsrEventsPath+"?"+forkTsrGoalQuery+"="+forkGoalA, nil)
	req.Host = "factory.example.com"
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, req)
	if w.Code == http.StatusOK || strings.Contains(w.Header().Get("Content-Type"), forkTsrStreamType) {
		t.Fatalf("a DNS Host got the stream: %d", w.Code)
	}
}
