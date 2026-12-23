package hm

import (
	"strings"
	"testing"
)

// HM-148: no work without an estimated Taskosaur task. Upstream's tests run with the rule off (they file tasks with no
// Taskosaur behind them); the tests below switch it on.
func init() {
	Defaults[ForkRequireEstimateKey] = forkSwitchOff
}

const (
	estTestKey  = "DEV-7"
	estTestTask = "T-0001" // startable in queueFixture
	estTestGoal = "G-001"
)

// estQueue is queueFixture with the rule on; ready says whether T-0001 would start, why is its skip reason.
func estQueue(t *testing.T) (*Runner, *SQLite, func() (bool, string)) {
	t.Helper()
	r, s, _ := queueFixture(t)
	if err := s.SetCfg(ForkRequireEstimateKey, forkSwitchOn); err != nil {
		t.Fatal(err)
	}
	return r, s, func() (bool, string) {
		ready, blocked, err := r.Queue([]string{"www"})
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range ready {
			if x.ID == estTestTask {
				return true, ""
			}
		}
		for _, b := range blocked {
			if b.Task.ID == estTestTask {
				return false, b.Reason
			}
		}
		t.Fatalf("%s is neither ready nor blocked", estTestTask)
		return false, ""
	}
}

func TestForkEstimateRefusesWorkWithoutAnEstimatedLink(t *testing.T) {
	for _, c := range []struct {
		name string
		link func(*SQLite) error
		want string
	}{
		{"no link", func(*SQLite) error { return nil }, ForkEstimateNoLink},
		{"no size", func(s *SQLite) error {
			return s.ForkTsrLinkEstimated(estTestKey, "", estTestTask, TsrKindChild, &TsrEstimate{Complexity: 2})
		}, ForkEstimateNoSize},
		{"no complexity", func(s *SQLite) error {
			return s.ForkTsrLinkEstimated(estTestKey, estTestGoal, "", TsrKindStory, &TsrEstimate{Size: TsrSizeS})
		}, ForkEstimateNoComplexity},
		{"a size Taskosaur does not have", func(s *SQLite) error {
			return s.ForkTsrLinkEstimated(estTestKey, "", estTestTask, TsrKindChild, &TsrEstimate{Size: "XXL", Complexity: 2})
		}, ForkEstimateNoSize},
		{"linked without reading the estimate", func(s *SQLite) error {
			return s.ForkTsrLink(estTestKey, estTestGoal, "", TsrKindStory)
		}, ForkEstimateNoSize},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, s, ready := estQueue(t)
			if err := c.link(s); err != nil {
				t.Fatal(err)
			}
			if ok, why := ready(); ok || why != "lint: "+c.want {
				t.Fatalf("ready %v, reason %q, want refused with %q", ok, why, c.want)
			}
		})
	}
}

func TestForkEstimateAcceptsAnEstimatedTaskOrGoal(t *testing.T) {
	for _, c := range []struct{ goal, task, kind string }{{"", estTestTask, TsrKindChild}, {estTestGoal, "", TsrKindStory}} {
		_, s, ready := estQueue(t)
		if err := s.ForkTsrLinkEstimated(estTestKey, c.goal, c.task, c.kind, &TsrEstimate{Size: TsrSizeXS, Complexity: 1}); err != nil {
			t.Fatal(err)
		}
		if ok, why := ready(); !ok {
			t.Fatalf("linked to %q%q: refused %q", c.goal, c.task, why)
		}
	}
}

func TestForkEstimateSwitchedOffAcceptsWithNoLink(t *testing.T) {
	_, s, ready := estQueue(t)
	if err := s.SetCfg(ForkRequireEstimateKey, forkSwitchOff); err != nil {
		t.Fatal(err)
	}
	if ok, why := ready(); !ok {
		t.Fatalf("rule off: refused %q", why)
	}
}

// Fail closed: links that cannot be read refuse the start.
func TestForkEstimateStoreErrorRefuses(t *testing.T) {
	_, s, ready := estQueue(t)
	if _, err := s.db.Exec(`DROP TABLE ` + forkTsrTable); err != nil {
		t.Fatal(err)
	}
	if ok, why := ready(); ok || !strings.HasPrefix(why, "lint: "+ForkEstimateUnreadable) {
		t.Fatalf("ready %v, reason %q", ok, why)
	}
}

// Through the dispatcher pass: the refusal is upstream's task.unstartable, once, and the task is not dispatched.
func TestForkEstimateRefusalIsReportedOnceByThePass(t *testing.T) {
	r, _, _ := estQueue(t)
	for range 2 {
		if err := r.Pass(false); err != nil {
			t.Fatal(err)
		}
	}
	all, err := r.Log.Read()
	if err != nil {
		t.Fatal(err)
	}
	var told []string
	for _, e := range all {
		if e.Event == "task.unstartable" && e.TaskID == estTestTask {
			told = append(told, e.Data["reason"].(string))
		}
		if e.Event == "task.dispatched" && e.TaskID == estTestTask {
			t.Fatalf("%s was dispatched", estTestTask)
		}
	}
	if len(told) != 1 || told[0] != "lint: "+ForkEstimateNoLink {
		t.Fatalf("unstartable reports %q, want one with the estimate reason", told)
	}
}

func TestForkTsrEstimateColumnsAreAddedToAnOldTable(t *testing.T) {
	_, s := testRunner(t, "")
	if _, err := s.db.Exec(`DROP TABLE ` + forkTsrTable + `; CREATE TABLE ` + forkTsrTable + ` (key TEXT NOT NULL, goal TEXT NOT NULL DEFAULT '', task TEXT NOT NULL DEFAULT '', kind TEXT NOT NULL, created TEXT NOT NULL, PRIMARY KEY(key, goal, task))`); err != nil {
		t.Fatal(err)
	}
	if err := forkCreateTables(s.db, ""); err != nil {
		t.Fatal(err)
	}
	if err := forkCreateTables(s.db, ""); err != nil { // a second open finds them
		t.Fatal(err)
	}
	if err := s.ForkTsrLinkEstimated(estTestKey, estTestGoal, "", TsrKindStory, &TsrEstimate{TsrSizeM, 3}); err != nil {
		t.Fatal(err)
	}
}
