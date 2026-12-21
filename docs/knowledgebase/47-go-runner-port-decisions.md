# 47. Port of the fork to upstream's Go runner: decisions (2026-12-21)

Upstream v0.6.0 is Go only, so a merge of upstream into this fork's Python line is not possible. The fork's features are ported onto upstream's Go runner instead. `main` stays on the Python line until the port is accepted; the work happens on branch `port/go-runner`. Tracking story: HM-85. Plan per area: stories HM-89 (A), HM-93 (F), HM-104 (H), HM-108 (G), HM-111 (B), HM-115 (J), HM-121 (C), HM-122 (D), HM-123 (E), HM-134 and HM-144 (I).

## Owner decisions

| Id | Decision |
|---|---|
| Scope | Every fork feature is ported, no exceptions, UI concepts included: sidebar, flow diagram, metrics, Taskosaur integration, Settings changes. |
| D1 | Fork code lives in its own files. Upstream files are touched only through one-line seams, each listed in `docs/fork-seams.md` and pinned by a test. Upstream is merged into the port branch weekly. |
| D2, D3, G1 | The console uses JavaScript and React: one full React app on JSON from the back end. Upstream's no-script rule is not kept. React screens are kept up to date with upstream's pages. |
| D4 | The story-run engine stays its own Go binary with its own `workflow.db`. |
| D5 | Workspace reuse through a pool, on clones, opt-in. |
| D6 | Fork commands for halt and start of the factory and for pause, resume and stop of a goal. |
| D7 | Fork Settings rows are saved under upstream's sign-in, with a fork allowlist. |
| D8 | Tests are ported to Go with each feature and tracked in a table. |
| D9 | One story per area, order A, F, H, G, J, B, I, C, D, E; tasks are written so one agent can work them in sequence without asking the owner. |
| D10 | Built Python-line tasks in review were closed. Open ones are rebuilt on the new line now, not parked. |
| D11 | The live factory stays on the Python line until the port is accepted. |
| F1 | Seven old Automation switches are not rebuilt; read-only rows explain what replaced each. |
| F2 | The session's own code-review step is optional: one factory-wide setting, default off. The judge and the optional outside review stay. |
| F3 | Goal pause and stop end running sessions through the runner's own stop; branch and pull request are kept. Resume re-queues without counting a retry. Stop then cancels the goal. |
| F4 | Halt drains and stops every run, the planner and the boss. Start restores. |
| F5 | Hand merges are always accepted, as upstream does. The fork adds an amber mark and a verification that warns. No switch. |
| F6 | In local CI mode nothing waits for a pending GitHub run on the base branch. A red run still holds. |
| F7 | The judge writes reject reasons as a rework brief, through a fork addition to the judge prompt. |
| F8 | Boss features map onto upstream's boss; what upstream already does is not rebuilt. |
| F9 | Tokens and cost per step are computed from session transcripts, as fork code. |
| F10 | Post-init is a code step after the clone, with the file list in a fork setting. |
| H1 | UI components and styles are copied from Taskosaur, not rebuilt. Copied files are listed in `THIRD_PARTY.md`. |
| Diagrams | The workflow diagram pages stay, with different types of workflows. |

## Answered on 2026-12-21

| Id | Question | Decision |
|---|---|---|
| I1 | May the console's policy allow inline styles, scripts kept strict? | Yes |
| J1 | Copy Taskosaur's licence text with a placeholder address instead of only naming it? | Yes |
| K1 | A higher default budget for story runs? | No, raised per run |
| K2 | Refuse sensitive-file changes in the engine's local and none modes? | Yes |
| K3 | Accept that stories landed without a pull request are not in the Changelog? | Yes, for now |
| K4 | Reviewer verdict read from its session instead of a command? | Yes |

## Planner choices, not owner decisions

Each story's first planner comment lists them. The main ones:

- The Python workflow diagram (director, lead, pm, QA) is not carried, since those roles do not exist on the Go runner. A diagram of the Go runner's own stages replaces it.
- The engine drives the builder and the per-child reviewers itself and hands the pull request to the runner's gate, judge and merge in GitHub mode. This design is a proposal until the first engine task has tested its assumptions.
- Settings screens fetch their JSON from the page's own `/settings` address, because upstream's sign-in cookie covers only that path.

## Price limits (grilling HM-3, 2026-12-21)

| Point | Owner's decision |
|---|---|
| Source of the estimate | The Taskosaur task: size XS to XL, complexity 1 to 5 |
| No task, no build | Work starts only from estimated Taskosaur stories and tasks; without them the boss plans first (analysis, design, decomposition, self-grilling) |
| Maximal price by size | XS 40, S 50, M 80, L 120, XL 200 USD, configurable in Settings |
| Unit | The story as a whole by the story's size; no story: per task |
| Rounds | At most 4; then held and asked |
| Same finding twice | Question to the boss before a third round |
| Price written back | Tokens and USD to the Taskosaur task; new token field in Taskosaur and Taskosaur Desktop |
| Complexity | Picks the workflow, not the ceiling |

Ceiling reached (M3): the run is held and the owner asked, not failed. Owner: yes.
Build tasks: HM-148, HM-147, HM-149, HM-150, HM-151 under HM-2; TSK-689 and TDK-910 for Taskosaur.
