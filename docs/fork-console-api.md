# Fork console API: page JSON

The React console (`web/app`, [fork-ui.md](fork-ui.md)) reads every page as JSON from the same code that draws upstream's HTML page. Code: `go/internal/hm/fork_page_json.go`; tests: `fork_page_json_test.go`.

## Addresses

- `GET` or `HEAD` `/api/fork/v1/page` followed by a page's path and query, for example `/api/fork/v1/page/tasks?status=held`. The home page is `/api/fork/v1/page/`.
- A settings page also answers JSON at its own address when the request is a `GET` or `HEAD` with `Accept: application/json`, for example `/settings/limits`. The browser sends the session cookie (`hm_console`, cookie path `/settings` and `/act`) only to those addresses, so the Settings screens read there and upstream's sign-in check runs unchanged. The session cookie and its path are unchanged.
- Pages are the routes of `obsRoutes()` without `/api/`, `/assets/` and `/act/`. These are not pages either: `/settings` and `/settings/` (redirects), `/settings/login` (a fetch must not use up the one-time link), and `/settings/theme`, `/settings/logout`, `/settings/agents/session` (POST only). Any other path under the prefix answers 404 `{"error":"not a page"}`.
- A non-GET request under the prefix is refused with 405 before routing, so no console write runs through it.

## Answer

The status is the one the page would have had (200; 400 for a bad date range; 403, 404, 409, 500), with `Content-Type: application/json`:

| Key | Value |
|---|---|
| `api` | 1 (`ForkPageAPI`) |
| `kind`, `path`, `title`, `crumbs` | the page's kind, its path (without the prefix), title and breadcrumbs |
| `now`, `tz_offset_min` | when the page's data was read (RFC 3339), and the server zone's offset in minutes |
| `signed`, `csrf` | an open console session (the session cookie, or the form cookie on other pages); `csrf` is the token the page's forms carry, only when signed |
| `page` | the page model (`obsPage`) as `encoding/json` writes it |
| `derived` | values the template computes and React cannot rebuild from `page` (`forkDerived`, `go/internal/hm/fork_derived.go`): `shell` (scope label, home, reload, waits, usage note) and `filters` (page.html's filters block: shown or not, summary, hidden fields, presets, date range, selects, Reset, range note). The Work pages add: `tasks_table` on `/tasks` and `/goal` (per row, by group and index: links, state word and tone, PR number, cost and tokens cells with their tone; `pending`, `cols`), `goals` on `/goals` (per open and done row: link, priority set, criteria tagged, cost text, state word and tone), `goal` on `/goal` (the goal's same values plus head word, head tone, cost and tokens) and `project` on `/project` (per goal line: link, cost text, machines). The task pages (`fork_derived_task.go`) add `task` on `/task` (Investigate and History links, Machines and JSON links, the All factories link when the server has a hub, trace id, PR link and number, the task's origin machine, per phase its cost words, per attempt its Investigate link, per attempt row its session link, per session its links, cost cell, tokens and Investigate usage line, per event its session link and summary, the selected step's PR link) and `session` on `/session` (cost cell, the four token counts, Conversation and Tool calls links, which view is on, tool count, the link back to the task and its PR, per turn a tool call's status and elapsed words, per event its session link and summary). The decision controls on `/task` draw disabled: answering from React arrives with the writes task |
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

## Seams

One line each, listed in [fork-seams.md](fork-seams.md): `forkPageRequest` at the top of `obsServer.ServeHTTP` (after `obsGuard`) and of `hubServer.ServeHTTP` (after the assets), and `forkPageJSON` at the top of `renderObs` and in `loadFail`. Every page is drawn through `renderObs`, so a page upstream adds later gets its twin without a fork change.
