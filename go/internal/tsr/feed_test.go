package tsr

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

const (
	feedTestToken = "tsr_pat_feed-secret-123"
	feedTestOrg   = "org-1"
)

// feedRec records what the feed reports, in order.
type feedRec struct {
	mu  sync.Mutex
	got []string
	sig chan string
}

func newFeedRec() *feedRec { return &feedRec{sig: make(chan string, 64)} }

func (r *feedRec) add(s string) {
	r.mu.Lock()
	r.got = append(r.got, s)
	r.mu.Unlock()
	r.sig <- s
}
func (r *feedRec) Connected(org string)    { r.add("connected " + org) }
func (r *feedRec) Disconnected(org string) { r.add("disconnected " + org) }
func (r *feedRec) TasksChanged(org string, ids []string) {
	if ids == nil {
		r.add("all " + org)
		return
	}
	r.add("ids " + org + " " + strings.Join(ids, ","))
}

func (r *feedRec) want(t *testing.T, s string) {
	t.Helper()
	select {
	case got := <-r.sig:
		if got != s {
			t.Fatalf("feed reported %q, want %q", got, s)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("feed never reported %q", s)
	}
}

func ev(name string, body any) string {
	b, _ := json.Marshal([]any{name, body})
	return "42" + FeedNamespace + "," + string(b)
}

// stubFeed is a Socket.IO server of the few packets: each connection runs script with read and write helpers.
func stubFeed(t *testing.T, script func(n int, read func() string, write func(string))) *httptest.Server {
	var mu sync.Mutex
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != feedPath || r.URL.Query().Get(feedEIOKey) != feedEIOVersion || r.URL.Query().Get(feedTransportKey) != feedTransport {
			http.NotFound(w, r)
			return
		}
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		mu.Lock()
		n++
		k := n
		mu.Unlock()
		ctx := r.Context()
		read := func() string {
			rctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			_, b, err := c.Read(rctx)
			if err != nil {
				return ""
			}
			return string(b)
		}
		write := func(s string) { _ = c.Write(ctx, websocket.MessageText, []byte(s)) }
		script(k, read, write)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func runFeed(t *testing.T, srv *httptest.Server, rec *feedRec) (*[]string, func()) {
	t.Helper()
	var logMu sync.Mutex
	logs := []string{}
	f, err := New(srv.URL+"/api", feedTestToken).Feed(feedTestOrg, rec, func(format string, args ...any) {
		logMu.Lock()
		logs = append(logs, fmt.Sprintf(format, args...))
		logMu.Unlock()
	})
	if err != nil {
		t.Fatal(err)
	}
	f.MinDelay, f.MaxDelay = 10*time.Millisecond, 20*time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { f.Run(ctx); close(done) }()
	return &logs, func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("Run did not return after cancel")
		}
		logMu.Lock()
		defer logMu.Unlock()
		for _, l := range logs {
			if strings.Contains(l, feedTestToken) {
				t.Errorf("token in a log line: %q", l)
			}
		}
	}
}

// The handshake carries the token, the join waits for connected, pings are answered, tasks:changed arrives with and
// without ids, and after the server closes the feed reconnects and reports connected again.
func TestFeedSession(t *testing.T) {
	joins := make(chan string, 4)
	srv := stubFeed(t, func(n int, read func() string, write func(string)) {
		write(`0{"sid":"s","pingInterval":25000,"pingTimeout":20000}`)
		auth := read()
		if auth != "40"+FeedNamespace+`,{"token":"`+feedTestToken+`"}` {
			t.Errorf("namespace connect = %q", auth)
			return
		}
		write("40" + FeedNamespace + `,{"sid":"n"}`)
		write(ev(FeedEventConnected, map[string]string{"userId": "u"}))
		joins <- read()
		if n == 1 {
			write("2")
			if p := read(); p != eioPong {
				t.Errorf("ping answered %q", p)
			}
			write(ev(FeedEventTasksChanged, map[string]any{"organizationId": feedTestOrg, "projectId": "p", "taskIds": []string{"t1", "t2"}}))
			write(ev(FeedEventTasksChanged, map[string]any{"organizationId": feedTestOrg, "projectId": "p"}))
			write(ev(FeedEventTasksChanged, map[string]any{"organizationId": "other-org", "taskIds": []string{"x"}}))
			write("1") // engine close: the feed must reconnect
			return
		}
		read() // the second connection stays until the client goes
	})
	rec := newFeedRec()
	_, stop := runFeed(t, srv, rec)
	rec.want(t, "connected "+feedTestOrg)
	if j := <-joins; j != "42"+FeedNamespace+`,["join:organization",{"organizationId":"`+feedTestOrg+`"}]` {
		t.Fatalf("join = %q", j)
	}
	rec.want(t, "ids "+feedTestOrg+" t1,t2")
	rec.want(t, "all "+feedTestOrg)
	rec.want(t, "disconnected "+feedTestOrg)
	rec.want(t, "connected "+feedTestOrg)
	<-joins
	stop()
}

// A refusal is logged with the server's reason, once, and never with the token; the feed keeps retrying.
func TestFeedRefusedNoToken(t *testing.T) {
	tries := make(chan int, 16)
	srv := stubFeed(t, func(n int, read func() string, write func(string)) {
		write(`0{"sid":"s","pingInterval":25000,"pingTimeout":20000}`)
		read()
		write(ev(FeedEventError, map[string]string{"message": "Invalid, expired or revoked access token " + feedTestToken}))
		tries <- n
	})
	rec := newFeedRec()
	logs, stop := runFeed(t, srv, rec)
	for range 3 {
		select {
		case <-tries:
		case <-time.After(5 * time.Second):
			t.Fatal("the feed stopped retrying")
		}
	}
	stop()
	refused := slices.DeleteFunc(slices.Clone(*logs), func(l string) bool { return !strings.Contains(l, "refused") })
	if len(refused) != 1 || !strings.Contains(refused[0], "[token]") {
		t.Fatalf("refusal logs = %q, want one line with the token redacted", *logs)
	}
	if len(rec.got) != 0 {
		t.Fatalf("a refused feed reported %q", rec.got)
	}
}
