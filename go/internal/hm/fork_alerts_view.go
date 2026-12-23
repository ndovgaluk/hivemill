package hm

import (
	"slices"
	"strconv"
	"time"
)

// Open owner alerts in the console (docs/fork-boss-alerts.md "In the console", HM-133): nav.alerts on every page (the
// count and the most important kind), derived.alerts and derived.boss on Home. Read only: an alert closes when its
// cause is gone. A read error leaves the fields empty.

const (
	forkDerivedAlerts = "alerts"
	forkDerivedBoss   = "boss"
	forkMetaWakeLast  = "boss_wake_last" // upstream's BossWake writes it (unix seconds)
)

// forkAlertRank orders the kinds for the banner, most important first; a kind not listed ranks after them.
var forkAlertRank = []string{AlertBossWake, "hivemill-planner", "hivemill-blocked", "hivemill-held", "hivemill-ci", AlertBossStale, "hivemill-asks", "hivemill-idle", "hivemill-digest"}

// ForkAlert is one open owner_alert_feed row.
type ForkAlert struct {
	Kind  string `json:"kind"`
	Ref   string `json:"ref"`
	Since string `json:"since"`
	Link  string `json:"link"`
	Age   string `json:"age"`
}

// ForkOpenAlerts are the open owner alert rows, oldest first.
func (s *SQLite) ForkOpenAlerts() ([]ForkAlert, error) {
	rows, err := s.db.Query(`SELECT kind, ref, since, link FROM owner_alert_feed WHERE closed IS NULL ORDER BY first_seen, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ForkAlert{}
	for rows.Next() {
		var a ForkAlert
		if err := rows.Scan(&a.Kind, &a.Ref, &a.Since, &a.Link); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

type forkNavAlerts struct {
	Open  int    `json:"open"`
	Worst string `json:"worst"`
}

func forkWorstAlert(kinds []string) string {
	best, at := "", len(forkAlertRank)+1
	for _, k := range kinds {
		i := slices.Index(forkAlertRank, k)
		if i < 0 {
			i = len(forkAlertRank)
		}
		if i < at {
			best, at = k, i
		}
	}
	return best
}

// forkNavAlertsOf is nav.alerts: one small query of the open kinds.
func forkNavAlertsOf(st Store) *forkNavAlerts {
	s, ok := st.(*SQLite)
	v := &forkNavAlerts{}
	if !ok {
		return v
	}
	rows, err := s.db.Query(`SELECT kind FROM owner_alert_feed WHERE closed IS NULL`)
	if err != nil {
		return v
	}
	defer rows.Close()
	var kinds []string
	for rows.Next() {
		var k string
		if rows.Scan(&k) == nil {
			kinds = append(kinds, k)
		}
	}
	if rows.Err() != nil {
		return &forkNavAlerts{}
	}
	v.Open, v.Worst = len(kinds), forkWorstAlert(kinds)
	return v
}

type forkBossView struct {
	On           bool   `json:"on"`
	LastWake     string `json:"last_wake"`
	Pending      string `json:"pending"`
	PendingSince string `json:"pending_since"`
}

type forkHomeAlerts struct {
	Alerts []ForkAlert
	Boss   *forkBossView
}

// forkHomeAlertsOf is derived.alerts and derived.boss on Home; nil on other pages.
func (r *Runner) forkHomeAlertsOf(p *obsPage, now time.Time) *forkHomeAlerts {
	if p.Kind != obsKindNow {
		return nil
	}
	v := &forkHomeAlerts{Alerts: []ForkAlert{}, Boss: &forkBossView{On: r.bossOn()}}
	if ts, err := strconv.ParseInt(r.Store.Meta(forkMetaWakeLast), 10, 64); err == nil {
		v.Boss.LastWake = time.Unix(ts, 0).UTC().Format(time.RFC3339)
	}
	v.Boss.Pending, v.Boss.PendingSince = r.Store.Meta(forkMetaWakePending), r.Store.Meta(forkMetaWakeSince)
	s, ok := r.Store.(*SQLite)
	if !ok {
		return v
	}
	list, err := s.ForkOpenAlerts()
	if err != nil {
		return v
	}
	for i := range list {
		if t, err := time.Parse(time.RFC3339, list[i].Since); err == nil {
			list[i].Age = now.Sub(t).Round(time.Minute).String()
		}
	}
	v.Alerts = list
	return v
}
