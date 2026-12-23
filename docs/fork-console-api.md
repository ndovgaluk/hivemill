# Fork console API: page JSON

The React console (`web/app`, [fork-ui.md](fork-ui.md)) reads every page as JSON from the same code that draws upstream's HTML page. Code: `go/internal/hm/fork_page_json.go`; tests: `fork_page_json_test.go`.

## Addresses

- `GET` or `HEAD` `/api/fork/v1/page` followed by a page's path and query, for example `/api/fork/v1/page/tasks?status=held`. The home page is `/api/fork/v1/page/`.
- A settings page also answers JSON at its own address when the request is a `GET` or `HEAD` with `Accept: application/json`, for example `/settings/limits`. The session cookie (`hm_console`) has the path `/` since [HM-179] (it was `/settings` and `/act`), so every address receives it; the Settings screens still read at their own address.
- Pages are the routes of `obsRoutes()` without `/api/`, `/assets/` and `/act/`. These are not pages either: `/settings` and `/settings/` (redirects), `/settings/login` (a fetch must not use up the one-time link), and `/settings/theme`, `/settings/logout`, `/settings/agents/session` (POST only). Any other path under the prefix answers 404 `{"error":"not a page"}`.
- A non-GET request under the prefix is refused with 405 before routing, so no console write runs through it.
- `GET` or `HEAD` `/api/fork/v1/flow/task?k={machine}/{task}`: the flow payload of one task, not a page envelope ([fork-flow.md](fork-flow.md)). 200, 404 for an unknown key or a task of another factory, 400 for a malformed key. `/api/fork/v1/flow/goal?g={goal}`: the same payload for a goal (404 for a goal with no task here, 400 without `g`).
- The fork's own pages (`forkPages` in `fork_shell.go`, first `/fork/flow`) get the React shell in a browser and 404 without it; they have no twin.
  - Their frame (HM-119, planner's choice A): a fork page borrows the envelope of the console page it belongs to, so it keeps the sidebar, crumbs and top bar without a Go twin. `forkPageOf` in `web/app/src/screens/registry.ts` maps the path to the page before the kind is looked at; the page's `frame(href)` names the borrowed address (`/fork/flow?k=` loads `/task?k=`, `?g=` loads `/goal?g=`, neither loads `/`, the Home frame). The h1 and the last crumb add the fork page's name (`Task T-109 · Flow`); the frame page's filters and usage note are dropped because they act on that page. Since HM-162 the flow page only redirects in the app to its frame page with the same query; a frame that fails (unknown task or goal, 404) ends on that page's own not-found state. Why: a twin per fork page would duplicate the envelope code in Go for each new page, and the console already has the envelope of every task and goal.
- `GET` or `HEAD` `/api/fork/v1/tsr/goal?goal={goal}[&refresh=1]`: the goal's linked Taskosaur keys read live from Taskosaur (seam S84, `fork_tsr_live.go`, HM-158). No sign-in. 400 for a malformed goal id, 404 for an unknown goal. See "Taskosaur list of a goal" below.
- `GET` `/api/fork/v1/tsr/events?goal={goal}`: a server-sent event stream that says when the goal's Taskosaur list changed (seam S84, `fork_tsr_feed.go`, HM-159). No sign-in. 400 for a malformed goal id, 404 for an unknown goal, 503 when 32 streams are already open. See "Realtime feed" below.
- `POST /login` (fields `username`, `password`, `next`, `remember`): signs a user in when users are on ([HM-179], `fork_auth.go`). A right name and password answer `303` to `next` with the session cookie (`Path=/`; 12 hours, or 10 years with `remember=on`); anything else answers `401` "Wrong username or password.". `GET /login` serves the console's sign-in screen.
- **Sign-in gate** ([HM-179]): with `console_sign_in` on and users set up (`hivemill console user add`), every address except `/login`, `/settings/login` and `/assets/` needs a session. Without one, a browser page load (`GET` with `Accept: text/html`) answers `302` to `/login?next=...`, and any other request answers `401` with `{"error":"sign in"}`.
- **Lockout and rate limits** ([HM-180], `fork_auth_limit.go`), only when users are on: five wrong passwords in a row lock that user for 15 minutes; while locked every try answers `429` "Too many tries. Wait {n} minutes." with `Retry-After`, and the password is not checked. Per address, at most 10 `POST /login` and 120 requests without a session a minute; over that the answer is `429` "Too many requests." (`{"error":"Too many requests."}` for a non-HTML request) with `Retry-After`. Failed sign-ins write `console.login_failed` (`user`, `ip`, `why`: password, unknown, disabled, locked; never the password); a lock writes `console.locked`.
- **Machine readers** ([HM-180]): with sign-in on, `GET`/`HEAD` under `/api/obs/` and `/api/portfolio` need no session from a loopback peer without `X-Forwarded-For`, or with `Authorization: Bearer {obs_reader_token}` (a secret on the Keys page). The console's hub sends its own `obs_reader_token` to its peers; the herdr dashboard sends `HIVEMILL_OBS_TOKEN` when that variable is set.

## Answer

The status is the one the page would have had (200; 400 for a bad date range; 403, 404, 409, 500), with `Content-Type: application/json`:

| Key | Value |
|---|---|
| `api` | 1 (`ForkPageAPI`) |
| `kind`, `path`, `title`, `crumbs` | the page's kind, its path (without the prefix), title and breadcrumbs |
| `now`, `tz_offset_min` | when the page's data was read (RFC 3339), and the server zone's offset in minutes |
| `signed`, `csrf` | an open console session (the session cookie, or the form cookie on other pages); `csrf` is the token the page's forms carry, only when signed |
| `user` | the signed-in user when users are on: `name`, `role` (`admin` or `super_admin`; a one-time-link session is `owner`, `super_admin`) and `remembered` ("Keep me signed in"); left out otherwise ([HM-179]) |
| `page` | the page model (`obsPage`) as `encoding/json` writes it |
| `derived` | values the template computes and React cannot rebuild from `page` (`forkDerived`, `go/internal/hm/fork_derived.go`): `shell` (scope label, home, reload, waits, usage note) and `filters` (page.html's filters block: shown or not, summary, hidden fields, presets, date range, selects, Reset, range note). The Work pages add: `tasks_table` on `/tasks` and `/goal` (per row, by group and index: links, state word and tone, PR number, cost and tokens cells with their tone; `pending`, `cols`), `goals` on `/goals` (per open and done row: link, priority set, criteria tagged, cost text, state word and tone), `goal` on `/goal` (the goal's same values plus head word, head tone, cost and tokens) and `project` on `/project` (per goal line: link, cost text, machines). The task pages (`fork_derived_task.go`) add `task` on `/task` (Investigate and History links, Machines and JSON links, the All factories link when the server has a hub, trace id, PR link and number, the task's origin machine, per phase its cost words, per attempt its Investigate link, per attempt row its session link, per session its links, cost cell, tokens and Investigate usage line, per event its session link and summary, the selected step's PR link) and `session` on `/session` (cost cell, the four token counts, Conversation and Tool calls links, which view is on, tool count, the link back to the task and its PR, per turn a tool call's status and elapsed words, per event its session link and summary). The decision controls on `/task` draw disabled: answering from React arrives with the writes task. The overview pages (`fork_derived_overview.go`) add `home` on `/` and `/now` (the tabs with their links, per look row its link and all-projects mark, per inbox row its need word and its Prompts, Investigate and PR links, per running row its links and cost, per planner row its session link and cost, per machine row its link and the json:"-" ages and stale marks, the portfolio's links and costs, the page links, and the spent and cap words), `board` on `/board` (the board sentence, the view toggle, the columns with each group's name, shown cards, cards behind "more" and their counts, per card its panel link and current mark, the empty stages, and the panel's links, phase cost and earlier-steps words), `machines` on `/machines` (MachinesPage.View, which is json:"-", and ReadyText) and `hub` on `/all` (LeftOut; per need its links, tone and Open label; per factory its peer links, money words, budget words and the planner's last wake). `/limits` needs none. The Insights pages (`fork_derived_insights.go`) add `flow` on `/flow` (the range with the next wider range in days, the timing toggle, per stuck and long row its links and the view-all links, the stage totals, the merged-per-day peak and chart, and in the timing view the history: rows, sort heads, hidden form fields, stages, reset and wider links), `quality` on `/quality` (the gauge percent, per bouncing row its links, age and waste names, the weekly chart with its peak and total, the project sort heads and links, per churn finding its kind and links, the waste age and stale mark), `spend` on `/spend` (pending and failed, the takeaways and keys of both charts, the cost chart and the token chart, the cache share, the group-by switch, per row its links, tokens and share, per day its tokens and USD, per waste finding its kind and links, per polling tool its top sessions' links, the limits tick positions) and `changelog` on `/changelog` (trend, peak day and spark label, cost and per-PR words, the group and goal chips, per group its cost and per entry its links, time, PR number and cost, the show-more link). The settings pages (`fork_derived_settings.go`) add `settings` on every `/settings/...` page: `tabs` (id, label, link, current, in consoleView.Tabs() order), `tab_label`, `context` (the hidden fields upstream's search forms carry), `search_action`, `actions` (each form's post address by its kind: limits, projects, agents, agents_session, review, machines, guardrails, keys, notifications, logout), `links` (usage, agents, tasks, skills), `editor_hrefs` (per limits group and row the editor link), `hit_hrefs` (per search hit its link), `models` (per model its tokens and cost this week and its roles' links) and `mcp` (per declared server the names of its environment variables and headers and its arguments text; never a value). Every page adds `tsr` (`fork_tsr.go`): `web_url` (only an http or https address), `goals` and `tasks` (per id its linked Taskosaur keys, each with `key` and `kind`: story or child); `{}` when nothing is linked, also on the hub. Every page also adds `control` (`fork_control_post.go`): `halt` (`on`, `reason`, `since`, `by`, `closing`: the runs still active while halted) or `null`, `holds` (per goal id its `hold`, paused or stopped, `reason` and `since`) and `running` (the active runs); empty on the hub. Secret values never reach the envelope: the keys page carries names, uses, sources and change times only. A chart (`forkChart`) is what upstream's barChart draws: `name`, `days` (per day its values, hover text and date label, empty when barChart leaves it out), `ticks`, `top`, `peak`, `peak_label`, `skip` (the empty days cut from the start) and `note`; `TestForkChartsMatchPage` checks each one against the page's SVG. Ages in `derived` (`forkAgo`) are measured from the page's own clock (`AsOf`), not the wall clock, so the fixtures stay stable. The shell refetches these five kinds every 30 s while the tab is visible and nobody types (`liveKinds` in `screens/registry.ts`, `layout/useLiveRefetch.ts`), never with `refresh=1` |
| `nav` | `primary` and `section` (the shell's navigation) and `rail`; on the console also `lists`, the fork's sidebar goals and tasks (`go/internal/hm/fork_nav.go`, see `docs/fork-features-on-go-runner.md`): `goals` and `tasks`, each `{shown, more, more_label, more_href, done}`, goals also `stopped`. The hub has no `lists` |

Rules for `page`:

- Same model as the page: fields are only ever added, by upstream or under `derived`. No upstream struct gets JSON tags from the fork.
- A struct without JSON tags is written with its Go field names (`TasksPg`, `Console`). A struct upstream tagged keeps upstream's names and omissions: `TaskRow` is `key`, `task`, `state` ..., and its `Href`, `GoalHref`, `InvestigateHref` and `HistoryHref` are tagged `json:"-"`, so server-built links of tagged structs reach React through `derived`.
- Charts drawn on the server (`template.HTML` fields) are tagged `json:"-"` and are not sent.
- Over the `/api/fork/v1/page` address a settings page sees only the form cookie, so `page.Console.Signed` is false there even when `signed` is true. The Settings screens read at the page's own address.

## Answers a page writes itself

Some handlers answer without drawing the page (`goalPage` without `g` redirects to `/goals`; refusals use `http.Error`). Over the twin they stay JSON:

- A redirect keeps its status. A local `Location` points at the target's twin (`/api/fork/v1/page/goals`), so `fetch` follows it to JSON, and the body is `{"redirect": location}`. At a settings page's own address the `Location` is left as it is; `fetch` follows it with the same `Accept` header.
- A plain-text refusal keeps its status, with body `{"error": text}`.
- A model JSON cannot encode answers 500 `{"error":"encode"}`, never half a body.

## Writes

The React console saves through upstream's own console forms: a `POST` to the form's `action` (`/settings/...`, `/act/answer`, `/act/approve`, `/act/hold`), urlencoded, with the page's fields, the envelope's `csrf` in field `csrf`, and `Accept: application/json`. The handler, its checks and its audit are upstream's; only the answer is JSON ([ADR fork-0001](adr/fork-0001-console-json-answers.md)).

**Users and account** ([HM-181], `fork_auth_users.go`; fork pages, with the same session and `csrf` checks):

- `GET /settings/users`: super admin only (403 "only a super admin manages users" for others, 404 when the console is open). `page.Console.Users` holds `rows` (`name`, `role`, `disabled`, `locked`, `created`, `self`, `last_super`), `roles` (`id`, `label`) and `rules` (the name and password rules). `derived.settings` lists the `users` tab and the `users` action only for a super admin, and the `account` action only for a user session (not the owner's link).
- `POST /settings/users`, field `op`: `add` (`name`, `role`, `password`), `role` (`name`, `role`), `disable` and `enable` (`name`), `password` (`name`, `password`: a reset, which also clears a lock), `delete` (`name`; a danger confirm step first, then again with `confirm=yes`). Refusals answer 422 with one sentence: "the last super admin stays" (delete, disable or demote the last enabled super admin), "not on yourself" (delete or disable yourself), "the first user must be a super admin", "no such user", or the name, role and password rules. An unknown `op` answers 400. After `role`, `disable`, `password` and `delete`, every session of that user ends. Each change writes `console.change` with `what` = `user {name} {op}` (for `role`, the old and new role), never a password.
- `POST /settings/account`, field `op`: `password` (`current`, `password`; a wrong `current` answers 422 "Current password is wrong."; the user's other sessions end, this one stays) or `forget` (the user's other remembered sessions end; this one becomes a 12-hour session and its cookie is set again). The owner's link session answers 422 "the owner link has no password". Both go to `back` (default `/settings/limits`).
- The JSON answer's `flash` carries the sentence ("Added bob.", "Password changed.", ...).

| Upstream answer | JSON answer |
|---|---|
| 303 redirect with a flash cookie (or `?saved=N`) | `200 {"ok": true, "location": "...", "flash": "...", "flash_bad": false}` |
| confirm step (drawn with 200) | `200 {"ok": false, "confirm": {...}}` |
| page drawn again with 422 (invalid values) or 409 (stale hold) | `{"ok": false, "status": 422, "error": "...", "page": envelope}`, plus `confirm` when the page was a confirm step |
| plain-text refusal (401 no session, 403 token, origin or reserved key, 404, 405) | `{"ok": false, "status": 403, "error": "..."}` |

`confirm` holds `title`, `text`, `danger`, `action` (where to post again), `fields` (every hidden field of the confirm form except `csrf`, with `confirm=yes`), and when they apply `changes` (`Key`, `Name`, `Old`, `New`, `Effect` per setting), `release` (the build to type in field `words` as `release build N`), `words` (what was typed), `stale` (the hold changed: nothing to confirm, only a way back) and `error`.

- The app posts `fields` again to `action` with its token; the server checks everything again.
- `flash_bad` marks a flash that reports a failure.
- A post without the JSON `Accept` header gets upstream's HTML answers unchanged.
- A secret typed on Keys is sent once and not kept by the app; the form is cleared after the save.

The fork's own stop controls (seam S67, `go/internal/hm/fork_control_post.go`) are posted the same way, after upstream's origin, session and token checks:

| Route | Fields | Confirm first |
|---|---|---|
| `/act/fork/halt` | `reason`, `confirm`, `back` | yes: the running sessions and their open pull requests |
| `/act/fork/start` | `reason`, `back` | no |
| `/act/fork/goal` | `goal` (a goal id), `action` (`pause`, `resume`, `stop` or `restart`), `reason`, `confirm`, `back` | pause, stop and restart: that goal's sessions and open pull requests |
| `/act/fork/project-gate` | `project`, `mode` (`pr`, `none`, or empty to follow the factory) | no; 422 for a bad mode or an unknown project (`fork_project_gate.go`, docs/fork-gates.md) |
| `/act/fork/tsr` | `goal`, `key` (upper-cased), `action` (`link` or `unlink`), `back` | no; flash `tsr_linked`, `tsr_unlinked`, or the failures `tsr_bad_key` and `tsr_no_goal` (nothing changes); a bad action is 400 (`fork_tsr_live.go`) |

- `reason`: trimmed, at most 200 characters (400 above), default `owner: ACTION (console)`. A bad goal id or action is 400.
- The actor recorded is upstream's console actor `owner-ui`, with a `console.change` audit row.
- A refusal (already halted, a closed goal) is 409 with its words; a step that failed while the others ran is 409 too.
- The flash is a code from a fixed list (with the goal id for goal controls), read and dropped from the JSON answer; no request text reaches it.

## Taskosaur list of a goal

`/api/fork/v1/tsr/goal` answers only Taskosaur data, plus which keys are linked to the goal. It never carries the token, a description, an attachment or Taskosaur's error text.

- Top level: `goal`, `web_url` (as `derived.tsr.web_url`), `error`, `as_of` (RFC 3339), `version`, `truncated`, `live`, `groups`.
- `error` is one of:
  - `""`;
  - `not_configured`: no valid `tsr-url` or `tsr-token` file in `~/.config/factory`;
  - `unauthorized`: Taskosaur answered 401 or 403;
  - `unreachable`: anything else, a timeout included.

  With an error, `groups` still lists every linked key, each with an empty title and no rows.
- `groups`, in link order (`created`, then key), are the linked keys that have children: `key`, `title`, `type`, `color`, `rows`.
  - A key Taskosaur answers 404 for is a group with `missing: true`.
  - The linked keys without children form one last group, with `key` empty and one row each.
- A row is `key`, `title`, `color`, `state`, `in_review`, `status` (Taskosaur's status name).
  - `state` follows Orca's rule: category IN_REVIEW or DONE is `done`, and IN_REVIEW also sets `in_review`; IN_PROGRESS is `active`; anything else is `todo`.
- Cache: each key's read is kept for 30 seconds, with one Taskosaur read per key in flight.
  - `refresh=1` skips the cache only for a signed-in session; anonymously it is ignored.
  - Only the first 20 linked keys are read; more sets `truncated: true`.
  - The answer waits at most the client's request timeout (15 s); each request is tried once.
- `version` rises whenever a cached key of the goal is dropped (by a link, an unlink or an invalidation) or is read again with a different result.
  - `ForkTsrInvalidate(id)` (a task or child id) and `ForkTsrInvalidateAll()` are the entry points of the realtime feed (HM-159).
- `live` is true when the realtime feed of every Taskosaur organization in the answer is connected.

## The goal page's Taskosaur panel

The floating panel on the goal page (`web/app/src/components/tsrPanel/`, HM-160) reads two addresses:
- `/api/fork/v1/tsr/goal?goal={goal}` for the list. Its refresh button adds `refresh=1`, which counts only when signed in.
- `/api/fork/v1/tsr/events?goal={goal}` with `EventSource`. A `changed` event whose version differs from the shown one reads the list again.
  - While the stream is down, the list is read every 30 s.
  - While the tab is hidden, the stream is closed. When the tab shows again, the list is read once and the stream reopens.
  - No read happens while the add input has text in it.

It writes through `POST /act/fork/tsr` (`link` from its add row, `unlink` from a remove button after a confirm), only when signed in. When the page's content is at least 900 px wide, its header row sits at the right end of the goal's head, starts folded (it covers nothing), and opened it drops down over the page as a floating panel; Escape or the fold button closes it and focus returns to the button. Narrower, it is a block under the goal's head. The owner's fold choice is kept in localStorage under `factory-tsr-panel` (`0` folded, `1` open) and wins over the folded default.

## Realtime feed

While `factory`'s console server runs (seam S86 in `serveObsTracked`), `fork_tsr_feed.go` keeps one connection to Taskosaur's realtime gateway per organization of the keys read so far, with the token of `tsr-token` (`go/internal/tsr/feed.go`).

- Protocol: Socket.IO 4 over a WebSocket only, namespace `/events` on the API's origin (path `/socket.io/`). The token goes in the connect packet's `auth`; after Taskosaur's `connected` event the feed sends `join:organization`.
- `tasks:changed` with `taskIds` drops every cached key whose task or child is one of them; without `taskIds` (more than 200 changed), every key of the organization.
- On every connect the organization's keys are dropped too: changes made while the feed was away reached nobody.
- A lost connection is retried after 2 s, doubling up to 60 s. Each state change logs one `hivemill: taskosaur feed` line on stderr, never the token.
- Without valid `tsr-url` and `tsr-token` files no feed runs. The organizations are followed every 30 s and right after a goal list is read.
- The stream sends `event: changed` with `data: {"goal":…,"version":…}` at once and whenever the goal's `version` rises, and a `: keep-alive` comment every 25 s. It carries no Taskosaur data: the page reads `/api/fork/v1/tsr/goal` again. It ends when the server stops.

## Seams

One line each, listed in [fork-seams.md](fork-seams.md): `forkPostRequest` at the top of the POST branch of `console()` (S41), `forkPageRequest` at the top of `obsServer.ServeHTTP` (after `obsGuard`) and of `hubServer.ServeHTTP` (after the assets), and `forkPageJSON` at the top of `renderObs` and in `loadFail`. Every page is drawn through `renderObs`, so a page upstream adds later gets its twin without a fork change.

`derived.gate` (Task page only, `fork_project_gate.go`): `review` (`required`, `not_required` or `unknown`, from the run's last gate record) and `hand_merge` (`{verified, why}` from the last `fork.hand_merge` event, or null). `nav.alerts` (every page, `fork_alerts_view.go`): `{open, worst}`, the open owner alerts and the most important kind. `derived.alerts` (Home only): `[{kind, ref, since, link, age}]`, oldest first. `derived.boss` (Home only): `{on, last_wake, pending, pending_since}`. `derived.pool` (Machines page only, `fork_pool.go`): `on`, `cap` and `free` (`[{project, count}]`, the free pooled clones). Settings, Fork carries `project_gates` (`factory`, `rows` of `project`, `name`, `mode`, and `action`).
