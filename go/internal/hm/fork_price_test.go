package hm

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Upstream's tests run with upstream's judge budget and retry headroom; the tests below set what they need.
func init() {
	for k, v := range ForkUpstreamDefaults {
		Defaults[k] = v
	}
}

const (
	priceTestKey   = "DEV-20"
	priceTestTask  = "T-0001"
	priceTestGoal  = "G-001"
	priceTestJudge = "judge-1"
)

func priceSet(t *testing.T, s *SQLite, key string, v int) {
	t.Helper()
	if err := s.SetCfg(key, strconv.Itoa(v)); err != nil {
		t.Fatal(err)
	}
}

func priceLink(t *testing.T, s *SQLite, goal, task, kind, size string) {
	t.Helper()
	if err := s.ForkTsrLinkEstimated(priceTestKey, goal, task, kind, &TsrEstimate{Size: size, Complexity: 2}); err != nil {
		t.Fatal(err)
	}
}

func TestForkPriceEachSizeHasItsSetting(t *testing.T) {
	for i, size := range TsrSizes {
		r, s := testRunner(t, "")
		priceSet(t, s, ForkPriceKeys[size], 7+i)
		priceLink(t, s, "", priceTestTask, TsrKindChild, size)
		if usd, unit, ok := r.ForkPriceLimit(priceTestTask); !ok || usd != float64(7+i) || unit != ForkPriceUnitTask {
			t.Errorf("%s: %v %q %v, want %d task", size, usd, unit, ok, 7+i)
		}
	}
}

// A setting change reaches the next attempt, not the running one.
func TestForkPriceRunningRunKeepsItsPrice(t *testing.T) {
	r, s := testRunner(t, "")
	run := &Run{Task: priceTestTask, Goal: priceTestGoal, State: Working, Dispatched: time.Now().Format(time.RFC3339)}
	putRuns(t, s, run)
	priceLink(t, s, "", priceTestTask, TsrKindChild, TsrSizeS)
	if usd, _, _ := r.ForkPriceLimit(priceTestTask); usd != 50 {
		t.Fatalf("first read %v", usd)
	}
	priceSet(t, s, ForkPriceSKey, 60)
	if usd, _, _ := r.ForkPriceLimit(priceTestTask); usd != 50 {
		t.Fatalf("the running run's price changed to %v", usd)
	}
	run.Dispatched = time.Now().Add(time.Minute).Format(time.RFC3339)
	putRuns(t, s, run)
	if usd, _, _ := r.ForkPriceLimit(priceTestTask); usd != 60 {
		t.Fatalf("the next attempt: %v, want 60", usd)
	}
}

// A story counts every session of its goal, judges included; a task counts as upstream does.
func TestForkPriceStorySumsTheGoal(t *testing.T) {
	r, s, _ := spentBeforeRetry(t)
	one := SessionCosts(r.Env.UserHome, []string{"previous"})["previous"]
	other, err := s.AddTask(priceTestGoal, "zz-test second", "spec", "1. x - cmd:true => 0", "todo", "[]", 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AddSession(Session{SID: priceTestJudge, Task: other, Role: "judge", Agent: "j", Started: time.Now().Format(time.RFC3339)}); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(r.Env.UserHome, ".claude", "projects", "fixture")
	b, err := os.ReadFile(filepath.Join(dir, "previous.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, priceTestJudge+".jsonl"), []byte(strings.ReplaceAll(string(b), `"r1"`, `"r2"`)), 0o600); err != nil {
		t.Fatal(err)
	}
	upstream := r.taskSpendOf(priceTestTask)
	if upstream.Coding != one {
		t.Fatalf("no link: coding %v, want upstream's %v", upstream.Coding, one)
	}
	priceLink(t, s, "", priceTestTask, TsrKindChild, TsrSizeS)
	if sp := r.taskSpendOf(priceTestTask); sp != upstream {
		t.Fatalf("task unit: %+v, want upstream's %+v", sp, upstream)
	}
	priceLink(t, s, priceTestGoal, "", TsrKindStory, TsrSizeS)
	if sp := r.taskSpendOf(priceTestTask); sp.Coding != 2*one {
		t.Fatalf("story unit: coding %v, want both sessions %v", sp.Coding, 2*one)
	}
}

func priceAsks(t *testing.T, s *SQLite) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow(`SELECT count(*) FROM hm_asks WHERE task=? AND asked_by='runner'`, priceTestTask).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// At the price the run is held with one question, not failed; below it nothing happens; the owner's raise continues it.
func TestForkPriceReachedHoldsAndTheRaiseContinues(t *testing.T) {
	r, s, run := spentBeforeRetry(t)
	spent := SessionCosts(r.Env.UserHome, []string{"previous"})["previous"]
	priceLink(t, s, "", priceTestTask, TsrKindChild, TsrSizeXS)
	priceSet(t, s, ForkPriceXSKey, int(spent)+1)
	if r.overBudget(run) || run.State != Working || priceAsks(t, s) != 0 {
		t.Fatalf("below the price: stopped %s, %d asks", run.State, priceAsks(t, s))
	}
	priceSet(t, s, ForkPriceXSKey, 1)
	run.Dispatched = time.Now().Add(time.Minute).Format(time.RFC3339) // the next attempt reads the new price
	putRuns(t, s, run)
	if !r.overBudget(run) || run.State != Held || !strings.HasPrefix(run.MergeHold, forkPriceHoldPrefix+TsrSizeXS+" reached: ") {
		t.Fatalf("at the price: %s %q, want held", run.State, run.MergeHold)
	}
	if saved, _ := s.Run(priceTestTask); saved.State != Held || saved.FailReason != "" {
		t.Fatalf("saved %s %q", saved.State, saved.FailReason)
	}
	if n := priceAsks(t, s); n != 1 {
		t.Fatalf("%d questions, want 1", n)
	}
	r.OwnerWords = "raise it"
	if err := r.SetTaskBudget(priceTestTask, spent*3); err != nil {
		t.Fatal(err)
	}
	if task, _ := s.Task(priceTestTask); task.Status != "todo" || r.retryMark(priceTestTask).N != 1 {
		t.Fatalf("not continued after the raise: %s %+v", task.Status, r.retryMark(priceTestTask))
	}
}
