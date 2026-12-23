package hm

import (
	"net/http"
	"testing"
)

// TestForkAlertsView: open rows are listed on Home and counted in nav.alerts on every page, closed ones are not;
// Home carries the boss wake state; a store read error leaves the page working with the fields empty.
func TestForkAlertsView(t *testing.T) {
	h, r := obsFixture(t)
	s := r.Store.(*SQLite)
	// the fixture DB has the Python schema; upstream's hm schema adds this table (store.go)
	if _, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS owner_alert_feed (id INTEGER PRIMARY KEY AUTOINCREMENT, org TEXT NOT NULL,
		kind TEXT NOT NULL, ref TEXT NOT NULL, since TEXT NOT NULL, link TEXT NOT NULL, first_seen TEXT NOT NULL, closed TEXT, sent TEXT)`); err != nil {
		t.Fatal(err)
	}
	for _, a := range [][2]string{{"hivemill-asks", "asks"}, {AlertBossWake, forkAlertRefNoTerm}, {"hivemill-ci", "main"}} {
		if err := s.AlertFeed(a[0], a[1], forkBossLink); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.CloseAlert("hivemill-ci", "main"); err != nil {
		t.Fatal(err)
	}
	_ = s.SetMeta(forkMetaWakePending, "1 items: boss not idle")
	_ = s.SetMeta(forkMetaWakeLast, "1800000000")

	home := forkEnvelope(t, forkDo(t, h, http.MethodGet, forkTwin(forkPathRoot)))
	if forkDig(home, "nav", "alerts", "open") != float64(2) || forkDig(home, "nav", "alerts", "worst") != AlertBossWake {
		t.Fatalf("nav.alerts %v", forkDig(home, "nav", "alerts"))
	}
	list, _ := forkDig(home, "derived", forkDerivedAlerts).([]any)
	if len(list) != 2 || forkDig(list, 0, "kind") != "hivemill-asks" || forkDig(list, 1, "ref") != forkAlertRefNoTerm || forkDig(list, 0, "age") == "" {
		t.Fatalf("derived.alerts %v", list)
	}
	if forkDig(home, "derived", forkDerivedBoss, "pending") != "1 items: boss not idle" ||
		forkDig(home, "derived", forkDerivedBoss, "last_wake") != "2027-01-15T08:00:00Z" {
		t.Fatalf("derived.boss %v", forkDig(home, "derived", forkDerivedBoss))
	}
	tasks := forkEnvelope(t, forkDo(t, h, http.MethodGet, forkTwin(obsPathTasks)))
	if forkDig(tasks, "nav", "alerts", "open") != float64(2) || forkDig(tasks, "derived", forkDerivedAlerts) != nil {
		t.Fatalf("tasks page: nav.alerts %v, derived.alerts %v", forkDig(tasks, "nav", "alerts"), forkDig(tasks, "derived", forkDerivedAlerts))
	}

	if _, err := s.db.Exec(`DROP TABLE owner_alert_feed`); err != nil {
		t.Fatal(err)
	}
	w := forkDo(t, h, http.MethodGet, forkTwin(forkPathRoot))
	home = forkEnvelope(t, w)
	if list, _ := forkDig(home, "derived", forkDerivedAlerts).([]any); w.Code != http.StatusOK || len(list) != 0 || forkDig(home, "nav", "alerts", "open") != float64(0) {
		t.Fatalf("after a read error: %d, alerts %v, nav %v", w.Code, forkDig(home, "derived", forkDerivedAlerts), forkDig(home, "nav", "alerts"))
	}
}

func TestForkWorstAlert(t *testing.T) {
	if got := forkWorstAlert([]string{"hivemill-digest", "zz-unknown", AlertBossStale}); got != AlertBossStale {
		t.Fatalf("worst %q", got)
	}
	if got := forkWorstAlert([]string{"zz-unknown"}); got != "zz-unknown" {
		t.Fatalf("an unknown kind alone: %q", got)
	}
}
