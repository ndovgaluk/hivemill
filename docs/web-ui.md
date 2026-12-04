# Factory web UI

> **Legacy pipeline.** This page describes the paused chain of agents, kept as the rollback. The current flow is the runner: [option-b-runner.md](option-b-runner.md).

A small web page that shows what the factory is doing: goals, tasks, agents, resources, throughput, quality and token cost. It is started with `factory serve`.

## What it is

- **Read-only, with one exception.** It shows information; you cannot spawn, stop or merge from it. It answers GET and HEAD, plus the Settings page's two POST paths: `/settings` changes a few curated settings and `/settings/gate` switches a project's merge gate (HM-53), both only while the server is bound to a loopback address (see `/settings` under Pages).
- **LAN-only.** It listens on one private LAN address. It refuses to start on `0.0.0.0`, on a wildcard, or on a public address.
- **No login.** There is no password and no TLS (see "Security" below).
- It never shows prompt text, message bodies, plan bodies or task specs. It shows titles, statuses, counts and metadata only.

## The URL

Open **http://<LAN IP>:8765/** in a browser on the home network, where `<LAN IP>` is the private address of the machine running the server (for example `192.0.2.10`, so **http://192.0.2.10:8765/**). The server prints the exact URL at start.

To reach it by a name instead, add that name to `serve_hostnames` (comma-separated, no port): `factory config serve_hostnames <your-host>` (for example `factory.example`), restart the server, and open **http://<your-host>:8765/**. The name has to resolve to the server's address in your own DNS or hosts file; the factory does not set that up.

How the address is chosen: unless you set `serve_bind`, the server uses the address your machine would use to reach the default route (it looks it up locally and sends no packet). The server answers only requests whose `Host` header is that address or one of the names in `serve_hostnames` (default empty: the bind address only), each with the port.

## Start it by hand

```
factory serve                  # uses the config below
factory serve --bind 127.0.0.1 --port 9000   # one-off override, e.g. for a local check
```

It prints the URL it is serving, runs until you press Ctrl-C and runs at low priority (`nice 10`).

## Start it at boot (optional, run by the owner)

The web UI is not installed by default. To enable it:

```
systemd/install.sh --with-serve     # links and enables factory-serve.service for the next boot
systemctl --user start factory-serve   # start it now (the installer never starts anything)
```

Run `install.sh` from the main checkout, not from a worktree. Preview what it would do with `systemd/install.sh --dry-run --with-serve`. Without `--with-serve` the installer behaves exactly as before and does not touch this unit. Stop or disable it with `systemctl --user stop factory-serve` and `systemctl --user disable factory-serve`.

The tick alerts the director when the installed unit (`~/.config/systemd/user/factory-serve.service`) drifts from the one on main; the owner then runs `systemd/install.sh --with-serve`, `systemctl --user daemon-reload` and `systemctl --user restart factory-serve`.

The unit runs with `Nice=10`, `MemoryMax=200M`, `MemoryHigh=150M`, `CPUQuota=50%`, `NoNewPrivileges`, `ProtectSystem=strict` and `ProtectHome=read-only`, so it cannot slow the factory down or write outside `~/factory`. Inside `~/factory` the code and work directories (`bin`, `roles`, `systemd`, `web`, `worktrees`, `.git`, `tests`) are mounted read-only too, so only the database directory itself stays writable. That is needed only because sqlite must be able to create the `db/factory.db-shm` file when no other process has the database open; the server itself never writes (read-only connection, `query_only`). Logs: `journalctl --user -u factory-serve`. The server also reloads itself: about once a minute it compares `web/**/*.py`, `scout/**/*.py` and `bin/factory` with what it started with; after a change that still imports in a fresh interpreter it finishes the in-flight requests and re-executes itself (same PID, same address and port, no `systemctl` needed). A change that does not import keeps the old code serving and logs one `error: code changed but does not import` line to the journal; the next change is checked again.

## Configuration

| key | meaning | default |
|---|---|---|
| `serve_bind` | LAN address to listen on | empty = auto-detect |
| `serve_port` | TCP port | `8765` |
| `serve_hostnames` | extra Host names accepted, comma-separated | empty = the bind address only |

`factory config` lists all keys with their values. Setting one needs the director role: `factory config serve_port 8766` (the director or boss does this on the owner's behalf). Restart the server afterwards. Only private addresses are accepted for `serve_bind`.

## Pages

Shell. Every page shares one frame. From 1024 px wide a grouped sidebar lists Work (Overview, Goals, Tasks, Agents), Insights (Throughput, Quality, Tokens, Changelog) and System (Resources, Settings). Under Goals the sidebar lists the active goals, each a link with its status icon, id, title, progress bar and "done/total tasks" (the goal you are on is highlighted); a "+" at the right end of Goals shows the 5 goals completed last, newest first, then the 3 blocked or cancelled goals changed last, and stays open across pages; it opens by itself when no goal is active. Under Tasks it lists the tasks in progress or in review the same way (status icon, id, title, goal), with a "+" that shows the 3 tasks finished last. With the org filter on, these lists hold that org's goals and tasks only. Below 640 px it becomes a top bar, a tab bar with four tabs (Overview, Goals, Tasks, Agents) plus More, which opens every section and the theme control. The status header shows "Updated hh:mm", a health pill and a "Needs you" badge with the number of items waiting for the owner. The pill reads, worst first: "Memory low", "Usage cap reached", "Gate closed" (with the queued count), "Claude usage n%", "Weekly usage n%", "Usage unknown" or "All normal". The theme control offers Auto, Light and Dark (Auto follows the system setting). Pages refresh every 60 s and keep the scroll position and the open sections.

Orgs (G-028). The factory can run two orgs side by side, a Claude org and a Cursor org, each with its own boss, director, team leads and workers (`scout/orgs.py`). Every page shows which org a thing belongs to with an org chip, "Claude" (terracotta) or "Cursor" (teal), with light and dark colour tokens (`--org-claude-*`, `--org-cursor-*`). The org implies the runtime, so the old runtime chip only appears next to the org chip when an agent runs on a different runtime than its org (for example the Cursor org's evaluator, which runs on Claude). Where the org comes from:

- a goal: `goals.org` (a DB without that column: every goal is in the Claude org);
- a task or a team: its goal's org;
- an agent: `agents.org`, else its name prefix (`cursor-coder-t-0840`), else an explicit `spawn_args` runtime, else its goal's org, else Claude (legacy unprefixed names such as `boss` or `lead-g-005-a`).

The status header has a global org filter, a segmented control "All · Claude · Cursor", carried as `?org=claude` or `?org=cursor`. Any other value means All and is never echoed. The sidebar, tab bar and the in-page links (filters, sort, range, breakdown) keep `?org=`, so the filter follows you from page to page; switching org from the header drops the page's other filters. The box's capacity (agent cap, memory, load, the spawn gate, Claude usage) is shared by both orgs and is never filtered.

- `/` Overview. When both orgs have goals or agents, it starts with two org lanes side by side (stacked on a phone): per org the boss and director (running, queued or not running), active teams (an active team still counts while its lead is parked; the lane shows teams, leads awake, parked, waking, and workers), live workers, active goals and queued agents, each linking to the filtered page, and a health pill (worst first: "Boss not running", "Director not running", "n need you", "n queued", "Idle", "All normal"). With `?org=` only that org's lane shows, and the sections below show only that org's needs-you items, goals, agents, merges and bouncing tasks (System stays shared). Then, in this order: "Needs you" (blocked tasks, escalations and requests, merges waiting for an OK, blocked or proposed goals), "System" (gauges for agents against the cap, available memory, load and Claude usage, with a link to Resources), "Open goals", "Agents running", "Shipped" (recent merges, linking to the changelog) and "Quality" (headline tiles and what is bouncing now, linking to /quality).
- `/goals` and `/goal/<id>`: an Org facet (All, Claude, Cursor with goal counts; the same `?org=` as the header), open goals with status, priority, org chip and progress, sortable, with "Needs you" and a collapsed "Done" list; one goal shows its org chip next to the status, what is blocking it, its success criteria (met or open, linked to the tasks), its tasks grouped by status, its intent, and a side rail with teams, plan version and dates. **Flow** (DVDG-544, top of `/goal/<id>`): one box per role that worked on the goal (Owner, Boss, Director, System for the CLI's kickoffs, Lead, PM, Coders, Reviewer, QA, Judge) with its agent count and time alive, pulsing while one of its agents is live, and one arc per pair of roles that messaged each other with the counts both ways. Clicking an arc highlights the block listing the messages between the two roles; clicking a box highlights that role's block (its agents, their status and time, and with `serve_show_text` their own summary of the work). Links and CSS `:target`, no JavaScript. **Metrics:** one goal shows a "Cost and time" card with merged PRs, the median wall time per merged PR, the estimated cost of its tasks, of its goal overhead and in total. Rework is the cost of the sessions of agents that started after the task's first rejection; lead and HQ cost is goal overhead and is never split across tasks. Every cost is an estimate at list prices (prices as of the date shown on the page, API-equivalent, not a bill), from the price table in `web/prices.py`; a model without a price shows as unknown, never as 0.
- `/tasks` and `/task/<id>`: all tasks as a table (status, ID, task, goal with the goal's org chip, assignee, PR with its CI state, rejections, updated), filterable by status and goal (with `?org=`, only that org's goals and tasks); one task shows its meta, verdicts, total time, rejections and attempts, the PR cycle and follow-ups. **Flow** (DVDG-544, top of `/task/<id>`): a diagram of the stages Goal (HQ) → Planned → Coding → Review / QA → Judge → Merged (Goal holds the HQ chain that led to the task: goal-level messages up to the task's creation, boss → director → lead, and the time from goal to task), each marked done, current, pending or skipped, with the time spent in it (an open stage counts until now) and a dashed loop back to Coding with the rejection and attempt counts; the current stage always pulses (stronger, and its incoming arrow moves, while an agent of the task is live; off under reduced motion); every box, arrow and the rejection loop is a link that highlights its block under the diagram (a stage, the instructions the stage received, the review stage). Hovering or focusing a stage shows its notes in a tooltip, oldest first: who did what and when (status changes, agent starts and ends, verdict kinds with the head commit, rejection causes, messages as sender → recipient with their subject); a table under the diagram repeats the same facts for touch and screen readers. A message goes to the stage of the worker it instructs (requests and decisions) or of its sender. With `serve_show_text=1` on a loopback-bound server, each message, the task's spec and acceptance, and each verdict opens to its full text, rendered as Markdown (headings, lists, quotes, code, tables, http(s) links; raw HTML stays text); otherwise that text is never read. Server-rendered SVG and CSS only (no JavaScript). **Metrics:** the `/tasks` table has sortable Cost, Tokens and Wall time columns (cost and tokens from the Claude session logs, shown as `n/a` for Cursor-org tasks, which report none; wall time is creation to merge for a merged task, `-` otherwise, and a task without a value sorts last in either direction). `/task/<id>` shows a lifecycle by stage, a "Cost and tokens" table per agent (input, output, cache read and write, cost) and a "Rework" line with its cost, its share of the task's cost and its causes. Rework is the cost of the sessions of agents that started after the task's first rejection; lead and HQ cost is goal overhead and is never split across tasks. Every cost is an estimate at list prices (prices as of the date shown on the page, API-equivalent, not a bill), from the price table in `web/prices.py`; a model without a price shows as unknown, never as 0.
- `/agents`: agents running (grouped by org, then team; the group header names the org when both orgs run agents), queued with the reason, teams with their org and lead state, then an "Ended" list; filter chips for status, org, role, goal and **runtime** (Claude Code vs Cursor Agent; shown only when some agent runs on another runtime than its org's, `?runtime=` still works). The summary line splits the running agents per org. Each agent shows its org chip; see [docs/runtimes.md](runtimes.md).
- `/resources`: the spawn gate (open or closed, derived, not live; its agents check reads "agents live 7/6 (Claude 3 · Cursor 4)"), capacity gauges (agents, memory, load, Claude usage), "Agents by org" (live, workers, leads, HQ, queued and runtime mix per org; only the filtered org with `?org=`), the checks behind the gate, spawns, queued, merges and escalations per day, recent events and the caps and config.
- `/throughput`: a range of 7, 14 or 30 days (default 14). Tiles for merges (a task counts once, on the day of its last merge), median and p90 time from spawn to merge, and agents running now (workers, leads, HQ); a note under the tiles, "n tasks open now (in progress or in review), m agents working on a task", where tasks open now counts tasks in progress or in review and agents working on a task counts live agents with a task; a column chart of merges per day; where the time goes (coding, review / QA wait, judge, rework); per goal; and the 10 slowest tasks. With `?org=claude` or `?org=cursor` every number on the page counts only that org. An unknown `?org=` means All. **Metrics:** a "Cost per merged PR" tile and a "Cost and tokens per merged PR" group with the median and p90 cost and tokens, over the merged Claude-org tasks that have a price (the page says how many of the merged tasks that is; Cursor reports no tokens). Rework is the cost of the sessions of agents that started after the task's first rejection; lead and HQ cost is goal overhead and is never split across tasks. Every cost is an estimate at list prices (prices as of the date shown on the page, API-equivalent, not a bill), from the price table in `web/prices.py`; a model without a price shows as unknown, never as 0.
- `/quality`: headline tiles with the change against the previous 14 days: rejections per merged PR, first-try merge rate, CI-blocked merges and median attempts. "Bouncing now" lists the tasks being rejected. Then, in this order: per team (merged, rejections, rejections per merged PR; team-less tasks are added before the ratios are computed), rejections by source (reviewer, QA, judge) with gate refusals (judge-blocked and merge-failed events, counted apart), rejections per week, and "More metrics": merged PRs, merged first try, merged after at least one rejection, rejections (reviewer, QA and judge fail/reject verdicts) with rejections per merged PR, gate refusals, rejections by cause (totals from recorded rejection_incidents when any exist, else “Not measured yet”), retries per merged task, CI pass rate and the latest team scores. With `?org=` the tiles, the bouncing list, the per-team table, rejections by source, the weekly chart and the 14-day deltas count only that org. An unknown `?org=` means All.
- `/changelog`: merged work, grouped by date or by goal, filterable by goal. With `?org=` the feed and the goal chips show only that org. An unknown `?org=` means All.
- `/tokens`: a range (today, 7 days, 30 days, all time) with Claude usage, a "Cursor runtime" table (see below), tiles for total tokens, cost estimate, cache read share and requests, a column chart by day, a breakdown by goal, task, agent, model or org, and the attribution quality of the sessions. A session's org is its attributed agent's org, else its goal's, else Claude. With `?org=` the token numbers are that org's only; `?org=cursor` hides the Claude plan gauges and shows the Claude Code usage of Cursor-org agents that ran on Claude (such as evaluators).
- `/settings` (HM-1): curated global settings in groups, each with its current value, its default and what it does. The first group is **Worktrees**: `worktree_reuse` (On/Off, see [worktree-reuse.md](worktree-reuse.md)) and `worktree_pool_max` (free worktrees kept per project, 0 to 50). The second group is **Automation** (HM-7), the steps the tick can do itself: `lead_parking`, `lead_less_dispatch`, `review_autospawn`, `coder_ci_handoff`, `prcheck_required`, `risk_tiers` and `mech_merge`, each as a list of its allowed values. The CLI does not validate these keys, so the page accepts only the values it offers and refuses anything else with 400 before the CLI runs. On a loopback bind (`factory serve --bind 127.0.0.1`) each setting has a form with a Save button; on a LAN bind the page is read-only and shows the `factory config <key> <value>` command instead. Saving runs `bin/factory config <key> <value>`, so the CLI validates the value (a refused value is shown under the setting, nothing changes), checks the role (the server's user acts as the owner) and records the usual `config set` event; the server's own database connection stays read-only. The last group is **Merge gate** (HM-53): one row per project saying what clears a change, "GitHub CI" (empty `gate_cmd`) or "Local test run" (the command of [local-gate.md](local-gate.md), section "This factory"), with a switch, and the project's last local gate run (number, result, duration, start, head) or "no run yet"; a project with any other gate command shows "Custom command" and the command, read-only. Switching posts to `/settings/gate`, which has the same checks as `/settings` plus a known project and one of the two modes (400 otherwise, before anything runs), and runs `bin/factory project update`: to the local run it sets `gate_cmd`, `gate_count_cmd` and `gate_timeout_s` 3600; back to GitHub it empties `gate_cmd` and `gate_count_cmd`; `required_checks` is never touched. Below the projects is the `gate_ignore_pending_ci` switch (HM-52).
- `/healthz`: plain "ok" for health checks. `/api/<page>.json` returns a page's data as JSON.

## Execution states (HM-47)

Every goal and task shows one state that says what is really going on, as a text badge (never colour or an icon alone)
followed by a one-line reason. The goal page header, the Goals list, the Overview's goal rows, the Tasks table and the task
page all show the same state for the same goal or task; a "What the states mean" legend sits above the Goals list.

| State | Goal | Task |
|---|---|---|
| Running | an agent of the goal is live or starting; the reason names who (role and agent) | an agent of the task is live or starting |
| Waiting | open, no agent running; the reason says why: queued for a start slot, being planned, waiting for approval, no agent running | queued, review and CI on its PR, not started, after a dependency, no agent running |
| Paused | held by the owner (`factory goal pause`, `docs/goal-controls.md`), or the whole factory is halted (`docs/urgent-stop.md`) | its goal is paused |
| Stopping | a stop was requested and an agent has not closed yet; the reason names it and the last failure (`close-failed`, ...) | the same |
| Stopped | stopped by the owner (`factory goal stop`) | its goal is stopped |
| Blocked | stuck; the label names who must act, e.g. "Blocked: owner" (red only when it is the owner) | status `blocked`, labelled with its `waits` |
| Done / Cancelled | as stored | as stored |

Running and Waiting are derived when the page is drawn; Paused and Stopped come from stored data (`goals.hold`,
`factory_halt`). The derivation is `web/execstate.py`, a fixed number of queries per page. The flow debugger's boxes keep
their own per-role states.

## Cursor usage: what is and is not measured

Cursor Agent CLI leaves no token or usage counts on this machine. Checked (read-only, no message content read) on 2026-11-01: `~/.cursor/chats/<hash>/<id>/store.db` holds a `meta` row (agent id, name, mode, created time, last used model) and encrypted content blobs; `~/.cursor/projects/<dir>/agent-transcripts/*.jsonl` lines carry only role, message and tool calls; `~/.cursor/ai-tracking/ai-code-tracking.db` tracks AI-written code hashes, scored commits and conversation summaries per model; `agent-cli-state.json` and `cli-config.json` are settings. None has input, output or cache token counts. Headless runs (`scout/cursor_harness.py`, `--print`) use `--output-format text`, so the factory captures no usage from the CLI's output either.

So `/tokens` never shows tokens or $ for the Cursor runtime. Its "Cursor runtime" table lists, per org and model, the Cursor-runtime agents of the range from the agents table: sessions (agent rows), how many are live now, and agent-hours (started to ended, or to now while live, clipped to the range), with the note "token usage not reported by Cursor CLI". The "By org" breakdown puts the Claude-log tokens and cost of each org next to its Cursor sessions and agent-hours. `web/prices.py` has no prices for Grok or Composer models; they would show n/a.

## Security

No authentication. Anyone who can reach your-box's LAN address on the port can read every page. The boundary is: bind to a private LAN address only, refuse 0.0.0.0/public addresses, a Host-header allowlist, GET-only, no secrets or message text rendered. Do not port-forward it. The Settings page's one write path, `POST /settings`, is refused unless every check passes: the server is bound to a loopback address (403 otherwise), the `Origin` header is this server's own origin (403), the form carries the token the server issued when it started (403; a server reload invalidates open forms, so reload the page), the body is a form of at most 1 KB (400/413), and the key is one of the page's curated settings (400). Only that page allows form submission in its Content-Security-Policy (`form-action 'self'`, with a same-origin referrer policy so the browser sends the Origin); every other page keeps `form-action 'none'` and `no-referrer`. One owner opt-in exception: `serve_show_text=1` shows instruction text (message bodies, task spec and acceptance, verdict summaries) in the task Flow section, and only while the server is bound to a loopback address, so it is never served on the LAN.

## What "token cost" means

Token cost on `/tokens` is an **estimate**. It is computed from the token counts in the Claude Code session logs, multiplied by **list prices** (the public per-token prices, with no discounts, plans or credits). The date the prices were last updated is shown on the page ("prices as of"). Your actual bill or plan usage can differ. Use it to compare days, models and teams, not as an invoice. The token totals come from the logged responses (deduplicated by message id and request id) and sit about 1.6% below Claude Code's own `cost-state` line. That line most likely also counts auxiliary or background calls that Claude Code bills but does not write to the session log, so the gap is expected and the page does not try to close it. For session 07576c04, `cost-state` reports 592 input and 3,673,932 cache-read tokens against 74 and 3,556,200 in the log (cost $0.9805 against $0.9648), and session 42039c02 shows the same pattern (540 input and 788,551 cache-read tokens against 22 and 715,553 in the log). Both sessions have an identical gap of +518 input and +7 output tokens, which points to a fixed per-session overhead rather than a random loss.

## Troubleshooting

- **"cannot listen on ...: Address already in use"**: another process uses the port. Either a second `factory serve` is running (`systemctl --user status factory-serve`), or something else holds 8765. Stop the other one, or pick another port: `factory config serve_port 8766` and restart.
- **"421 misdirected request"**: you opened the page with a name or address the server does not accept. Use the URL it prints at start. To allow another name, add it: `factory config serve_hostnames factory.example,other.example` and restart.
- **"refusing to bind ..."**: `serve_bind` is a wildcard or public address. Use a private LAN address or clear the key.
- **Page does not load from another machine**: check that you are on the LAN, that the IP is right (`ip -4 addr` on your-box), and that no firewall blocks the port.
- **Cannot open the database**: the factory home has no `db/factory.db` yet. Check `FACTORY_HOME`.

## Flow debugger bundle (React, DVDG-554)

How to use the debugger itself: [flow-debugger.md](flow-debugger.md). This section is about building it.

The Flow section of the goal and task pages is a small React app in `web/flowapp/` (TypeScript, Vite, React Flow). Its built files are committed under `web/static/flow/` (`flow.js`, `flow.css`, `manifest.json`), so `factory serve`, the tests and CI need no Node. It reads `/api/flow/goal/<id>.json` and `/api/flow/task/<id>.json`.

To change it you need Node LTS (for example through `nvm` inside WSL or Linux):

```
cd web/flowapp
npm ci             # once, from package-lock.json
npm test           # Vitest + React Testing Library
npm run typecheck
npm run build      # type check, Vite build to ../static/flow/, then python3 ../flowbundle.py writes manifest.json
```

Commit `web/static/flow/` together with the source change. `manifest.json` holds a SHA-256 of the files that shape the bundle (`src/` without tests, `package.json`, `package-lock.json`, `vite.config.ts`, `tsconfig.json`; computed by `web/flowbundle.py`), and `tests/test_web_flow_bundle.py` fails when it no longer matches the source: rebuild and commit.

The bundle obeys the server's content security policy: no inline script or style, no CDN, styles from `flow.css` only.

### Handing a step to an agent: "Copy for investigation" (DVDG-564)

Every selected step, box or arrow has a key chip (`M62` a message, `V12` a verdict, `E457` an event-log row, `S-T-0003` a task's spec, `box:coders`, `arrow:rw`) and a "Copy for investigation" button; `c` on the focused diagram does the same. The chip copies one line, for example `T-0003 V12`; the button copies a block with the scope, the key and its database row (`verdicts.id=12`), when, who to whom, the title and a link that reopens the page with that item selected (`?sel=V12`). It never contains message text. Look the row up with the `factory` CLI or a read-only query on that table and id. The page address always mirrors the selection, the timeline tab and the lens.

### Development page with hot reload and the Agentation toolbar (DVDG-563)

The dashboard's content security policy blocks hot reload and the feedback toolbar, so both live on Vite's own development page, never on `factory serve`:

```
cd web/flowapp
npm run dev        # http://localhost:5180/?scope=goal&id=G-001   (or ?fixture=goal / ?fixture=task)
```

- `/api`, `/static/app.css`, `/static/theme.js` and `/static/fonts` are proxied to a running `factory serve`, by default `http://127.0.0.1:18624` (set `VITE_FACTORY_URL` to change it). With no server running, `?fixture=goal` or `?fixture=task` shows the sample payloads in `src/fixtures/`.
- Editing a component updates the page in place (React Fast Refresh).
- `npm run build:watch` rebuilds `web/static/flow/` on every save, for checking a change on the real dashboard page with a manual refresh.

The Agentation toolbar (npm package `agentation`) (bottom right of the dev page) lets you click any element, write a note, and send it to the coding agent. It exists only on the dev page: the production build leaves it out, and `tests/test_web_flow_bundle.py` checks that. Both packages (`agentation`, `agentation-mcp`) are dev dependencies under the PolyForm Shield 1.0.0 licence (source-available; fine as a personal development tool).

- Live sync (default): the toolbar posts to the Agentation server at `http://localhost:4747` (`VITE_AGENTATION_ENDPOINT` overrides it). Copy-and-paste mode instead: `VITE_AGENTATION_MODE=copy npm run dev`.
- Start the server: `npm run agentation`. Check it: `node node_modules/agentation-mcp/dist/cli.js doctor`.
- Register it for your coding agent once, at **user** scope (never as a committed `.mcp.json`: factory agents run Claude Code in checkouts of this repo and would all be offered it):

  ```
  claude mcp add --scope user agentation -- node /home/user/src/hivemill/web/flowapp/node_modules/agentation-mcp/dist/cli.js server
  ```

  (use the absolute path of your clone)

Round trip, four steps:

1. `npm run agentation` in one terminal, `npm run dev` in another.
2. Open `http://localhost:5180/?fixture=goal`, click the toolbar, click a box and add a note.
3. In a new Claude Code session (one started after the `claude mcp add`), ask it to call `agentation_get_all_pending`.
4. The note, the page and the element it names come back.

## Token index: sandboxed worker transcripts (T-0163)

`web.tokens.TokenIndex` scans `~/.claude/projects` and, when no explicit `root` is given, every
`<scout.workerbox.WORKERS_ROOT>/<agent>/claude/projects` that exists (sandboxed workers write there). Sessions are
attributed exactly as before. Files are keyed by full path, so the same basename in two roots is two entries.
Worker files are confined: each file's realpath must be a regular file inside that agent's own `claude/projects`;
symlinks pointing elsewhere are skipped. `TokenIndex(root, extra_roots=[...], workers_root=...)` adds roots without
changing the meaning of `root`.

## Visual QA

The retired `ci/visual_qa.py` tool captured every page (`/`, `/goals`, a goal, `/tasks`, a task, `/agents`, `/resources`, `/throughput`, `/quality`, `/changelog`, `/tokens`) in light and dark at 1280x860 and 390x844 (44 PNGs) and checks them. It was removed with the legacy web tests. Use the current Go observability tooling described in [obs-ui.md](design/obs-ui.md).

- **Overflow**: the page must not scroll sideways, and no element may reach past the viewport unless a horizontally scrolling ancestor (`overflow-x: auto/scroll`) contains it. The report names the selector and its right edge.
- **Blank**: on the overview at 1280 px, at most 35% of the content column (right of the sidebar) may be 8x8 px cells of one uniform colour equal to the page background. The share is printed with one decimal.
- **Contrast**: every text pair of the design tokens in `web/static/app.css` must reach 4.5 and every non-text pair 3.0, in both themes (same pairs and formula as `tests/test_web_design.py`).
- **Speed**: the median of 5 server-side renders (HTTP GET to the local server) per route must stay under 200 ms.

The thresholds are constants in the script and no option changes them. Options: `--routes /a,/b` (subset), `--out DIR` (keep the PNGs; default is a temp dir that is removed), `--browser PATH` (an installed chrome-headless-shell instead of the pinned download), `--json FILE` (machine-readable result). The last output line is `visual-qa: PASS` (exit 0) or `visual-qa: FAIL (<n> problems)` (exit 1); exit 2 means setup failed (no browser, seed failed, live home refused).

It never touches the live home: the demo DB is seeded into a temp `FACTORY_HOME`/`HOME`, served on 127.0.0.1 on a free port, and the server, browser and temp dir are removed when the run ends, also on Ctrl-C. The theme is chosen with the browser's emulated `prefers-color-scheme`; the server needs no QA route.
