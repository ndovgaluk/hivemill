package hm

// HM-159: Taskosaur's realtime feed keeps the goal lists of fork_tsr_live.go current, and an event stream tells open
// goal pages when a list changed. The feeds run only while the console server runs (seam S86 in serveObsTracked):
// one per Taskosaur organization of the keys read so far, with the factory's own token.

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"factory/go/internal/tsr"
)

const (
	ForkTsrEventsPath    = "/api/fork/v1/tsr/events"
	ForkTsrEventChanged  = "changed"
	forkTsrKeepAlive     = 25 * time.Second
	forkTsrFeedScan      = 30 * time.Second // how often the feeds follow the organizations in the cache, besides a kick
	forkTsrStreamType    = "text/event-stream"
	forkTsrNoCache       = "no-cache"
	forkTsrKeepAliveLine = ": keep-alive\n\n"
)

// forkTsrFeeds is one console server's set of feeds.
type forkTsrFeeds struct {
	mu      sync.Mutex
	run     map[string]context.CancelFunc // organization → its feed's stop
	live    map[string]bool               // organization → its feed is connected
	kick    chan struct{}                 // a list read: follow the cache's organizations now
	done    chan struct{}                 // closed when the server stopped: the streams end
	streams atomic.Int32
}

var forkTsrFeedSets sync.Map // *obsServer → *forkTsrFeeds

func (s *obsServer) forkTsrFeeds() *forkTsrFeeds {
	v, _ := forkTsrFeedSets.LoadOrStore(s, &forkTsrFeeds{run: map[string]context.CancelFunc{}, live: map[string]bool{},
		kick: make(chan struct{}, 1), done: make(chan struct{})})
	return v.(*forkTsrFeeds)
}

func (m *forkTsrFeeds) kickNow() {
	select {
	case m.kick <- struct{}{}:
	default:
	}
}

// allLive: orgs is not empty and every one of its feeds is connected.
func (m *forkTsrFeeds) allLive(orgs map[string]bool) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for o := range orgs {
		if !m.live[o] {
			return false
		}
	}
	return len(orgs) > 0
}

func (m *forkTsrFeeds) setLive(org string, on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, running := m.run[org]; running || !on {
		m.live[org] = on
	}
}

// forkTsrFeedRun follows the cache's organizations until ctx ends, then stops every feed and waits for them: no
// goroutine of it outlives the server.
func (s *obsServer) forkTsrFeedRun(ctx context.Context) {
	m := s.forkTsrFeeds()
	var wg sync.WaitGroup
	defer func() {
		m.mu.Lock()
		for _, stop := range m.run {
			stop()
		}
		m.run, m.live = map[string]context.CancelFunc{}, map[string]bool{}
		m.mu.Unlock()
		wg.Wait()
		close(m.done)
	}()
	tick := time.NewTicker(forkTsrFeedScan)
	defer tick.Stop()
	for {
		s.forkTsrFeedSync(ctx, m, &wg)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-m.kick:
		}
	}
}

// forkTsrFeedSync starts a feed for every organization in the cache and stops the others; none without the config.
func (s *obsServer) forkTsrFeedSync(ctx context.Context, m *forkTsrFeeds, wg *sync.WaitGroup) {
	want := s.forkTsrCache().orgs()
	cl, err := tsr.Load(TsrConfigDir(s.r.Env))
	if err != nil {
		want = nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for org, stop := range m.run {
		if !want[org] {
			stop()
			delete(m.run, org)
			delete(m.live, org)
		}
	}
	for org := range want {
		if _, ok := m.run[org]; ok {
			continue
		}
		f, err := cl.Feed(org, forkTsrFeedEvents{c: s.forkTsrCache(), m: m}, forkTsrLogf)
		if err != nil {
			continue
		}
		fctx, stop := context.WithCancel(ctx)
		m.run[org] = stop
		wg.Add(1)
		go func() {
			defer wg.Done()
			f.Run(fctx)
		}()
	}
}

func forkTsrLogf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "hivemill: "+format+"\n", args...)
}

// forkTsrFeedEvents applies one feed's events to the cache.
type forkTsrFeedEvents struct {
	c *forkTsrCache
	m *forkTsrFeeds
}

// Connected: anything may have changed while the feed was away, so every key of the organization is read again.
func (e forkTsrFeedEvents) Connected(org string) {
	e.m.setLive(org, true)
	e.c.dropWhere(func(r forkTsrRead) bool { return r.org == org })
}

func (e forkTsrFeedEvents) Disconnected(org string) { e.m.setLive(org, false) }

// TasksChanged drops the keys whose task or a child of it changed; without ids, every key of the organization.
func (e forkTsrFeedEvents) TasksChanged(org string, ids []string) {
	if ids == nil {
		e.c.dropWhere(func(r forkTsrRead) bool { return r.org == org })
		return
	}
	e.c.dropWhere(func(r forkTsrRead) bool {
		return slices.Contains(ids, r.id) || slices.ContainsFunc(r.kids, func(k string) bool { return slices.Contains(ids, k) })
	})
}

// forkTsrStream answers ForkTsrEventsPath: a changed event with the goal's version on connect and at every rise, a
// keep-alive comment every 25 s. Nothing but the goal id and a number goes out; at most forkTsrMaxStreams at once.
func (s *obsServer) forkTsrStream(w http.ResponseWriter, req *http.Request) {
	goal := req.URL.Query().Get(forkTsrGoalQuery)
	if !goalDepRe.MatchString(goal) {
		forkJSON(w, req, http.StatusBadRequest, map[string]string{forkErrorKey: flowErrBadGoal})
		return
	}
	if _, err := s.r.Store.Goal(goal); err != nil {
		forkJSON(w, req, http.StatusNotFound, map[string]string{forkErrorKey: err.Error()})
		return
	}
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	m := s.forkTsrFeeds()
	if m.streams.Add(1) > int32(BuiltinInt(s.r.Store, biTsrMaxStreams)) {
		m.streams.Add(-1)
		http.Error(w, "too many event streams", http.StatusServiceUnavailable)
		return
	}
	defer m.streams.Add(-1)
	h := w.Header()
	h.Set("Content-Type", forkTsrStreamType)
	h.Set("Cache-Control", forkTsrNoCache)
	w.WriteHeader(http.StatusOK)
	c := s.forkTsrCache()
	keep := time.NewTicker(forkTsrKeepAlive)
	defer keep.Stop()
	sent := false
	var last uint64
	for {
		woke := c.watch() // before the read, so a rise in between is not lost
		if v := c.version(goal); !sent || v != last {
			fmt.Fprintf(w, "event: %s\ndata: {\"goal\":%q,\"version\":%d}\n\n", ForkTsrEventChanged, goal, v)
			fl.Flush()
			sent, last = true, v
		}
		select {
		case <-woke:
		case <-keep.C:
			fmt.Fprint(w, forkTsrKeepAliveLine)
			fl.Flush()
		case <-req.Context().Done():
			return
		case <-m.done:
			return
		}
	}
}
