package hm

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Boss alerts (docs/fork-boss-alerts.md, HM-132): the owner is told when upstream's boss wake cannot deliver for too
// long (at once when the boss terminal is gone) and when boss work stays unanswered: delivered bossWakeMaxAttempts
// times without an ack, or open and unacked longer than a limit. One alert per episode; the row closes when the cause
// is gone. Open owner asks are upstream's (ask_alert_h).

const (
	ForkBossAlertsKey   = "fork_boss_alerts"
	ForkWakeAlertKey    = "fork_wake_alert_s"
	ForkStaleWorkKey    = "fork_stale_work_alert_s"
	ForkBossAlertsOn    = "on"
	ForkBossAlertsOff   = "off"
	forkGroupBoss       = "Boss"
	AlertBossWake       = "boss-wake-undeliverable"
	AlertBossStale      = "boss-work-stale"
	forkMetaWakeSince   = "fork_boss_wake_since"
	forkMetaWakePending = "boss_wake_pending" // upstream's BossWake writes it
	forkStaleMaxRefs    = 20                  // refs named in one stale alert, as on main
	forkAlertRefNoTerm  = "no-terminal"
	forkAlertRefWake    = "undeliverable"
	forkAlertRefStale   = "boss"
	forkBossLink        = "hivemill boss status"
	forkWakeNoTermText  = "the boss terminal is gone; the wake cannot be delivered (%s)"
	forkWakeLateText    = "the boss wake has not been delivered for %s: %s"
	forkStaleText       = "%d boss items left unanswered: %s"
	forkStaleMore       = "and %d more"
)

func init() {
	Defaults[ForkBossAlertsKey], Defaults[ForkWakeAlertKey], Defaults[ForkStaleWorkKey] = ForkBossAlertsOn, "900", "3600"
	ForkRegisterSetting(ForkSetting{Key: ForkBossAlertsKey, Group: forkGroupBoss, Label: "Boss alerts",
		Help: "on (the default): you get an alert when the boss cannot be woken, and when boss work stays unanswered.",
		Kind: ForkChoice, Options: []ForkOption{{ForkBossAlertsOn, "On"}, {ForkBossAlertsOff, "Off"}}})
	ForkRegisterSetting(ForkSetting{Key: ForkWakeAlertKey, Group: forkGroupBoss, Label: "Undeliverable wake alert after (seconds)",
		Help: "How long the boss wake may stay undeliverable (busy, a dialog, a half-typed line) before an alert. A missing boss terminal alerts at once.",
		Kind: ForkInt, Min: 60, Max: 86400})
	ForkRegisterSetting(ForkSetting{Key: ForkStaleWorkKey, Group: forkGroupBoss, Label: "Unanswered boss work alert after (seconds)",
		Help: "How long a boss item may stay open without the boss seeing it before an alert; three deliveries without an answer alert at once.",
		Kind: ForkInt, Min: 300, Max: 604800})
}

// forkBossAlerts is the daemon step after BossWake (seam S82). Errors are printed; it never stops the loop.
func (r *Runner) forkBossAlerts(now time.Time) {
	s, ok := r.Store.(*SQLite)
	if !ok || !r.bossOn() || s.Cfg(ForkBossAlertsKey) == ForkBossAlertsOff || r.ForkHalted() != nil {
		return
	}
	if err := r.forkWakeAlert(s, now); err != nil {
		r.printf("boss alerts: %v\n", err)
	}
	if err := r.forkStaleAlert(s, now); err != nil {
		r.printf("boss alerts: %v\n", err)
	}
}

func (r *Runner) forkAlertSecs(s *SQLite, key string) time.Duration {
	n, err := strconv.Atoi(strings.TrimSpace(s.Cfg(key)))
	if err != nil || n <= 0 {
		n, _ = strconv.Atoi(Defaults[key])
	}
	return time.Duration(n) * time.Second
}

func (r *Runner) forkRaise(s *SQLite, kind, ref, text string) error {
	opened, err := s.ReplaceAlert(kind, ref, forkBossLink)
	if err != nil || !opened {
		return err
	}
	_ = r.Log.Emit("owner.alert", nil, Event{Role: BossName, Data: map[string]any{"kind": kind, "text": truncate(text, 500)}})
	r.ownerAlert(kind, text)
	return nil
}

func (r *Runner) forkWakeAlert(s *SQLite, now time.Time) error {
	pending := s.Meta(forkMetaWakePending)
	if pending == "" {
		if err := s.SetMeta(forkMetaWakeSince, ""); err != nil {
			return err
		}
		return s.CloseAlertKind(AlertBossWake)
	}
	since, err := time.Parse(time.RFC3339, s.Meta(forkMetaWakeSince))
	if err != nil {
		since = now
		if err := s.SetMeta(forkMetaWakeSince, now.UTC().Format(time.RFC3339)); err != nil {
			return err
		}
	}
	if list, ok := Terminals(r.Tools); ok && !slices.ContainsFunc(list, func(t Terminal) bool { return t.Name == BossName && t.State == "live" }) {
		return r.forkRaise(s, AlertBossWake, forkAlertRefNoTerm, fmt.Sprintf(forkWakeNoTermText, pending))
	}
	if late := now.Sub(since); late >= r.forkAlertSecs(s, ForkWakeAlertKey) {
		return r.forkRaise(s, AlertBossWake, forkAlertRefWake, fmt.Sprintf(forkWakeLateText, late.Round(time.Minute), pending))
	}
	return nil
}

func (r *Runner) forkStaleAlert(s *SQLite, now time.Time) error {
	cut := now.Add(-r.forkAlertSecs(s, ForkStaleWorkKey)).UTC().Format(time.RFC3339)
	rows, err := s.db.Query(`SELECT ref, opened FROM hm_boss_work WHERE closed IS NULL AND acked IS NULL AND (attempts>=? OR opened<=?) ORDER BY id`,
		r.biBossWakeAttempts(), cut)
	if err != nil {
		return err
	}
	var items []string
	for rows.Next() {
		var ref, opened string
		if err := rows.Scan(&ref, &opened); err != nil {
			rows.Close()
			return err
		}
		age := "?"
		if t, err := time.Parse(time.RFC3339, opened); err == nil {
			age = now.Sub(t).Round(time.Minute).String()
		}
		items = append(items, fmt.Sprintf("%s (%s)", ref, age))
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if len(items) == 0 {
		return s.CloseAlertKind(AlertBossStale)
	}
	named := items
	if len(named) > forkStaleMaxRefs {
		named = append(named[:forkStaleMaxRefs:forkStaleMaxRefs], fmt.Sprintf(forkStaleMore, len(items)-forkStaleMaxRefs))
	}
	return r.forkRaise(s, AlertBossStale, forkAlertRefStale, fmt.Sprintf(forkStaleText, len(items), strings.Join(named, ", ")))
}
