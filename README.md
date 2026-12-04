<a id="readme-top"></a>

<!-- README media slots. Each SLOT marker names a block that T-0480 (new screenshots) or T-0708 (video v2) swaps by
     changing only the file path or URL inside it, never the surrounding layout. See docs/readme-media.md. -->

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/images/wordmark-dark.svg"><img src="docs/images/wordmark-light.svg" alt="Hivemill" height="72"></picture></p>

<h3 align="center">Every merged PR proven against its spec, at a known cost.<br>A self-hosted runner for Claude Code: one session per task, a gate that re-runs the proofs, and a fresh judge.</h3>

<p align="center">
  <a href="https://github.com/volekerb/hivemill/actions/workflows/tests.yml"><img src="https://github.com/volekerb/hivemill/actions/workflows/tests.yml/badge.svg?branch=main&event=push" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License: MIT"></a>
  <a href="docs/go-toolchain.md"><img src="https://img.shields.io/badge/go-runner-00ADD8.svg" alt="Go (the runner)"></a>
  <a href="docs/SETUP.md"><img src="https://img.shields.io/badge/python-3.11%2B-blue.svg" alt="Python 3.11+"></a>
  <a href="https://github.com/volekerb/hivemill/releases"><img src="https://img.shields.io/github/v/release/volekerb/hivemill?include_prereleases&sort=semver" alt="Release"></a>
</p>

<p align="center">
  <a href="#quickstart"><b>Quickstart</b></a> ·
  <a href="docs/option-b-runner.md">How the runner works</a> ·
  <a href="docs/README.md">Docs</a> ·
  <a href="SECURITY.md">Security</a> ·
  <a href="https://github.com/volekerb/hivemill/discussions">Discussions</a>
</p>

<!-- SLOT:VIDEO (T-0708): replace only the bare user-attachments URL on the next line and keep the links below it. -->
https://github.com/user-attachments/assets/dfec91f4-de05-4592-aaec-3662ce674c4a

<p align="center"><a href="docs/demo/README.md">how it was made</a> · seeded demo data only · the film and screenshots show the <a href="#how-it-works">legacy pipeline</a></p>

<!-- SLOT:HERO (T-0480): one big screenshot. Swap the two paths (light in img src, dark in source srcset) and the alt text. -->
<p align="center">
  <a href="docs/images/home-light.png"><picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/home-dark.png">
    <img src="docs/images/home-light.png" width="860" alt="The overview page of the web UI: live agents, open PRs, goals, items waiting on the owner and usage">
  </picture></a>
</p>

## Where you run and watch it

| Profile | Supervision | Backup | Notes |
|---|---|---|---|
| Laptop | a launchd agent or a terminal running `hivemill daemon` | built-in snapshots, optionally copied to an external disk | runs pause while the laptop sleeps and resume on wake |
| Homelab | a systemd user unit with lingering and a health timer | snapshots to a network share, or Litestream to S3-compatible storage or sftp | an always-on box; you can close your laptop |
| Company | systemd or your service manager on a server | built-in snapshots today | hosted Postgres and workers that pull work are planned, not built |

Sessions run in [herdr-core](https://herdr.dev) (`hc`) terminals that keep running after you log out. A reboot or a lost session is repaired on the next pass. You watch the runner from the terminal: `hivemill run status`, `hivemill report`, `hivemill ask list` and the morning digest (`hivemill digest`). The web UI and the Herdr desktop dashboard show the legacy pipeline, not runner state (see [The web UI](#the-web-ui)).

## What you get

You write a task with acceptance criteria. Each criterion names its proof. Hivemill starts one Claude Code session for the task, checks the work with code before the session may stop, asks a fresh read-only judge whether the diff does what was asked and nothing else, and merges mechanically when every check passes.

There are three AI roles. A deterministic Go runner, `hivemill`, does everything else.

| Role | What it does |
|---|---|
| **Planner** | One long-running session. It keeps each project's queue of ready tasks full, splits tasks that are too big, turns failures into new tasks, and asks you when it needs a decision. |
| **Task session** | One Claude Code session per task. It implements the task, runs the affected tests, runs `/code-review`, fixes the findings and opens the PR. |
| **Judge** | A fresh, read-only session that never wrote the code. It lists every behaviour change in the diff and maps each one to a criterion. It answers MERGE, REJECT or HOLD. |

The runner does the rest, with no model in the loop: the spec gate, the Stop-hook gate that re-runs the proofs, CI rounds, the mechanical merge, budgets and usage caps, the daemon with reconcile and backups, the owner question queue and the morning digest. Each is listed under [Features](#features).

## One change, five steps

1. **You write the spec.** Each acceptance criterion names its proof: `test:`, `cmd:`, `flow:` or `manual:`. The spec gate refuses a task with a criterion that names none. The planner can write and split tasks for you.
2. **One session builds it.** The task session implements the change in its own clone, runs the affected tests, runs `/code-review`, fixes the findings and opens the PR.
3. **Code checks the work.** Before the session may stop, the Stop-hook gate checks the tree, the PR body, the findings and the evidence, and re-runs every `test:` and `cmd:` proof itself. Red CI goes back to the same session.
4. **A fresh judge reads it.** It maps every behaviour change in the diff to a criterion. MERGE, REJECT (back to the same session, two rounds at most) or HOLD (parked for you). A plausibly fine unasked change merges and is listed for you afterwards (a PR comment and the digest); an unasked change in a risk-tier path, or one the judge cannot call safe or unsafe, is a HOLD.
5. **Code merges it.** On MERGE the runner checks the exact head, green checks, the risk tier, main's state and authorship, then merges. A T3 diff waits for you.

## Quickstart

Needs: Linux or macOS, Go 1.27 to build, git, a logged-in Claude Code, a logged-in `gh`, and herdr-core (`hc`), which hosts the sessions. The home is any empty directory; it needs no checkout of this repository. Python 3 is needed only for Python unittest proofs.

```
git clone https://github.com/volekerb/hivemill && cd hivemill/go
go build -o ~/.local/bin/hivemill ./cmd/hivemill
hivemill init --home ~/hivemill-home --noreply-email YOU@users.noreply.github.com
export FACTORY_HOME=~/hivemill-home
hivemill project add app --repo OWNER/NAME --path ~/src/app --gate 'make test'
```

To run unattended, start `hivemill daemon` under systemd or launchd ([steps](docs/option-b-runner.md#supervision)), turn on the planner with `hivemill planner start`, and let `hivemill config projects app` pick ready tasks. The plugin installer (`/hivemill:setup`) installs the legacy pipeline, not the runner.

## A task's life in commands

```
hivemill goal new --project app --title 'Export filtered orders as CSV'
hivemill task add --goal G-001 --title 'CSV export' --spec-file spec.md --acceptance-file acc.md
hivemill task lint T-0001      # the spec gate
hivemill run T-0001            # start the task, or advance it
hivemill run status            # one line per run
hivemill judge packet T-0001   # what the judge reads
hivemill merge T-0001 --dry-run
hivemill report                # cost, rounds and verdicts per task
```

Acceptance criteria with proofs look like this. A `test:` proof with a space is a shell command that must exit 0; without one it is a Python unittest. A `cmd:` expectation is an exit code, a number, `empty` or text the output must contain:

```
1. one header row and one row per order - cmd:./app export --format csv --fixture tests/orders.json | wc -l => 4
2. an account sees only its own orders - test:pnpm --filter app test
3. only the export code changes - cmd:git diff --name-only origin/main...HEAD | grep -vE '^(app/export/|tests/)' => empty
```

## How it works

```mermaid
flowchart LR
    owner([owner]) <-->|"asks and answers"| planner
    planner -->|"ready tasks"| specgate["spec gate"]
    specgate --> task["task session: build, test, /code-review, PR"]
    task --> stopgate["Stop-hook gate: re-runs proofs"]
    stopgate -->|"blocked"| task
    stopgate --> ci["CI"]
    ci -->|"red"| task
    ci -->|"green"| judge{"fresh judge"}
    judge -->|"REJECT"| task
    judge -->|"HOLD"| owner
    judge -->|"MERGE"| merge["mechanical merge checks"]
    merge -->|"T3"| owner
    merge --> main["merged to main"]
```

**Why the judge matters.** The judge does not only check that the asked-for change is there. It must also list every behaviour change in the diff (failure paths, defaults, limits, timers, shared functions) and quote the criterion that asks for each one. A change with no criterion turns a MERGE into a REJECT, unless the judge marks it plausibly fine and says why: then it merges and is listed for you. In a risk-tier path, or where the judge cannot tell safe from unsafe, it is a HOLD for you. The judge packet also flags files changed outside the task's declared scope. This rule exists because the first version missed things: in the second pilot the judge passed three side effects that no criterion asked for. The fix shipped in [#904](https://github.com/volekerb/hivemill/pull/904) ([ADR 0009](docs/adr/0009-option-b-runner.md#pilot-results)).

**Model choice comes from files, not words.** Sessions run Sonnet 5.5 at medium effort. A task whose declared files, or for the judge whose changed files, match a sensitive path runs Opus 5.5, as does an explicit T3 task.

**The legacy pipeline.** Before the runner, Hivemill was a chain of chat agents: a boss, a director, team leads, pm, coder, reviewer, QA and a judge, run by the Python `factory` CLI and a tick. The runner replaced it ([ADR 0009](docs/adr/0009-option-b-runner.md)). The legacy pipeline is paused, kept as the rollback, and will be removed in its own PR. Its pages are kept and marked legacy in [docs/README.md](docs/README.md). Teams are now projects (`hivemill project add`). Research and design as task kinds are planned.

Details: [docs/option-b-runner.md](docs/option-b-runner.md), [docs/hivemill-planner.md](docs/hivemill-planner.md).

### What the application is made of

Python 3.11+ and the standard library only: nothing to `pip install`. Go is used only for optional ports (the worker guard, the CLI). Linux only (on Windows, inside WSL2).

| Part | Where | What it does |
|---|---|---|
| `factory` CLI | `bin/factory` (a stub) and `bin/factory_cli.py` | Every command: goals, tasks, messages, verdicts, spawn, judge, config, export, `serve`. Agents and the owner work only through it ([cli-layout](docs/cli-layout.md)). |
| State | `$FACTORY_HOME/db/factory.db` (default `~/factory`) | One SQLite file: goals, plans, tasks, agents, messages, verdicts and an append-only event log. Only `factory init` creates it; the path is resolved in `web/dbpath.py` ([db-layout](docs/db-layout.md)). |
| Heartbeat | `systemd/factory-tick.timer` → `factory tick` | Every minute: reap ended agents, spawn behind the resource gate, nudge idle ones, export state ([spawn-queue](docs/spawn-queue.md)). |
| Roles | `roles/<role>.md`, `roles/settings/`, `roles/plugins/`, `roles/hooks/` | The prompt, permissions, skills and the PreToolUse worker guard of each role ([worker-guard](docs/worker-guard.md)). |
| Agent panes | herdr / herdr-core (`hc`) | One terminal pane per agent, a Claude Code or Cursor Agent session ([terminal-backends](docs/terminal-backends.md)). |
| Sandboxing and scouting | `scout/` | Orgs and runtimes, the optional worker sandbox, per-role GitHub tokens, the skill scout ([runtimes](docs/runtimes.md), [worker-sandbox](docs/worker-sandbox.md)). |
| Web UI | `web/` | The dashboard served by `factory serve`, described under [The web UI](#the-web-ui). |
| CI tooling | `ci/` | Test selection, sharding, the test-count gate, guard corpus and the public-text scanners ([tests-and-ci](docs/tests-and-ci.md)). |
| Installer plugin | `plugins/hivemill/` | The Claude Code plugin behind `/hivemill:setup` ([SETUP](docs/SETUP.md)). |

## Features

| Feature | What it does | Docs |
|---|---|---|
| **Gate the work** | | |
| Spec gate | Every criterion names its proof before dispatch (`hivemill task lint`) | [runner](docs/option-b-runner.md#flow) |
| Stop-hook gate | Checks tree, PR body, findings and evidence; re-runs every `test:` and `cmd:` proof | [runner](docs/option-b-runner.md#flow) |
| Judge | Fresh and read-only; maps every behaviour change to a criterion; MERGE, REJECT or HOLD | [runner](docs/option-b-runner.md#flow) |
| Mechanical merge | Judge MERGE on the exact head, green checks, tier T2 or lower, main green, noreply, public text | [runner](docs/option-b-runner.md#flow) |
| **Control cost** | | |
| Budgets | A cap per task, optional caps per project per day and per week | [config keys](docs/option-b-runner.md#config-keys) |
| Usage caps | Holds new runs near the Claude plan's 5-hour and 7-day limits or when memory is low | [config keys](docs/option-b-runner.md#config-keys) |
| Report | Cost per merged PR, hours to merge, rounds, verdicts and proofs per task | [report](docs/option-b-runner.md#event-log-and-report) |
| **Run unattended** | | |
| Daemon | One pass a minute under systemd or launchd, with a health check and alerts | [supervision](docs/option-b-runner.md#supervision) |
| Reconcile | Resumes lost sessions, recreates clones, notices PRs merged by hand | [reconcile](docs/option-b-runner.md#reconcile-and-resume) |
| Backup | SQLite snapshots, file copies or Litestream replication | [backup](docs/option-b-runner.md#backup) |
| **Work with you** | | |
| Planner | Keeps ready queues full, splits tasks, files questions | [planner](docs/hivemill-planner.md) |
| Owner queue | Questions wait in one queue and never block other work (`hivemill ask`) | [owner queue](docs/hivemill-planner.md#owner-queue) |
| Morning digest | Merges, cost, failures, holds and open questions for one day | [digest](docs/hivemill-planner.md#morning-digest) |

Each feature has its own file under docs/ (all pages: [docs/README.md](docs/README.md)).

<p align="right"><a href="#readme-top">back to top</a></p>

## How it compares

| | One Claude Code session | A chain of chat agents | Hivemill runner |
|---|---|---|---|
| Definition of done | The agent says so | Reviewer and QA verdicts | Every `test:` and `cmd:` proof re-run by code, then a judge |
| Unasked changes | Unchecked | Up to the reviewer | Every behaviour change mapped to a criterion; plausibly fine ones merge and are listed, others REJECT or HOLD |
| Merge | You merge by hand | An agent merges | Deterministic checks, then `--match-head-commit` |
| Cost control | None | Agent caps | A budget per task, per project per day and per week, and plan usage caps |
| Sessions per task | 1 | 4–6 | 2 (task and judge) |
| Recovery after a reboot | Start over | Restart the agents | Reconcile resumes the session |

Pilot numbers, against Hivemill's own legacy chain. These are small pilots on Hivemill's own backlog, not a benchmark. Cost is estimated from session transcripts at API list prices, not from invoices.

| | runner | legacy chain |
|---|---|---|
| Cost per merged PR | $1.33 (pilot 1, 4 of 5 merged) and $4.64 (pilot 2, 3 of 6 merged) | $3.56–14 |
| Median time to merge | 0.39 h | 3.4 h |
| PRs needing 2+ rounds | 22% | 50% |

The pilots were 11 tasks. The median and the rounds share cover all 13 runner tasks to date (9 merged), as `hivemill report` printed them on 2026-11-25. `hivemill report` prints the same figures for your own runs.

Works with: Claude Code, `gh`, [herdr-core](https://herdr.dev), systemd or launchd, and the [Moshi](#use-it-from-your-phone) phone app.

## The web UI

The read-only web UI (`factory serve`, [docs/web-ui.md](docs/web-ui.md)) belongs to the legacy pipeline. It reads the legacy tables, so it does not show runner state; use `hivemill report` and `hivemill digest` for that. The screenshots come from fictional demo data only; click one for the full-size light image.

<!-- SLOT:GALLERY (T-0480): six page shots in a 3x2 table; swap paths and alt text only. -->
<table>
  <tr>
    <td align="center" width="33%">
      <a href="docs/images/home-light.png"><picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/home-dark.png">
        <img src="docs/images/home-light.png" width="280" alt="The overview page: a needs-you list, system gauges, goals with progress, live agents, shipped changes and quality">
      </picture></a><br>
      <sub><a href="docs/web-ui.md">Overview</a>: agents, PRs, goals and usage</sub>
    </td>
    <td align="center" width="33%">
      <a href="docs/images/goals-light.png"><picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/goals-dark.png">
        <img src="docs/images/goals-light.png" width="280" alt="The goals page: goals grouped by status with progress bars and priority">
      </picture></a><br>
      <sub><a href="docs/web-ui.md">Goals</a>: status and priority</sub>
    </td>
    <td align="center" width="33%">
      <a href="docs/images/tasks-light.png"><picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/tasks-dark.png">
        <img src="docs/images/tasks-light.png" width="280" alt="The tasks page: tasks grouped by status with goal, assignee, PR and CI state">
      </picture></a><br>
      <sub><a href="docs/web-ui.md">Tasks</a>: status, assignee and PR</sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="33%">
      <a href="docs/images/agents-light.png"><picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/agents-dark.png">
        <img src="docs/images/agents-light.png" width="280" alt="The agents page: live Claude and Cursor agents by role and team with model and uptime">
      </picture></a><br>
      <sub><a href="docs/web-ui.md">Agents</a>: live agents by role and team</sub>
    </td>
    <td align="center" width="33%">
      <a href="docs/images/throughput-light.png"><picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/throughput-dark.png">
        <img src="docs/images/throughput-light.png" width="280" alt="The throughput page: merges per day and spawn-to-merge times as charts">
      </picture></a><br>
      <sub><a href="docs/web-ui.md">Throughput</a>: merged changes over time</sub>
    </td>
    <td align="center" width="33%">
      <a href="docs/images/quality-light.png"><picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/quality-dark.png">
        <img src="docs/images/quality-light.png" width="280" alt="The quality page: merge, rejection, retry and CI pass-rate cards with per-team scores">
      </picture></a><br>
      <sub><a href="docs/web-ui.md">Quality</a>: rejections and retries per team</sub>
    </td>
  </tr>
  <tr>
    <td align="center" width="33%">
      <a href="docs/images/goal-light.png"><picture>
        <source media="(prefers-color-scheme: dark)" srcset="docs/images/goal-dark.png">
        <img src="docs/images/goal-light.png" width="280" alt="The goal detail page: a goal's intent, plan, teams, tasks and progress">
      </picture></a><br>
      <sub><a href="docs/web-ui.md">Goal detail</a>: intent, plan, teams and tasks</sub>
    </td>
  </tr>
</table>

### How the web UI works (back end)

The dashboard is a small server in `web/`, built on Python's `http.server` with no framework, no Node at run time and no outside requests. It reads the factory DB and the Claude Code session logs and renders HTML on the server.

```mermaid
flowchart LR
    browser([browser]) -->|"GET page / api JSON"| server["web/server.py<br>Host allowlist, 8 requests at a time, CSP"]
    server --> views["web/views/*.py<br>data() then render()"]
    views --> queries["web/queries.py, execstate.py, flow.py<br>pure read-only queries"]
    queries --> db[("factory.db<br>opened mode=ro, query_only")]
    views --> tokens["web/tokens.py<br>Claude session logs → tokens and cost"]
    browser -->|"POST owner form (loopback only)"| server
    server -->|"runs"| cli["bin/factory config / halt / start / goal pause|resume|stop / project update"]
    cli --> db
```

- **One request.** `web/server.py` checks the method and the `Host` header, takes one of 8 request slots (503 when busy), then looks the path up in the route table of `web/views/__init__.py`. Each page is a module with `data(ctx, **params)`, which returns a plain dict, and `render(ctx, data)`, which returns HTML through the helpers in `web/html.py` and `web/components.py`. The view gets a fresh read-only DB connection for that request; nothing is cached across requests.
- **Read-only data access.** `web/db.py` opens the DB with `mode=ro` and `PRAGMA query_only`, and never imports the CLI (whose DB open migrates). `web/queries.py` holds pure query functions that return JSON-ready dicts. They never select message bodies, plan bodies, task specs or spawn arguments; instruction text appears only when the owner sets `serve_show_text=1` and the server is bound to loopback.
- **Derived states.** `web/execstate.py` works out the one state each goal and task shows (Running, Waiting, Paused, Stopping, Stopped, Blocked, Done) from the agents, holds and halts in the DB ([web-ui: execution states](docs/web-ui.md#execution-states-hm-47)).
- **Cost and tokens.** `web/tokens.py` indexes the Claude Code session logs, also those of sandboxed workers, and attributes each session to an agent, task and goal. `web/prices.py` turns tokens into an estimate at list prices. Cursor Agent writes no usage counts, so Cursor-org work shows sessions and agent-hours only.
- **JSON API.** `/api/<page>.json` returns the same dict a page renders, `/api/flow/goal/<id>.json` and `/api/flow/task/<id>.json` feed the flow debugger, and `/healthz` answers `ok`.
- **Flow debugger.** The Flow section of the goal and task pages is a React app (TypeScript, Vite, React Flow) in `web/flowapp/`. Its build is committed under `web/static/flow/`, so the server, tests and CI need no Node; a manifest hash makes a test fail when the build is stale ([flow-debugger](docs/flow-debugger.md)). Every other page works without JavaScript.
- **Owner controls, on loopback only.** The UI answers GET and HEAD, plus five POST paths: `/settings` and `/settings/gate` (curated settings and a project's merge gate), `/halt` and `/start` (urgent stop and start again), and `/goal-control` (pause, resume or stop a goal). Each is refused unless the server is bound to a loopback address, the `Origin` is the server's own, and the form carries the token issued at start. The server never writes itself: it runs the matching `bin/factory` command, which validates the input, checks the role and logs an event.
- **Self-reload.** About once a minute the server compares its code (`web/`, `scout/`, `bin/factory`) with what it started with. When the new code imports cleanly, it finishes the open requests and re-executes itself on the same port. When the new code fails to import, the old code keeps serving and the journal logs an error.

Pages and their routes:

| Route | Page |
|---|---|
| `/` | Overview: what needs you, system gauges, open goals, running agents, shipped work, quality |
| `/goals`, `/goal/<id>` | Goals by status; one goal with its state, criteria, tasks, flow, cost and time |
| `/tasks`, `/task/<id>` | Tasks with PR and CI state; one task with its stage flow, verdicts, rework and cost per agent |
| `/agents` | Running, queued and ended agents by org, team, role and runtime |
| `/resources` | The spawn gate, capacity gauges and the checks behind them |
| `/throughput`, `/quality` | Merges over time and where the time goes; rejections, retries and CI pass rate |
| `/changelog`, `/tokens` | Merged work; token use and estimated cost by goal, task, agent, model and org |
| `/settings`, `/halt`, `/goal-control` | Owner controls (forms only on a loopback bind) |

Run it: `factory serve` listens on one private LAN address, port 8765 by default (`serve_bind`, `serve_port`, `serve_hostnames`), and refuses wildcard and public addresses. To start it at boot, run `systemd/install.sh --with-serve`, which installs a `factory-serve` unit with tight memory, CPU and filesystem limits. For a local check, run `factory serve --bind 127.0.0.1 --port <port>`. `python3 ci/visual_qa.py` captures every page in both themes and two sizes and checks overflow, contrast and render time. Full reference: [docs/web-ui.md](docs/web-ui.md).

## Herdr desktop dashboard

The Herdr desktop dashboard ([docs/herdr-app-dashboard.md](docs/herdr-app-dashboard.md)) shows every factory you run in one tab and in the status bar: what waits for you, the factories as one table, and every machine's resources. It reads each runner's `hivemill obs` API.


## Status and limits

- An agent is a Claude Code or a Cursor Agent session, depending on its org, so it uses your Claude or Cursor usage. Claude is the default.
- The `hc` (herdr-core) terminal backend is the default (`terminal_backend = auto` prefers `hc`); the classic herdr terminal UI is still supported as an opt-in (`terminal_backend = herdr`) ([docs/terminal-backends.md](docs/terminal-backends.md)).
- It is built for a single box, not a cluster. State is one SQLite file.
- Agent isolation is a tripwire, not a sandbox. Hooks and permission settings stop honest mistakes and make bypasses visible; they do not contain a determined adversary. Read [SECURITY.md](SECURITY.md) for the threat model and the known limits before you point it at anything you cannot afford to lose.
- The worker sandbox is opt-in (`sandbox_roles`, off by default) and a tripwire, not a boundary: it has no egress filter ([docs/worker-sandbox.md](docs/worker-sandbox.md)).
- The web UI has no authentication; bind it to an address you trust. It is read-only on a LAN bind; its owner controls (settings, urgent stop, goal pause/resume/stop) work only on a loopback bind.

Not affiliated with Anthropic. Claude and Claude Code are products of Anthropic.

## Use it from your phone

Install [Moshi](https://getmoshi.app) on your phone and connect to your box over SSH. Run `hivemill run status` or `hivemill ask list` there, and answer a question with `hivemill ask answer`. Moshi is a third-party app, not part of Hivemill.

<p align="right"><a href="#readme-top">back to top</a></p>

## Resources

- [docs/option-b-runner.md](docs/option-b-runner.md): the runner in full: flow, gate, judge, merge, config keys, daemon, backup and deployment profiles.
- [docs/hivemill-planner.md](docs/hivemill-planner.md): the planner, the owner queue, alerts and the morning digest.
- [docs/adr/0009-option-b-runner.md](docs/adr/0009-option-b-runner.md): the decision record and the pilot results.
- [docs/README.md](docs/README.md): index of every docs page.
- [CHANGELOG.md](CHANGELOG.md), [SECURITY.md](SECURITY.md), [THIRD_PARTY.md](THIRD_PARTY.md), [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) first. A feature PR adds or edits its docs/<feature>.md page and does not edit this README. Report vulnerabilities as described in [SECURITY.md](SECURITY.md).

## License

[MIT](LICENSE). Third-party notices: [THIRD_PARTY.md](THIRD_PARTY.md).

<p align="right"><a href="#readme-top">back to top</a></p>
