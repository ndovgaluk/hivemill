package hm

import (
	"fmt"
	"strings"
	"testing"
)

const (
	forkHMSHA     = "zzmergesha"
	forkHMReadErr = "HTTP 502"
	forkHMAhead   = "ahead"
	forkHMDiverge = "diverged"
	forkHMMerged  = "MERGED"
)

// forkHMRig is mergedPRFixture's run with its PR merged by hand: gh pr view names merge commit forkHMSHA, and GitHub's
// compare of the base and it says compare ("" = the read fails).
func forkHMRig(t *testing.T, compare string) (*Runner, *SQLite, *Run) {
	t.Helper()
	r, s, run := forkHMRigNoFeed(t, compare)
	tallyExec(t, s, `CREATE TABLE owner_alert_feed (id INTEGER PRIMARY KEY AUTOINCREMENT, org TEXT NOT NULL, kind TEXT NOT NULL, ref TEXT NOT NULL, since TEXT NOT NULL, link TEXT NOT NULL, first_seen TEXT NOT NULL, closed TEXT, sent TEXT);
CREATE UNIQUE INDEX warning_open ON owner_alert_feed(kind,ref) WHERE closed IS NULL`) // the Python schema of testRunner has none
	return r, s, run
}

// forkHMRigNoFeed is the rig without the owner alert feed table: an alert cannot be written.
func forkHMRigNoFeed(t *testing.T, compare string) (*Runner, *SQLite, *Run) {
	t.Helper()
	r, s, run, _ := mergedPRFixture(t, forkHMMerged)
	gh := r.Tools.GH
	r.Tools.GH = func(dir string, args ...string) (int, string, string) {
		switch {
		case len(args) > 1 && args[0] == "pr" && args[1] == "view":
			return 0, fmt.Sprintf(`{"number":1,"state":%q,"headRefOid":%q,"mergedAt":"2026-12-09T10:00:00Z","url":%q,"mergeCommit":{"oid":%q}}`,
				forkHMMerged, strings.Repeat("a", 40), mergedPRURL, forkHMSHA), ""
		case len(args) > 1 && args[0] == "api" && strings.Contains(args[1], "/compare/"):
			if compare == "" {
				return 1, "", forkHMReadErr
			}
			return 0, compare + "\n", ""
		}
		return gh(dir, args...)
	}
	return r, s, run
}

// forkHMMarks is the fork.hand_merge events and the open hand-merge alerts.
func forkHMMarks(t *testing.T, r *Runner, s *SQLite) ([]Event, int) {
	t.Helper()
	var n int
	if err := s.db.QueryRow(`SELECT count(*) FROM owner_alert_feed WHERE kind=? AND closed IS NULL`, forkHandMergeAlert).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return eventsOf(t, r, forkHandMergeEvent), n
}

func forkHMDone(t *testing.T, s *SQLite) {
	t.Helper()
	if got, _ := s.Run("T-0001"); got.State != Merged {
		t.Fatalf("task not done: %s", got.State)
	}
}

// Each hand-merge path through finish leaves one mark.
func TestForkHandMergePaths(t *testing.T) {
	paths := map[string]func(*testing.T, *Runner, *Run){
		"mergedNoRound (run.go)": func(_ *testing.T, r *Runner, run *Run) { r.resume(run, "fix this") },
		"Gate (gate.go)": func(t *testing.T, r *Runner, _ *Run) {
			if err := r.GateHook(strings.NewReader(`{"session_id":"s-1"}`), &strings.Builder{}); err != nil {
				t.Fatal(err)
			}
		},
		"reconcile (resilience.go)": func(_ *testing.T, r *Runner, run *Run) { r.reconcile(run, nil, false) },
		"checkHeld (merge.go)": func(_ *testing.T, r *Runner, run *Run) {
			run.State = Held
			r.checkHeld(run)
		},
		"Merge done, no car (merge.go)": func(_ *testing.T, r *Runner, run *Run) {
			run.State = Merging
			r.Merge(run)
		},
	}
	for name, path := range paths {
		t.Run(name, func(t *testing.T) {
			r, s, run := forkHMRig(t, forkCompareBehind)
			path(t, r, run)
			forkHMDone(t, s)
			ev, alerts := forkHMMarks(t, r, s)
			if len(ev) != 1 || ev[0].Data[forkHMKeyVerified] != true || ev[0].Data[forkHMKeySHA] != forkHMSHA || alerts != 0 {
				t.Fatalf("marks %+v alerts %d", ev, alerts)
			}
		})
	}
}

// A merge the runner made (its own, an owner's `hivemill merge`, a boss merge: all carry run.Car) leaves no mark.
func TestForkHandMergeRunnerMergesUnmarked(t *testing.T) {
	for name, owner := range map[string]string{"runner": "", "owner command": "zz-test merge it", "boss": bossMergePrefix + "zz-test reason"} {
		t.Run(name, func(t *testing.T) {
			r, s, run := forkHMRig(t, forkCompareBehind)
			run.State, run.Car, run.OwnerMerge = Merging, &trainCar{}, owner
			r.mergeNow(run, strings.Repeat("a", 40), false) // the merge call; Merge sets the car before it
			forkHMDone(t, s)
			if ev, _ := forkHMMarks(t, r, s); len(ev) != 0 {
				t.Fatalf("marked: %+v", ev)
			}
		})
	}
}

// The compare decides verified; a failure warns once per task and reason, and the task is done all the same.
func TestForkHandMergeVerify(t *testing.T) {
	for _, c := range []struct {
		compare  string
		verified bool
		why      string
	}{
		{forkCompareIdentical, true, "is on main"},
		{forkCompareBehind, true, "is on main"},
		{forkHMAhead, false, "compare says " + forkHMAhead},     // must reject (warn)
		{forkHMDiverge, false, "compare says " + forkHMDiverge}, // must reject (warn)
		{"", false, forkHMReadErr},                              // GitHub cannot be read
	} {
		r, s, run := forkHMRig(t, c.compare)
		r.resume(run, "fix this")
		forkHMDone(t, s)
		ev, alerts := forkHMMarks(t, r, s)
		want := 0
		if !c.verified {
			want = 1
		}
		if len(ev) != 1 || ev[0].Data[forkHMKeyVerified] != c.verified || !strings.Contains(fmt.Sprint(ev[0].Data[forkHMKeyWhy]), c.why) || alerts != want {
			t.Errorf("compare %q: marks %+v alerts %d", c.compare, ev, alerts)
		}
		if !c.verified { // a second pass over the same task raises no second alert
			got, _ := s.Run("T-0001")
			pr, err := PRView(r.Tools, mergedPRURL)
			if err != nil {
				t.Fatal(err)
			}
			r.forkNoteMerge(got, pr, false)
			if n := len(eventsOf(t, r, forkOwnerAlertEvent)); n != 1 {
				t.Errorf("compare %q: owner alerts after a second pass %d", c.compare, n)
			}
		}
	}
}

// An alert that cannot be written changes nothing of the merge: the task is done, finish prints nothing of it, and the
// event records the error.
func TestForkHandMergeAlertWriteFails(t *testing.T) {
	r, s, run := forkHMRigNoFeed(t, forkHMAhead)
	var out strings.Builder
	r.Out = &out
	r.resume(run, "fix this")
	forkHMDone(t, s)
	ev := eventsOf(t, r, forkHandMergeEvent)
	if len(ev) != 1 || ev[0].Data[forkHMKeyAlertErr] == nil || strings.Contains(out.String(), forkHandMergeAlert) {
		t.Fatalf("marks %+v out %q", ev, out.String())
	}
}
