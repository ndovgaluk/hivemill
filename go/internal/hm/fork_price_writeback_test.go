package hm

import (
	"encoding/json"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"factory/go/internal/tsr"
)

const priceTestAuth = "zz-price-auth-never-shown"

// priceTsr is a Taskosaur stub that knows priceTestKey and records the actualCost of each PATCH; down answers 500.
type priceTsr struct {
	mu      sync.Mutex
	down    bool
	noCosts bool                     // a Taskosaur without the cost entries route (TSK-690): 404 there
	costs   []float64                // actualCost of each PATCH
	entries map[string]tsr.CostEntry // the cost entries by externalKey, replaced like Taskosaur does
	posts   int
}

func newPriceTsr(t *testing.T, r *Runner) *priceTsr {
	t.Helper()
	f := &priceTsr{entries: map[string]tsr.CostEntry{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.down {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if q.Method == http.MethodPost && strings.HasSuffix(q.URL.Path, "/costs") {
			if f.noCosts {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			var b struct{ Entries []tsr.CostEntry }
			json.NewDecoder(q.Body).Decode(&b)
			for _, e := range b.Entries {
				f.entries[e.ExternalKey] = e
			}
			f.posts++
		}
		if q.Method == http.MethodPatch {
			var b map[string]float64
			json.NewDecoder(q.Body).Decode(&b)
			f.costs = append(f.costs, b["actualCost"])
		}
		json.NewEncoder(w).Encode(tsr.Task{ID: "id-1", Key: priceTestKey})
	}))
	t.Cleanup(srv.Close)
	dir := TsrConfigDir(r.Env)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, v := range map[string]string{tsr.URLFile: srv.URL + "/api", tsr.TokenFile: priceTestAuth} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(v+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

// A story writes the sum of every session of its goal to the story key when a run's sessions end, on a Taskosaur
// without cost entries (404); a Taskosaur error is an event without the token, and the next call writes.
func TestForkPriceWriteBack(t *testing.T) {
	r, s, run := spentBeforeRetry(t)
	one := SessionCosts(r.Env.UserHome, []string{"previous"})["previous"]
	other, err := s.AddTask(priceTestGoal, "zz-test second", "spec", "1. x - cmd:true => 0", "todo", "[]", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AddSession(Session{SID: priceTestJudge, Task: other, Role: "judge", Agent: "j", Started: time.Now().Format(time.RFC3339)}); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(r.Env.UserHome, ".claude", "projects", "fixture")
	b, _ := os.ReadFile(filepath.Join(dir, "previous.jsonl"))
	if err := os.WriteFile(filepath.Join(dir, priceTestJudge+".jsonl"), []byte(strings.ReplaceAll(string(b), `"r1"`, `"r2"`)), 0o600); err != nil {
		t.Fatal(err)
	}
	priceLink(t, s, priceTestGoal, "", TsrKindStory, TsrSizeS)
	f := newPriceTsr(t, r)
	f.noCosts = true // the actualCost PATCH is the fallback of a Taskosaur without cost entries
	f.down = true
	r.endSessions(run)
	var detail string
	if err := s.db.QueryRow(`SELECT detail FROM events WHERE action=?`, forkPriceWriteFailed).Scan(&detail); err != nil {
		t.Fatalf("no failure event: %v", err)
	}
	if strings.Contains(detail, priceTestAuth) {
		t.Fatalf("the token is in the event: %q", detail)
	}
	f.down = false
	r.endSessions(run)
	if want := math.Round(2*one*100) / 100; len(f.costs) != 1 || f.costs[0] != want {
		t.Fatalf("written %v, want one write of both sessions %v", f.costs, want)
	}
}

// HM-185: a run's end records one cost entry per role and model (source hivemill, key {goal}:{role}:{model}) and no
// actualCost PATCH; recording again leaves the same entries; an unreachable Taskosaur is an event, not a failure.
func TestForkCostEntriesPerRoleAndModel(t *testing.T) {
	r, s, run := spentBeforeRetry(t)
	other, err := s.AddTask(priceTestGoal, "zz-test second", "spec", "1. x - cmd:true => 0", "todo", "[]", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AddSession(Session{SID: priceTestJudge, Task: other, Role: "judge", Agent: "j", Started: time.Now().Format(time.RFC3339)}); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(r.Env.UserHome, ".claude", "projects", "fixture")
	b, _ := os.ReadFile(filepath.Join(dir, "previous.jsonl"))
	if err := os.WriteFile(filepath.Join(dir, priceTestJudge+".jsonl"), []byte(strings.ReplaceAll(string(b), `"r1"`, `"r2"`)), 0o600); err != nil {
		t.Fatal(err)
	}
	priceLink(t, s, priceTestGoal, "", TsrKindStory, TsrSizeS)
	f := newPriceTsr(t, r)
	r.endSessions(run)
	first := maps.Clone(f.entries)
	r.endSessions(run)
	if len(f.costs) != 0 {
		t.Fatalf("actualCost was PATCHed %v; Taskosaur sums the entries", f.costs)
	}
	if f.posts != 2 || !maps.Equal(first, f.entries) {
		t.Fatalf("posts %d, entries %v then %v: want the same entries twice", f.posts, first, f.entries)
	}
	usd := SessionCosts(r.Env.UserHome, []string{"previous", priceTestJudge})
	roles := map[string]string{}
	var sum float64
	for _, e := range f.entries {
		if e.Source != forkCostSource || e.Model == "" || !strings.HasPrefix(e.ExternalKey, priceTestGoal+forkCostKeySep+e.Role+forkCostKeySep) {
			t.Fatalf("entry %+v: want source %q, a model and key {goal}:{role}:{model}", e, forkCostSource)
		}
		roles[e.Role] = e.Model
		sum += e.CostUSD
	}
	if _, ok := roles["judge"]; !ok || len(roles) != 2 {
		t.Fatalf("roles %v: want the judge and the builder's role", roles)
	}
	if want := usd["previous"] + usd[priceTestJudge]; math.Abs(sum-want) > 1e-4 {
		t.Fatalf("entries sum %v, sessions cost %v", sum, want)
	}
	f.down = true
	r.endSessions(run)
	var n int
	if err := s.db.QueryRow(`SELECT count(*) FROM events WHERE action=?`, forkPriceWriteFailed).Scan(&n); err != nil || n != 1 {
		t.Fatalf("failure events %d (%v): want 1", n, err)
	}
}
