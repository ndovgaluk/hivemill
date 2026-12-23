package hm

import (
	"cmp"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"factory/go/internal/tsr"
)

// The goal's live Taskosaur list (HM-158, docs/fork-console-api.md "Taskosaur list of a goal"): the keys linked to a
// goal, read live from Taskosaur through a per-key cache, and the post that links or unlinks a key. Only Taskosaur
// data and the linked keys leave the server: never the token, a description or Taskosaur's error text.

const (
	ForkTsrGoalPath  = "/api/fork/v1/tsr/goal"
	forkTsrGoalQuery = "goal"
	forkTsrRefreshQ  = "refresh"
	forkTsrRefreshOn = "1"
	forkTsrMaxKeys   = 20

	ForkTsrErrNotConfigured = "not_configured"
	ForkTsrErrUnauthorized  = "unauthorized"
	ForkTsrErrUnreachable   = "unreachable"

	ForkTsrStateTodo   = "todo"
	ForkTsrStateActive = "active"
	ForkTsrStateDone   = "done"

	forkCtlTsr         = "/act/fork/tsr"
	forkTsrFieldKey    = "key"
	forkTsrLinkAct     = "link"
	forkTsrUnlinkAct   = "unlink"
	forkTsrFlashLinked = "tsr_linked"
	forkTsrFlashUnlink = "tsr_unlinked"
	forkTsrFlashBadKey = "tsr_bad_key"
	forkTsrFlashNoGoal = "tsr_no_goal"
	forkTsrFlashNoRead = "tsr_no_read" // HM-148: the estimate could not be read, so nothing was linked
)

// ForkTsrList is the answer of ForkTsrGoalPath.
type ForkTsrList struct {
	Goal      string         `json:"goal"`
	WebURL    string         `json:"web_url"`
	Error     string         `json:"error"`
	AsOf      string         `json:"as_of"`
	Version   uint64         `json:"version"`
	Truncated bool           `json:"truncated"`
	Live      bool           `json:"live"` // the realtime feed of every organization of the list is connected (HM-159)
	Groups    []ForkTsrGroup `json:"groups"`
}

// ForkTsrGroup is a linked story with its children; Key "" is the last group, the linked keys without children.
type ForkTsrGroup struct {
	Key     string       `json:"key"`
	Title   string       `json:"title"`
	Type    string       `json:"type"`
	Color   string       `json:"color"`
	Missing bool         `json:"missing,omitempty"`
	Rows    []ForkTsrRow `json:"rows"`
}

// ForkTsrRow is one Taskosaur task of a group.
type ForkTsrRow struct {
	Key      string `json:"key"`
	Title    string `json:"title"`
	Color    string `json:"color"`
	State    string `json:"state"`
	InReview bool   `json:"in_review"`
	Status   string `json:"status"`
}

// forkTsrRead is what one Taskosaur key read gave. ID, Org and Kids are kept for the realtime feed: it maps a changed
// task id to keys and joins the organizations.
type forkTsrRead struct {
	err     string // one of the ForkTsrErr codes, or ""
	missing bool   // Taskosaur answered 404
	self    ForkTsrRow
	typ     string
	rows    []ForkTsrRow
	id, org string
	kids    []string
}

type forkTsrEntry struct {
	fetch sync.Mutex // one Taskosaur read per key in flight
	at    time.Time  // zero: never read, or dropped
	res   forkTsrRead
	goals map[string]bool // goals whose answer used this key: their version rises when it changes
}

type forkTsrCache struct {
	mu       sync.Mutex // guards keys, versions and every entry's at, res and goals
	keys     map[string]*forkTsrEntry
	versions map[string]uint64
	changed  chan struct{} // closed and replaced whenever a version rises: the event streams wait on it
}

var forkTsrCaches sync.Map // *obsServer → *forkTsrCache

func (s *obsServer) forkTsrCache() *forkTsrCache {
	v, _ := forkTsrCaches.LoadOrStore(s, &forkTsrCache{keys: map[string]*forkTsrEntry{}, versions: map[string]uint64{}, changed: make(chan struct{})})
	return v.(*forkTsrCache)
}

// ForkTsrInvalidate drops every cached key whose Taskosaur task, or one of its children, has id: the entry point of
// the realtime feed. ForkTsrInvalidateAll drops everything (the feed reconnected and may have missed events).
func ForkTsrInvalidate(id string) {
	forkTsrDropWhere(func(r forkTsrRead) bool { return r.id == id || slices.Contains(r.kids, id) })
}

func ForkTsrInvalidateAll() { forkTsrDropWhere(func(forkTsrRead) bool { return true }) }

func forkTsrDropWhere(match func(forkTsrRead) bool) {
	forkTsrCaches.Range(func(_, v any) bool {
		v.(*forkTsrCache).dropWhere(match)
		return true
	})
}

// dropWhere drops every read key that matches.
func (c *forkTsrCache) dropWhere(match func(forkTsrRead) bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, e := range c.keys {
		if !e.at.IsZero() && match(e.res) {
			c.dropLocked(e)
		}
	}
}

func (c *forkTsrCache) dropLocked(e *forkTsrEntry) {
	e.at = time.Time{}
	for g := range e.goals {
		c.bumpLocked(g)
	}
}

// bumpLocked raises goal's version and wakes every stream.
func (c *forkTsrCache) bumpLocked(goal string) {
	c.versions[goal]++
	close(c.changed)
	c.changed = make(chan struct{})
}

// watch is closed at the next version rise of any goal.
func (c *forkTsrCache) watch() <-chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.changed
}

// orgs are the Taskosaur organizations of the keys read so far: the feeds to join.
func (c *forkTsrCache) orgs() map[string]bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := map[string]bool{}
	for _, e := range c.keys {
		if e.res.org != "" {
			out[e.res.org] = true
		}
	}
	return out
}

// dropKey drops key (a link or unlink changed it) and raises goal's version.
func (c *forkTsrCache) dropKey(key, goal string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.keys[key]; e != nil && !e.at.IsZero() {
		c.dropLocked(e)
	}
	c.bumpLocked(goal)
}

func (c *forkTsrCache) version(goal string) uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.versions[goal]
}

// get answers key from the cache when it is fresh (and fresh is not asked), else reads it from Taskosaur.
func (c *forkTsrCache) get(cl *tsr.Client, key, goal string, fresh bool, now func() time.Time) forkTsrRead {
	start := now()
	c.mu.Lock()
	e := c.keys[key]
	if e == nil {
		e = &forkTsrEntry{goals: map[string]bool{}}
		c.keys[key] = e
	}
	e.goals[goal] = true
	c.mu.Unlock()
	e.fetch.Lock()
	defer e.fetch.Unlock()
	c.mu.Lock()
	// fresh: a read that started after this request did is good enough (it waited for that one)
	if !e.at.IsZero() && start.Sub(e.at) < biUIDur(biTsrCacheTTLS, time.Second) && (!fresh || !e.at.Before(start)) {
		r := e.res
		c.mu.Unlock()
		return r
	}
	c.mu.Unlock()
	r := forkTsrFetch(cl, key)
	c.mu.Lock()
	if !e.at.IsZero() && !reflect.DeepEqual(e.res, r) {
		for g := range e.goals {
			c.bumpLocked(g)
		}
	}
	e.res, e.at = r, now()
	c.mu.Unlock()
	return r
}

func forkTsrFetch(cl *tsr.Client, key string) forkTsrRead {
	t, err := cl.TaskByKey(key)
	if err != nil {
		return forkTsrErrRead(err)
	}
	kids, err := cl.Children(t)
	if err != nil {
		return forkTsrErrRead(err)
	}
	r := forkTsrRead{self: forkTsrRowOf(t), typ: t.Type, id: t.ID, org: t.OrganizationID()}
	for _, k := range kids {
		r.rows = append(r.rows, forkTsrRowOf(k))
		r.kids = append(r.kids, k.ID)
	}
	return r
}

// forkTsrErrRead keeps only the code of a failure: Taskosaur's own text never reaches the answer.
func forkTsrErrRead(err error) forkTsrRead {
	var te *tsr.Error
	if errors.As(err, &te) {
		switch te.Status {
		case http.StatusNotFound:
			return forkTsrRead{missing: true}
		case http.StatusUnauthorized, http.StatusForbidden:
			return forkTsrRead{err: ForkTsrErrUnauthorized}
		}
	}
	return forkTsrRead{err: ForkTsrErrUnreachable}
}

// forkTsrRowOf applies Orca's state rule: IN_REVIEW and DONE are done (IN_REVIEW also in review), IN_PROGRESS active.
func forkTsrRowOf(t tsr.Task) ForkTsrRow {
	row := ForkTsrRow{Key: t.Key, Title: t.Title, Color: t.Color, State: ForkTsrStateTodo, Status: t.Status.Name}
	switch t.Status.Category {
	case tsr.CategoryInReview:
		row.State, row.InReview = ForkTsrStateDone, true
	case tsr.CategoryDone:
		row.State = ForkTsrStateDone
	case tsr.CategoryInProgress:
		row.State = ForkTsrStateActive
	}
	return row
}

// ForkTsrGoal is the live Taskosaur list of goal; nil with the HTTP code and a reason when there is none.
func (s *obsServer) ForkTsrGoal(goal string, fresh bool) (*ForkTsrList, int, string) {
	if !goalDepRe.MatchString(goal) {
		return nil, http.StatusBadRequest, flowErrBadGoal
	}
	if _, err := s.r.Store.Goal(goal); err != nil {
		return nil, http.StatusNotFound, err.Error()
	}
	sq, ok := s.r.Store.(*SQLite)
	if !ok {
		return nil, http.StatusInternalServerError, ForkTsrErrNotConfigured
	}
	links, err := sq.ForkTsrLinksOfGoal(goal)
	if err != nil {
		return nil, http.StatusInternalServerError, err.Error()
	}
	slices.SortStableFunc(links, func(a, b TsrLink) int { return cmp.Or(cmp.Compare(a.Created, b.Created), cmp.Compare(a.Key, b.Key)) })
	out := &ForkTsrList{Goal: goal, WebURL: forkTsrDerived(s.r.Store).WebURL, AsOf: s.now().Format(time.RFC3339), Groups: []ForkTsrGroup{}}
	if len(links) > forkTsrMaxKeys {
		links, out.Truncated = links[:forkTsrMaxKeys], true
	}
	keysOnly := func(code string) (*ForkTsrList, int, string) {
		out.Error = code
		for _, l := range links {
			out.Groups = append(out.Groups, ForkTsrGroup{Key: l.Key, Rows: []ForkTsrRow{}})
		}
		return out, http.StatusOK, ""
	}
	cl, err := tsr.Load(TsrConfigDir(s.r.Env))
	if err != nil {
		return keysOnly(ForkTsrErrNotConfigured)
	}
	cl = cl.Once()
	c := s.forkTsrCache()
	reads := make([]forkTsrRead, len(links))
	done := make(chan int, len(links))
	for i, l := range links {
		go func() { reads[i] = c.get(cl, l.Key, goal, fresh, s.now); done <- i }()
	}
	deadline := time.After(tsr.Timeout()) // a slow Taskosaur bounds this answer only; the reads go on filling the cache
	for n := 0; n < len(links); n++ {
		select {
		case <-done:
		case <-deadline:
			out.Version = c.version(goal)
			return keysOnly(ForkTsrErrUnreachable)
		}
	}
	out.Version = c.version(goal)
	feeds := s.forkTsrFeeds()
	feeds.kickNow() // a new organization starts its feed without waiting for the next scan
	orgs := map[string]bool{}
	for _, r := range reads {
		if r.org != "" {
			orgs[r.org] = true
		}
	}
	out.Live = feeds.allLive(orgs)
	var loose []ForkTsrRow
	for i, r := range reads {
		switch {
		case r.err != "":
			return keysOnly(r.err)
		case r.missing:
			out.Groups = append(out.Groups, ForkTsrGroup{Key: links[i].Key, Missing: true, Rows: []ForkTsrRow{}})
		case len(r.rows) == 0:
			loose = append(loose, r.self)
		default:
			out.Groups = append(out.Groups, ForkTsrGroup{Key: r.self.Key, Title: r.self.Title, Type: r.typ, Color: r.self.Color, Rows: r.rows})
		}
	}
	if loose != nil {
		out.Groups = append(out.Groups, ForkTsrGroup{Rows: loose})
	}
	return out, http.StatusOK, ""
}

// forkTsrAPI answers ForkTsrGoalPath and ForkTsrEventsPath (true: the request was one of them). refresh=1 skips the cache only for a
// signed-in session, so an anonymous reader cannot make the server hammer Taskosaur.
func (s *obsServer) forkTsrAPI(w http.ResponseWriter, req *http.Request) bool {
	if req.URL.Path == ForkTsrEventsPath {
		if req.Method != http.MethodGet {
			forkJSON(w, req, http.StatusMethodNotAllowed, map[string]string{forkErrorKey: req.Method})
			return true
		}
		s.forkTsrStream(w, req) // HM-159: fork_tsr_feed.go
		return true
	}
	if req.URL.Path != ForkTsrGoalPath {
		return false
	}
	if req.Method != http.MethodGet && req.Method != http.MethodHead {
		forkJSON(w, req, http.StatusMethodNotAllowed, map[string]string{forkErrorKey: req.Method})
		return true
	}
	q := req.URL.Query()
	fresh := q.Get(forkTsrRefreshQ) == forkTsrRefreshOn && forkSession(s.consoleDir(), req, s.now()) != ""
	l, code, msg := s.ForkTsrGoal(q.Get(forkTsrGoalQuery), fresh)
	if l == nil {
		forkJSON(w, req, code, map[string]string{forkErrorKey: msg})
		return true
	}
	forkJSON(w, req, http.StatusOK, l)
	return true
}

// forkTsrPost links or unlinks a Taskosaur key to a goal (forkControlPost, behind sign-in, CSRF and same origin). The
// result is a flash code, never request text; no confirm step.
func (s *obsServer) forkTsrPost(w http.ResponseWriter, req *http.Request) {
	f := req.PostForm
	back := safeBack(f.Get(forkFieldBack))
	goal := strings.ToUpper(strings.TrimSpace(f.Get(forkCtlGoalField)))
	key := strings.ToUpper(strings.TrimSpace(f.Get(forkTsrFieldKey)))
	action := f.Get(forkCtlAction)
	if action != forkTsrLinkAct && action != forkTsrUnlinkAct {
		http.Error(w, "action: link or unlink", http.StatusBadRequest)
		return
	}
	sq, ok := s.r.Store.(*SQLite)
	if !ok {
		http.Error(w, ForkTsrErrNotConfigured, http.StatusInternalServerError)
		return
	}
	code := forkTsrFlashBadKey
	if forkTsrKeyRE.MatchString(key) {
		code = forkTsrFlashNoGoal
		if _, err := s.r.Store.Goal(goal); goalDepRe.MatchString(goal) && err == nil {
			var err error
			if action == forkTsrLinkAct {
				est, rerr := s.forkTsrEstimate(key)
				if rerr != nil {
					forkCtlFlash(w, req, forkTsrFlashNoRead)
					http.Redirect(w, req, back, http.StatusSeeOther)
					return
				}
				err, code = sq.ForkTsrLinkEstimated(key, goal, "", TsrKindStory, est), forkTsrFlashLinked
			} else {
				err, code = sq.ForkTsrUnlink(key, goal, ""), forkTsrFlashUnlink
			}
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			s.forkTsrCache().dropKey(key, goal)
			s.consoleAudit(req, HoldScopeGoal+" "+goal, "", action+" "+key)
		}
	}
	forkCtlFlash(w, req, code)
	http.Redirect(w, req, back, http.StatusSeeOther)
}

// forkTsrEstimate reads key's size and complexity from Taskosaur for a link (HM-148).
func (s *obsServer) forkTsrEstimate(key string) (*TsrEstimate, error) {
	cl, err := tsr.Load(TsrConfigDir(s.r.Env))
	if err != nil {
		return nil, err
	}
	t, err := cl.TaskByKey(key)
	if err != nil {
		return nil, err
	}
	return &TsrEstimate{Size: t.Size, Complexity: t.Complexity}, nil
}
