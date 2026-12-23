package hm

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// bossAlertRunner is upstream's wakeRunner with one open ask (so BossWake has an item) and alert_cmd a no-op.
func bossAlertRunner(t *testing.T) (*Runner, *SQLite, *fakeHC) {
	t.Helper()
	r, s, f := wakeRunner(t)
	if err := s.SetCfg("alert_cmd", "true"); err != nil {
		t.Fatal(err)
	}
	addAsk(t, r, "which colour?")
	return r, s, f
}

// forkAlerts are the owner.alert events of kind.
func forkAlerts(t *testing.T, r *Runner, kind string) []Event {
	t.Helper()
	var out []Event
	for _, e := range eventsOf(t, r, "owner.alert") {
		if e.Data["kind"] == kind {
			out = append(out, e)
		}
	}
	return out
}

func forkOpenAlerts(t *testing.T, s *SQLite, kind string) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow(`SELECT count(*) FROM owner_alert_feed WHERE kind=? AND closed IS NULL`, kind).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// pass is one daemon step as Daemon runs it: upstream's wake, then the fork's alerts.
func forkWakePass(r *Runner, now time.Time) {
	r.BossWake(now)
	r.forkBossAlerts(now)
}

const forkLimit = 900 * time.Second

// TestForkBossWakeAlert: test_boss_wake.py UndeliverableTests and UnknownStatusTests.
func TestForkBossWakeAlert(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	t.Run("no terminal alerts at once, once", func(t *testing.T) {
		r, s, f := bossAlertRunner(t)
		f.terms = nil
		forkWakePass(r, now)
		forkWakePass(r, now.Add(time.Minute))
		if got := forkAlerts(t, r, AlertBossWake); len(got) != 1 || !strings.Contains(got[0].Data["text"].(string), "terminal is gone") {
			t.Fatalf("alerts %+v", got)
		}
		if forkOpenAlerts(t, s, AlertBossWake) != 1 {
			t.Fatal("no open alert row")
		}
	})
	for _, c := range []struct{ name, status, screen string }{
		{"busy boss", "working", bossScreenEmpty},
		{"draft on the input line", "idle", bossScreenDraft},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, s, f := bossAlertRunner(t)
			f.terms = []Terminal{{Name: BossName, State: "live", Agent: "claude-code", Status: c.status}}
			f.screens[BossName] = c.screen
			forkWakePass(r, now)
			forkWakePass(r, now.Add(forkLimit-time.Second))
			if n := len(forkAlerts(t, r, AlertBossWake)); n != 0 {
				t.Fatalf("%d alerts under the limit", n)
			}
			forkWakePass(r, now.Add(forkLimit))
			forkWakePass(r, now.Add(forkLimit+time.Minute))
			if n := len(forkAlerts(t, r, AlertBossWake)); n != 1 {
				t.Fatalf("%d alerts over the limit, want 1", n)
			}
			// the wake gets through: the row closes; a later episode alerts again
			f.terms = []Terminal{{Name: BossName, State: "live", Agent: "claude-code", Status: "idle"}}
			f.screens[BossName] = bossScreenEmpty
			later := now.Add(2 * forkLimit)
			forkWakePass(r, later)
			if s.Meta(forkMetaWakePending) != "" || forkOpenAlerts(t, s, AlertBossWake) != 0 {
				t.Fatalf("pending %q, open rows %d", s.Meta(forkMetaWakePending), forkOpenAlerts(t, s, AlertBossWake))
			}
			addAsk(t, r, "and the font?")
			f.terms = nil
			forkWakePass(r, later.Add(bossWakeGap))
			if n := len(forkAlerts(t, r, AlertBossWake)); n != 2 {
				t.Fatalf("a new episode: %d alerts, want 2", n)
			}
		})
	}
}

// TestForkBossStaleAlert: test_boss_mail.py StaleUnreadTests, on hm_boss_work rows.
func TestForkBossStaleAlert(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	at := now.UTC().Format(time.RFC3339)
	t.Run("three deliveries without an ack", func(t *testing.T) {
		r, s, _ := bossAlertRunner(t)
		if _, err := s.db.Exec(`INSERT INTO hm_boss_work(ref,opened,attempts,wake,delivered) VALUES('ask:7',?,?,'w1',?)`, at, bossWakeMaxAttempts, at); err != nil {
			t.Fatal(err)
		}
		r.forkBossAlerts(now)
		r.forkBossAlerts(now.Add(time.Minute))
		got := forkAlerts(t, r, AlertBossStale)
		if len(got) != 1 || !strings.Contains(got[0].Data["text"].(string), "ask:7") {
			t.Fatalf("alerts %+v", got)
		}
		if _, err := s.db.Exec(`UPDATE hm_boss_work SET closed=?`, at); err != nil {
			t.Fatal(err)
		}
		r.forkBossAlerts(now.Add(2 * time.Minute))
		if forkOpenAlerts(t, s, AlertBossStale) != 0 {
			t.Fatal("the stale alert stays open with nothing stale")
		}
	})
	t.Run("59 minutes: none; exactly 60: one", func(t *testing.T) {
		r, s, _ := bossAlertRunner(t)
		opened := now.Add(-time.Hour).UTC().Format(time.RFC3339)
		if _, err := s.db.Exec(`INSERT INTO hm_boss_work(ref,opened) VALUES('ask:8',?)`, opened); err != nil {
			t.Fatal(err)
		}
		r.forkBossAlerts(now.Add(-time.Minute))
		if n := len(forkAlerts(t, r, AlertBossStale)); n != 0 {
			t.Fatalf("%d alerts at 59 minutes", n)
		}
		r.forkBossAlerts(now)
		if n := len(forkAlerts(t, r, AlertBossStale)); n != 1 {
			t.Fatalf("%d alerts at 60 minutes", n)
		}
	})
	t.Run("21 old refs: 20 named and 1 more", func(t *testing.T) {
		r, s, _ := bossAlertRunner(t)
		old := now.Add(-2 * time.Hour).UTC().Format(time.RFC3339)
		for i := range 21 {
			if _, err := s.db.Exec(`INSERT INTO hm_boss_work(ref,opened) VALUES(?,?)`, fmt.Sprintf("held:T-%04d@abc", i), old); err != nil {
				t.Fatal(err)
			}
		}
		r.forkBossAlerts(now)
		got := forkAlerts(t, r, AlertBossStale)
		if len(got) != 1 {
			t.Fatalf("alerts %+v", got)
		}
		b, err := os.ReadFile(r.Env.AlertLog()) // the event's text is cut at 500 bytes; the log has it whole
		if err != nil {
			t.Fatal(err)
		}
		text := string(b)
		if strings.Count(text, "held:T-") != forkStaleMaxRefs || !strings.Contains(text, fmt.Sprintf(forkStaleMore, 1)) || !strings.Contains(text, "2h0m0s") {
			t.Fatalf("text %q", text)
		}
	})
}

// TestForkBossAlertsOff: the switch off, the boss off or the factory halted: nothing; a store error does not panic.
func TestForkBossAlertsOff(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	for _, c := range []struct {
		name string
		set  func(*testing.T, *SQLite)
	}{
		{"switch off", func(t *testing.T, s *SQLite) { _ = s.SetCfg(ForkBossAlertsKey, ForkBossAlertsOff) }},
		{"boss off", func(t *testing.T, s *SQLite) { _ = s.SetMeta("boss", "off") }},
		{"halted", func(t *testing.T, s *SQLite) {
			if err := s.ForkSetHold(ForkHoldRow{Scope: HoldScopeFactory, ID: HoldScopeFactory, Hold: HoldHalted, Since: s.now(), By: forkOwner}); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r, s, f := bossAlertRunner(t)
			f.terms = nil
			r.BossWake(now)
			c.set(t, s)
			r.forkBossAlerts(now)
			if n := len(eventsOf(t, r, "owner.alert")); n != 0 {
				t.Fatalf("%d alerts", n)
			}
		})
	}
	t.Run("store error", func(t *testing.T) {
		r, s, _ := bossAlertRunner(t)
		_ = s.SetMeta(forkMetaWakePending, "1 items: boss not idle")
		_ = s.db.Close()
		r.forkBossAlerts(now) // must return without a panic
	})
	for key, bad := range map[string][]string{ForkBossAlertsKey: {"yes"}, ForkWakeAlertKey: {"0", "59", "86401"}, ForkStaleWorkKey: {"0", "299"}} {
		for _, v := range bad {
			if _, err := ForkCheckSetting(key, v); err == nil {
				t.Errorf("%s %q accepted", key, v)
			}
		}
	}
}

// TestForkBossAlertsDaemon: one turn of the real daemon loop raises the stale alert (seam S82).
func TestForkBossAlertsDaemon(t *testing.T) {
	r, s, _ := bossAlertRunner(t)
	_ = s.SetCfg("boss_wake", "off") // upstream's wake leaves the row alone
	at := time.Now().UTC().Format(time.RFC3339)
	if _, err := s.db.Exec(`INSERT INTO hm_boss_work(ref,opened,attempts) VALUES('ask:9',?,?)`, at, bossWakeMaxAttempts); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // one turn of the loop
	if err := r.Daemon(ctx); err != nil {
		t.Fatal(err)
	}
	if n := len(forkAlerts(t, r, AlertBossStale)); n != 1 {
		t.Fatalf("%d stale alerts after a daemon turn", n)
	}
}
