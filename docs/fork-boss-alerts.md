# Boss alerts on the Go runner (fork)

Upstream's daemon already wakes the boss when it has something to settle: open asks and held runs (`BossWake` in `go/internal/hm/boss_wake.go`). It types one short note only into an idle boss with an empty input line, at most once every 5 minutes. It types each item at most 3 times when the boss does not acknowledge it. Its check of the input line covers the cases the fork's Python line handled: a half-typed line, a dialog, a busy turn. Open owner asks have their own digest alert (`ask_alert_h`). The fork rebuilds none of that.

The fork adds two alerts upstream does not raise:

| Alert kind | When | Closed when |
|---|---|---|
| `boss-wake-undeliverable` | The wake has had items to deliver but could not deliver them for longer than `fork_wake_alert_s` (default 900 s): the boss is busy, a dialog is open, or a line is half typed. When the boss terminal is gone, the alert comes at once. | the wake gets through, or nothing is due |
| `boss-work-stale` | A boss item was delivered 3 times without an acknowledgement, or has stayed open and unacknowledged longer than `fork_stale_work_alert_s` (default 3600 s). The alert names at most 20 items with their age, then "and N more". | no such item is left |

Each alert is sent once per episode (one open row in the owner alert feed), through upstream's `alerts.log` and `alert_cmd`. When it closes, the next episode alerts again.

The step does nothing while the boss is off, while the switch is off, or while the factory is halted.

```
hivemill config fork_boss_alerts off      # on by default
hivemill config fork_wake_alert_s 1800    # 60 to 86400
hivemill config fork_stale_work_alert_s 7200   # 300 to 604800
```

The same settings are on Settings, Fork, group "Boss".

Code: `go/internal/hm/fork_boss_alerts.go`, called after upstream's daemon passes (seam S82 in `docs/fork-seams.md`).

## In the console

Upstream writes alerts only to `alerts.log` and `alert_cmd`. The console shows the open rows of the owner alert feed, read only (an alert closes when its cause is gone; there is no dismiss button):

- **Banner** above every screen while an alert is open: the count, the most important kind, and a link to the list on Home. The banner order: the boss cannot be woken, then planner, blocked tasks, held runs, CI, unanswered boss work, asks, idle, digest; other kinds after them.
- **Open alerts** card on Home: each alert's kind (a readable label; an unknown kind shows as "Alert: {kind}"), its ref, how long it has been open, and its command.
- **Boss** line in that card: off, reachable (with the last wake), or "cannot be woken since …" with upstream's pending reason.

The feed stores no alert text, so the card shows the kind, ref and command; the text is in `alerts.log`. A read error leaves the fields empty and the page working.

Payload: `nav.alerts` on every page (`{open, worst}`), `derived.alerts` and `derived.boss` on Home (`docs/fork-console-api.md`). Code: `go/internal/hm/fork_alerts_view.go`, `web/app/src/components/Alerts.tsx`.

## Old tests and their replacements

| Old Python test (on `main`) | New test | Note |
|---|---|---|
| `test_boss_wake.py` `UndeliverableTests.test_undeliverable_boss_no_host_entry` | `TestForkBossWakeAlert/no_terminal_alerts_at_once,_once` | |
| `UndeliverableTests.test_dedup_and_reset` | `TestForkBossWakeAlert/busy_boss`, `/draft_on_the_input_line` (one alert, row closed when the wake gets through, a new episode alerts again) | |
| `UndeliverableTests.test_not_due_is_not_reported` | `TestForkBossWakeAlert` (no alert under the limit) | |
| `UnknownStatusTests.test_draft_is_not_overwritten` | upstream's `TestBossWakeIdleOnly` ("owner mid-typing"); `TestForkBossWakeAlert/draft_on_the_input_line` | upstream never types over a draft |
| `UnknownStatusTests.test_busy_pane_foreground`, `test_working_status_is_not_undeliverable`, `test_m554_boss` | upstream's `TestBossWakeIdleOnly`; `TestForkBossWakeAlert/busy_boss` (alert only after the limit) | |
| `UndeliverableTests.test_undeliverable_director_prompt_failed`, `UnknownStatusTests.test_m554_director`, `test_worker_unknown_status_gets_nothing` | do not apply | no director role on the Go runner; workers are never woken |
| `test_boss_mail.py` `StaleUnreadTests.test_default_is_one_hour`, `test_config_threshold_is_honoured` | `TestForkBossAlertsOff` (setting range); the default in `Defaults` | |
| `StaleUnreadTests.test_59_min_is_not_stale`, `test_threshold_exactly_60_min_alerts`, `test_threshold_61_min_alerts_the_director` | `TestForkBossStaleAlert/59_minutes:_none;_exactly_60:_one` | the alert goes to the owner, not a director |
| `StaleUnreadTests.test_dedup_one_alert_per_episode_and_a_new_one_after_the_mail_was_read` | `TestForkBossStaleAlert/three_deliveries_without_an_ack` | |
| `StaleUnreadTests.test_not_live_agent_is_ignored` | `TestForkBossAlertsOff/boss_off` | |
| `StaleUnreadTests.test_routing_director_to_boss_everyone_else_to_director_once_each` | do not apply | no mail between agents and no director: unread mail is boss work left unacknowledged |
| `boss_wake_other_after_s`, mail kinds | do not apply | no mail on the Go runner |
| none (no console page read the feed) | `TestForkAlertsView`, `TestForkWorstAlert`; vitest `Alerts.test.tsx` | the console view is new |
| none | `TestForkBossStaleAlert/21_old_refs:_20_named_and_1_more`, `TestForkBossAlertsOff/halted`, `/switch_off`, `/store_error`, `TestForkBossAlertsDaemon` (one real daemon turn) | |
