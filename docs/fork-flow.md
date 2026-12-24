# Flow diagram on the Go runner

The flow diagram shows one task's way through the factory: boxes for the steps, arrows between them with how often
the task went forward and back, a timeline with one lane per box, and every event with its time. On `main` it is
`web/flow.py` and `web/flowdefs.py`; on the Go runner the data comes from `go/internal/hm/fork_flow.go` and the
definitions from `fork_flowdefs.go` (HM-116, story HM-115). Tests: `fork_flow_test.go`.

## Opening it

The flow sits on the page it belongs to, as in main's console (`flow_mount`, HM-162): a section **Flow** right under the head of the **goal page** and of the **task page** (both its History and Investigate views), at the full width of the content, before every other card. It holds the whole flow app: the summary bar, the diagram, the timeline and the inspector. It loads as its own chunk (`flow.js`), with a skeleton while it loads and the app's own error and empty states (`FlowSection` in `web/app/src/screens/flow/FlowPage.tsx`).

- Selecting anything writes `sel=` (and the timeline's `tab=` and `lens=`) into the goal's or task's address with `replaceState`, so a link can be shared. The shell reads the page without those keys (`pageHref`), so a selection never reloads the page, and a re-render of the page keeps the flow mounted with its selection, zoom and open disclosures. Opening an address with `sel=` restores the selection and scrolls to the section.
- **Session page**: a "Flow" link opens its task page with the session's first event selected (`sel=`), once the payload has loaded; before that it opens the task page with nothing selected.
- The old address `/fork/flow?k={machine}/{task}` or `?g={goal}` (HM-119) still works: it opens the task or goal page in place with the same query, so a saved link keeps its `sel=`. An unknown task or goal ends on that page's own not-found state.
- No sidebar entry: a flow belongs to a task or a goal.

The flow app: the summary bar (elapsed, agent time, rejections, tokens and cost, findings as chips), the diagram (boxes with work time and cost, arrows with the wait; thicker and red when slower), the timeline (one lane per box, Lanes or Sequence), and the inspector at the right (whatever is selected: a box, an arrow, an event). Selecting anything marks it in every view.

## Workflow types

A definition (`ForkFlowDef`) has the fields of main's `Def`: `Kind`, `Nodes` (id, label, column, row, planned,
note), `Groups` (boxes that act as one step, drawn in a dashed frame), `Edges` (id, from, to, label, planned, route)
and `Lanes` (id, box, label). `forkFlowGeometry` is a port of main's `geometry()`: it places every box, frame and
arrow, and the result is sent as `layout`. A payload without `layout` draws main's hand-placed old-workflow layout
(`diagram/layout.ts`, carried back unchanged from main with its lead-to-workers bus), as on main; the Go console always
sends one.

The Go runner has one type, `runner`:

| Box | Label | What it stands for |
|---|---|---|
| `boss` | Boss | the boss session (no task events yet) |
| `planner` | Planner | the runner's dispatch |
| `session` | Session | the task's own session: building and fixing |
| `gate` | Gate | the gate's checks and review |
| `ci` | CI | the PR checks |
| `judge` | Judge | the judge sessions |
| `main` | Merged | the merge |
| `done` | Done | the task closed after the merge |
| `held` | Held | a run held for the owner |
| `wait` | Waiting | stretches in which no session of the task ran |

Arrows: dispatch (`ps`), to gate (`sg`), blocked (`gb`, back), to CI (`gc`), red (`cr`, back), to judge (`cj`),
reject (`jr`, back), merge (`jm`), close (`md`), held (`ch`).

A new type (area I adds the engine's) is registered with `ForkRegisterFlowDef(&ForkFlowDef{...})` in an `init`.

### Story-run workflows

A goal run by the story-run engine ([workflow-engine.md](workflow-engine.md)) is drawn with the engine's diagram of its
workflow and CI mode instead of the runner's (HM-145, `go/internal/hm/fork_flowdefs_engine.go` and
`fork_flow_engine.go`). Nine definitions are registered, kind `{workflow}/{ci}`: simple, medium and huge, each with
the github, local and none finish. The boxes and arrows are main's (`web/flowdefs.py` `_engine`), except the github
finish: on the Go runner the builder's pull request goes through upstream's own stages (HM-141), so it ends
Pull request → Gate → CI → Judge → Merged → Done instead of main's reviewer and QA gate.

| Box | Label | In | State from |
|---|---|---|---|
| `boss` | Boss | all | the boss's sessions |
| `engine` | Engine | all | the run's state: live while it builds or finishes, fail when failed or blocked; note "run {state}" |
| `architect` | Architect | medium, huge | planned, not built |
| `builder` | Builder | all | the story task's own session (the runner's Session); fail when a child is blocked |
| `child_review` | Reviewer | all | the child reviewers' sessions (role `story-review`); fail while a child is back with the builder; note "n of m reviewed, k fix rounds" |
| `branch_qa`, `merge_queue` | QA, Merge queue | huge | planned, not built |
| `pr`, `gate`, `ci`, `judge`, `main`, `done` | Pull request … Done | github | upstream's run, as on the runner diagram |
| `tests` | Local tests | local | live while the run is gating, fail after a `local-tests-failed` incident |
| `land` | Land on main | local, none | live while landing, done once merged; none: note "no tests" |
| `wait` | Waiting | all | gaps with no session, as on the runner diagram |

Lanes: Boss, Engine, Builder, Reviewer (child), with github also Gate, CI and Judge, and Waiting. The header gets
`workflow{kind, origin, ci, ci_text, state, story, note}` (origin `chosen` or `given`, from the engine's
`workflow-chosen` or `workflow-given` event) and the payload `children[{key, story, state, rounds}]`. Each incident
is an event keyed `W{id}` (ref table `incidents`) with an `incident{kind, cause, summary, child, round}` object, on
the Reviewer (child) lane when it names a child, else on the Engine lane; rejections, failures and escalations are
red, warnings amber.

`workflow.db` is opened read-only (`mode=ro`, `query_only`); the flow never creates or migrates it. No file, or no
run for the goal: the runner diagram. A file that cannot be read, or of another `user_version` than 3: the runner
diagram with the reason in `workflow.note`. The schema and the names both sides use live in
`go/internal/hm/fork_workflow_state.go`, because the engine imports `hm` and `hm` cannot import the engine; the
engine's own constants are defined from them.

The engine diagrams are placed like the runner's ([Runner layout](#runner-layout)), with the work row at 216 so the
labels of the arrows between the rows fit under the top row's link chips; `TestForkFlowLayoutNoOverlap` checks all
ten diagrams. React draws them from the fixtures `flow-engine-simple-github.json` and `flow-engine-huge-none.json`,
which `TestForkFlowEngineGitHubEndsWithPullRequestGateCIJudgeMerged` and `TestForkFlowEngineHugeWithCINone` write.

A pull request merged by hand on GitHub (the fork's `fork.hand_merge` step, `fork_handmerge.go`, already in the
trace through seam S77) is an amber mark on the Merged box with the note "by hand on GitHub", never a judge merge:
the `pr.merged` after it draws no judge → merged arrow. This holds on the runner diagram too.

Where to watch a run: the goal page. Above its Flow section a "Story run" card (`derived.story_run`, shown only for
an engine run) gives the story's key chip, the workflow, the CI mode in words, the run state, "n of m children
reviewed" and the open incidents (those after the owner's last `hivemill-workflow resume`), with a link down to the
flow. Under the diagram the children list has a Taskosaur chip per child (`workflow.tsr_web_url`, the `tsr_web_url`
setting). The run's incidents are folded once, on its story task, and keep their `W{id}` keys in the goal scope. State
words and incident kinds have readable labels in `web/app/src/flow/storyRun.ts`; an unknown value shows as
"Incident ({kind})" or "state ({value})".

### Runner layout

The runner has its own placement (`fork_flow_layout.go`, HM-161), as main had a fixed one for the old workflow. Boxes are
main's size (140 by 64), with main's column pitch (208) and main's old-workflow row heights (16 and 176).

- Row 0, the side row: Boss (column 0), Planner (1), Held (3, straight above CI), Waiting (4). Row 1, the main line:
  Session (1), Gate (2), CI (3), Judge (4), Merged (5), Done (6).
- Under every box a band is kept free for at most 3 link chips (each at most 104 px wide). A box with more links shows
  two chips, then the third beside a "+N" chip that selects the box; the inspector lists all of them.
- Dispatch runs straight down from Planner into Session, and held runs straight up from CI into Held. Both, like the
  back arrows, leave their box 30 px from its right edge, clear of the chip band and of the finding badge.
- The three back arrows each have their own lane under the work row's chip band, 28 px apart, nearest first: blocked
  (from Gate), red (from CI), reject (from Judge). Each rises in its own vertical left of Session (14 px apart) and
  enters Session's left side at its own height; none enters from below. Their labels sit on their lanes, each at a
  different x.
- A forward arrow's label sits above the row, starting just past the source box's finding badge.
- The legend keeps main's place at the top right, right of Waiting.

`TestForkFlowLayoutNoOverlap` holds every registered kind to these rules. Boxes, chip bands, finding badges, arrow
labels (sized for the longest duration, "12h 30m") and the legend must not overlap one another. No arrow may cross a
box other than its ends, a chip band, a badge, the legend, or another arrow's label.

### Tokens

The flow app keeps main's token names, but since HM-172 their values come from the console's theme
(`web/app/src/styles/common/theme.css`), so the flow screens follow Light, Dark and Gray and their contrast. The one
`.root` block of `web/app/src/flow/App.module.css` defines no colour of its own:

| Flow token | Console token |
|---|---|
| `--text-1` | `--foreground` (white in Dark and Gray) |
| `--text-2`, `--text-3`, `--neutral-fg`, `--neutral-solid` | `--muted-foreground` (light gray in Dark and Gray) |
| `--surface-0` | `--background` |
| `--surface-1` | `--card` |
| `--surface-2`, `--fill`, `--neutral-bg` | `--muted` |
| `--hairline`, `--border` | `--border` (22% white in Dark and Gray) |
| `--accent`, `--accent-solid`, `--info-fg`, `--info-solid` | `--info` |
| `--success-*`, `--warning-*` | `--success`, `--warning` |
| `--danger-*` | `--destructive` |
| `--*-bg` | the meaning colour 18% into `--background` |
| `--flow-line`, `--flow-text` | `--foreground` |
| `--flow-text-2` | `--muted-foreground` |
| `--flow-selected` | `#87ceeb` (sky blue) in every theme |

The fonts (Inter, JetBrains Mono), the radii (6, 10, 14 px), main's body font (400 14px/20px) and the shadows `--e1`
and `--e2` stay main's. `web/app/src/__tests__/readable.test.ts` checks that the text tokens are mapped and that the
Dark and Gray text has 12:1 (main) and 7:1 (secondary) contrast on the page, card and muted surfaces.

## The payload

`GET /api/fork/v1/flow/task?k={machine}/{task}` answers the JSON of the flow app's `types.ts` `FlowData`. It is
built from upstream's trace of the task (`traceV1`, with its prompt redaction) and its stage machine (`stageAfter`,
`stageSpans`); the event file is not read a second way.

| Upstream record | Payload |
|---|---|
| `task.dispatched` | event on dispatch, Planner done |
| `prompt.sent` | an instruction event; its text (`body_html`) from the saved prompt file, after redaction |
| `session.started` of the judge | event on to judge |
| `gate.blocked` | event back on blocked, severity bad; a new span in the Session lane |
| `gate.passed` | event on to CI |
| `ci.red` | event back on red, severity bad |
| `judge.verdict` REJECT | event back on reject; MERGE: Judge done |
| `run.held` | event on held, severity warn; Held is `fail` while the run is held |
| `pr.merged` | event on merge; Merged done, Done done once the task ended |
| sessions | agents of their box (task: Session, judge: Judge, review: Gate) with `work_s` |

Box states use main's words: `done`, `live`, `fail`, `idle`, `pending`. A running session makes its box `live`.

`show_text` is false and no event has a body while the owner terms file is configured but cannot be read.

A task of another factory answers 404: its prompts and records are on that machine.

## Numbers and findings

Code: `go/internal/hm/fork_flow_metrics.go`; tests: `fork_flow_metrics_test.go` (HM-117).

| Number | Inputs | Formula |
|---|---|---|
| `edges[].waits` on dispatch (`ps`) | `task.dispatched`, the task session's `session.started` | dispatch until the first session start before the next dispatch; still none and the task open: until now (`open`). A session without a start line gives a wait of unknown length (note "no session start recorded") |
| waits on to CI (`gc`) | each `gate.passed` | until the next `ci.red`, judge session start or `pr.merged`; none yet: until now |
| waits on merge (`jm`) | each judge MERGE verdict | until `pr.merged`; none yet: until now |
| waits on held (`ch`) | each `run.held` | until `run.approved` or the end of the task; none yet: until now |
| `edges[].wait_s` | the arrow's waits | the longest known one |
| `edges[].severity` | `wait_s`, the arrow's events | main's `_wait_sev`: warn at 600 s (`FlowWaitWarnS`), bad at 3600 s (`FlowWaitBadS`), and the worst event that is not a plain status |
| `edges[].pending` | | the arrow was not taken yet, or one of its waits is still open |
| `totals.agent_s` | sessions with a `session.started` line | the sum of their times; null when no session has a known time (unknown is not zero) |
| `totals.rejections` | `gate.blocked`, judge REJECT verdicts | the count |
| `events[].rejection` | the same steps (`fork_flow_reject.go`, HM-21) | why it rejected: `source` (gate or judge), `cause` (the gate's problems or the judge's reasons, the detail of the trace line; null when none), `task_id`, `task_title`, `pr_url` (GitHub PR addresses only), `round` of `rounds` among the task's rejections, `rework_start_s` (to the next prompt sent to the task's session), `resolved_by` (the first later gate pass or judge MERGE); null on every other event. The events record no head commit, so there is none. The Rejections dialog shows these facts under "Why it was rejected" whether or not the text is allowed; the full prompt text still needs the text switch. |
| `events[].detail` | every other verdict, failure or warning step (HM-29) | `cause` (the step's full detail; the title is clipped), `pr_url`, `next` (the id of the task's next step). The Lanes popover and the inspector show these facts, or a rejection's, for the event; with the text switch on, "Show the text" in the popover selects the event so the inspector shows its text. Asks and owner alerts carry no task in the event log, so they are not flow steps and get no detail. |
| `totals.messages` | `prompt.sent` | the count |
| `elapsed_s` | first and last step | until now while the task is open |
| Waiting box | every session of the scope | `work_s` all stretches without a running session, `current_s` the one going on now, note: PR checks, held for the owner, session not started, or no session running |
| Waiting lane spans | the arrows' waits (`fork_flow_waits.go`, HM-20) | `note`: every arrow whose wait was open during the gap, with its tasks (`to judge: T-1; dispatch: T-2`), else "no session running"; `links`: the PR of each task waiting past the dispatch. The wait going on now takes the Waiting box's note and links. The Waiting box's "Messages and events" button opens these waits: time range, reason, PR link, and the steps before, during and after each. |

Findings (main's `flow_findings.py`), each with `id`, `kind`, `severity`, `title`, `text`, `target` and `node`, worst
first:

- `long_wait`: the longest dispatch wait at or over 600 s; bad at 3600 s. Target: the dispatch arrow.
- `rejections`: one per box that rejected (Gate: `gate.blocked`; Judge: REJECT), bad while a task's last verdict of
  that box is a rejection and it is not merged. Target: the blocked arrow for the gate, the Judge box.
- `missing_start`: a session that has no start line. Target: the Session box.

Not ported: `unstaffed_review` (the runner's gate runs inside the runner, no reviewer or QA is staffed);
`unattributed_cost` and `goal_overhead` (cost, wave 3).

Phases: a task has Dispatch (main's Spec: the Go runner has no spec stage), Coding attempt N (the session's start and
each step sent back to it), Review and QA attempt N (each gate pass), Merge; a goal has Goal setup, one phase per task
in order of first activity, Wrap-up. Every event lands in exactly one phase; empty phases are left out.

### Ranking a run's waits (HM-46)

`hivemill flow-waits [--json] [--top N] [--min-seconds S] FILE` (or `-` for stdin) reads one saved payload of `/api/fork/v1/flow/task` or
`/api/fork/v1/flow/goal`. It adds up every arrow's `waits[].wait_s` and prints the arrows longest first. Each row shows
the seconds, the number of waits, how many are still open, and the share of the payload's `elapsed_s`. In a goal payload,
tasks run in parallel, so the shares can add up to more than 100%. A wait of unknown length is counted but adds no
seconds. The command needs no runner and no factory home:

    curl -s 'http://127.0.0.1:{port}/api/fork/v1/flow/goal?g=G-12' > g12.json && hivemill flow-waits g12.json

`--min-seconds S` leaves out arrows whose summed wait is under S seconds. `--top N` keeps only the N largest waits
after the ranking; `--min-seconds` is applied first, so `--top` counts what is left. The two flags work together and
with `--json`. `0` (the default) means no limit. A value that is not a whole number of 0 or more exits 2 with the usage
line. Example, the 5 largest waits of at least 60 seconds, as JSON:

    hivemill flow-waits --json --top 5 --min-seconds 60 g12.json

The ranking is proven only on test fixture data (`TestRankFlowWaitsSumsEachArrowLongestFirst`), and the two flags only
on fixture data too (`TestFlowWaitFilter...` in `go/internal/hm`, `TestFlowWaitsCmd...` in `go/cmd/hivemill`). No real
run has been ranked yet.

## The goal scope

`GET /api/fork/v1/flow/goal?g={goal}` folds the payloads of the goal's tasks of this factory: a box takes the folded
state (live, then fail, then done, then pending), the summed time and every agent; an arrow the summed counts and every
wait; a lane one row per task's row; events of all tasks in time order, numbered again; totals summed. The Waiting box
and lane are computed over every session of the goal. 404 for a goal with no task here, 400 without `g`.

## Tokens and cost

Code: `go/internal/hm/fork_flow_cost.go` and the reader `go/internal/kit/spend/fork_requests.go`; tests:
`fork_flow_cost_test.go`, `fork_requests_test.go` (HM-118).

- **Reader.** `spend.RequestCache.SessionRequests` walks the same files as upstream's `SessionCosts` (a session's
  transcript, its subagent and Workflow agent transcripts), parses them with upstream's `readFile` and prices each
  request with `tokens.Cost`. A test asserts that its sum equals `SessionCosts` for the same session. Each file's
  requests are cached by size and modification time, so an unchanged transcript is not parsed again (measured: a
  20 000 request, 5 MB transcript builds the task payload in about 65 ms cold and 10 ms warm).
- **Assignment rule (main's `flowcost.py`).** A request goes to the first step of its session at or after its time:
  a step is charged what its session did since its previous step, and requests before the first step go to the
  first. Requests after the session's last step are the agent's `after_last_event`; they count in the agent's,
  the box's and the total cost. A request is one line with one time, so it is never split.
- **Exact.** An event's `cost_exact` is true when every request charged to it has a price. A model without a price
  makes the step, its agent and the totals unknown (null, note "a model in this step has no price"), never 0.
- **Unknown.** A session without a transcript, or one that cannot be read, leaves its steps, agent and box without
  cost and with a note; the totals are then unknown too. The runner's own steps (dispatch, CI, merge) belong to no
  session: no cost, note "not a step of a session".
- **Totals.** `cost` and `tokens` are every session of the task; `cost_as_of` is upstream's price date.
  `unattributed_cost` is the part of sessions in a role the diagram has no box for (not task, judge or review), so
  `totals.cost` is the sum of the boxes plus `unattributed_cost`. A goal adds `overhead_cost`: this factory's sessions
  of the goal that belong to no task.
- **Findings.** `unattributed_cost` (target: the Planner box) and `goal_overhead` (goal scope only, target: the Boss
  box) warn at a share of 25 % of the total or more (`FlowCostShareWarn`).

## What the Go runner has no data for

The Go runner has no messages or verdicts
tables, so an event's `ref` is `{table: "events", rowid}` with the place of the step in the task's trace.

## Old tests and their replacements

Main's four Python test files for the flow payload, test by test, mapped by what each test checks (not by name). The
Go tests are in `go/internal/hm/fork_flow_test.go`, `fork_flow_metrics_test.go` and `fork_flow_cost_test.go`.
"partly" means the Go test checks the same rule on the runner's data but not every assertion of the old test; the
note says what is left out. Common reasons for "not ported": the Go runner has no messages or verdicts tables (its
events are the source, with ref table "events"); it has one gate box instead of separate reviewer and QA boxes; engine
workflow kinds, children, incidents and the workflow DB belong to area I, not to this story. The React tests in
`web/app/src/__tests__/flow/` draw a given payload; none of them replaces a server test below.

`tests/test_web_flow_api.py` (17 tests: 14 ported, 3 not ported)

| main test | new test | note |
|---|---|---|
| test_goal_and_task_routes_return_the_contract | TestForkFlowContract, partly | Checks every payload key and the runner workflow kind of a task; the goal route is checked for 200 in TestForkFlowGoal. Node, edge and event key lists are not compared. |
| test_unknown_id_is_404_json | TestForkFlowRoute, TestForkFlowGoal | Unknown task: 404 with a JSON content type; unknown goal: 404. |
| test_bad_scope_or_id_is_not_routed | TestForkFlowRoute, TestForkFlowGoal | A bad task key or a missing goal id gives 400 here, not 404. |
| test_wait_edges_come_from_real_timestamps | TestForkFlowWaits | Dispatch, CI and merge waits from the event times. |
| test_open_waits_count_until_now | TestForkFlowWaits | An open CI wait and a held run count until now, with their severity. |
| test_waiting_box_is_live_when_no_agent_runs_and_says_what_for | TestForkFlowHeld, partly | The Waiting box is live with the held note. PR links, the Waiting lane, current_s and work_s are not checked. |
| test_reviewer_fail_then_restart_is_one_rework_instruction | TestForkFlowMergedAfterRework, partly | On the runner a judge REJECT is the rework: one back count, bad severity; TestForkFlowTotalsAndUnknown counts it in totals.rejections. The event's is_instruction flag and its from and to boxes are not checked. |
| test_reviewer_and_qa_are_separate_nodes_and_the_rejecting_one_fails | not ported | The runner has one gate box, no separate reviewer and QA boxes. |
| test_missing_start_is_unknown_not_zero | TestForkFlowTotalsAndUnknown | A session without a start line has unknown (null) work time, not 0. |
| test_every_session_counts_from_spawn_and_end_events | TestForkFlowRunning, partly | Counts three spans on the session lane (work split by two gate blocks); span kinds and per-agent work_s are not checked. |
| test_reviewer_span_with_a_fail_verdict_is_a_fail_span | TestForkFlowFailSpan, partly | The runner has one gate box, no reviewer: the build span a gate block sends back is a fail span on the session lane, and a task never sent back has none. |
| test_event_ids_are_stable_and_unique | TestForkFlowContract, partly | The saved fixture must match the payload byte for byte, so ids stay the same between runs; uniqueness is not asserted. |
| test_event_ref_points_at_the_source_row | not ported | No messages or verdicts tables; ref is table "events" with the step's place in the trace. |
| test_text_off_never_selects_or_returns_bodies | TestForkFlowTextWithheld, partly | Text is withheld when the scrub terms file cannot be read: show_text is false and no event has a body. There is no SQL text column to watch. |
| test_text_on_loopback_returns_rendered_markdown | TestForkFlowRunning, TestForkFlowTextLoopbackOnly, partly | On a loopback bind the prompt event carries its text and show_text is true. Markdown output and escaping are not checked here. |
| test_text_on_non_loopback_bind_stays_hidden | TestForkFlowTextLoopbackOnly | Through the real handler: bound beyond loopback (or to an address that cannot be read), show_text is false and no prompt text is in the answer, whatever the redaction mode (`forkFlowShowText`). |
| test_message_key_matches_cli | not ported | No messages table, so no message keys. |

`tests/test_web_flow_cost.py` (12 tests: 10 ported, 2 not ported)

| main test | new test | note |
|---|---|---|
| test_step_usage_splits_a_session_between_its_events | TestForkFlowCostSplit | Each step gets the requests since the previous step; cost_exact is true. |
| test_usage_before_first_event_goes_to_first_event | TestForkFlowCostSplit | The request before the session's first step goes to that step. |
| test_tail_after_last_event_is_reported_as_open_remainder | TestForkFlowCostSplit | Requests after the last step are the agent's after_last_event and count in the agent's cost. |
| test_step_usage_sums_to_session_total | TestForkFlowCostSplit | Steps plus after_last_event equal the agent's cost and SessionCosts. The Go test has no subagent transcript. |
| test_two_events_inside_one_request_never_split_it | TestForkFlowCostSplit, partly | A request between two steps is charged whole to the later one and the other gets 0; the old case of two events in one request minute is not built. |
| test_unknown_session_gives_null_not_zero | TestForkFlowCostUnknown | A session without a transcript gives null cost and a note on steps, box and totals. |
| test_node_and_totals_match_task_usage | TestForkFlowCostTotals | Totals are the boxes plus the unattributed part and match SessionCosts. |
| test_fast_mode_and_model_pricing_use_prices_cost | TestForkFlowCostPricing | A fast request uses the fast price; a model without a price makes the step and total unknown. |
| test_index_not_ready_says_so | not ported | The Go reader reads the transcripts directly; there is no index to wait for. |
| test_refresh_of_unchanged_logs_reads_no_bytes | TestForkFlowCostReads | Counts transcript files parsed again (none), not bytes read. |
| test_large_log_is_bounded | not ported | Upstream's reader has no file size cap (only a per-line one) and the flow uses it as is. |
| test_payload_carries_cost_fields | TestForkFlowCostReads | totals.cost, cost_as_of, tokens and an event's tokens are in the route's JSON. |

`tests/test_web_flow_findings.py` (15 tests: 13 ported, 2 not ported)

| main test | new test | note |
|---|---|---|
| test_longest_wait_reported_above_threshold | TestForkFlowFindings | A 30 minute dispatch wait is a warning on the dispatch arrow. |
| test_short_wait_not_reported | TestForkFlowFindings | A 599 second wait gives no finding; the thresholds are in TestForkFlowWaitSeverity. |
| test_rejections_reported_with_open_count | TestForkFlowFindings | One finding per rejecting box, "all resolved" or "still open" with the task. |
| test_no_rejection_no_finding | TestForkFlowFindingsAbsent | A task never rejected has no rejections finding. |
| test_unstaffed_review_reported | not ported | The runner's gate runs inside the runner; no reviewer or QA is staffed. |
| test_review_started_promptly_not_reported | not ported | Same reason as the row above. |
| test_missing_start_event_reported | TestForkFlowTotalsAndUnknown, partly | The finding targets the session box. That the unknown wait gives no long wait finding is not asserted (only that the wait is null). |
| test_stage_with_start_not_reported | TestForkFlowFindingsAbsent | A task whose session started has no missing start finding. |
| test_unattributed_cost_reported_above_share | TestForkFlowCostFindings | 25 percent unattributed gives the finding. |
| test_small_unattributed_not_reported | TestForkFlowCostFindings, partly | Just below the share gives none; the unknown total and unknown unattributed cases are not checked. |
| test_goal_overhead_reported_above_share | TestForkFlowCostFindings | Goal scope only; the text names sessions of the goal without a task instead of HQ and lead. |
| test_findings_sorted_bad_first_then_by_size | TestForkFlowFindingsOrder | Bad before warn, then larger first, on two tasks. |
| test_phases_cover_every_event_once | TestForkFlowPhases, partly | Checks phase ids, titles in order and that each phase has events; that every event is in exactly one phase is not asserted. |
| test_phases_goal_and_task_grouping | TestForkFlowPhases | Task phases in order (dispatch, coding and review rounds, merge); goal phases one per task. |
| test_payload_has_findings_and_phases | TestForkFlowContract, partly | The payload has the findings and phases keys; the event cover check of the old test is not repeated. |

`tests/test_web_flow_workflow.py` (14 tests: 14 ported)

| main test | new test | note |
|---|---|---|
| test_a_goal_without_workflow_db_keeps_the_old_diagram_and_creates_no_file | TestForkFlowEngineNoFileIsTheRunnerDiagram | No workflow.db: the runner diagram, and the file is not created. |
| test_a_hand_merge_is_an_amber_mark_not_a_judge_merge | TestForkFlowHandMergeIsAnAmberMarkNotAJudgeMerge | The fork's hand-merge step is an amber mark on Merged; no judge → merged arrow. |
| test_a_goal_that_is_not_a_run_is_old | TestForkFlowEngineAnotherGoalIsTheRunnerDiagram |  |
| test_an_unknown_workflow_db_version_is_old_with_the_reason | TestForkFlowEngineUnknownVersionIsTheRunnerDiagramWithTheReason | Also TestForkFlowEngineUnreadableFileIsTheRunnerDiagramWithANote for a file that is no database. |
| test_huge_with_ci_none | TestForkFlowEngineHugeWithCINone | Writes the fixture flow-engine-huge-none.json. |
| test_the_agents_feed_builder_and_child_reviewer | TestForkFlowEngineAgentsFeedBuilderAndChildReviewer |  |
| test_ci_github_ends_with_pull_request_gate_judge_merged | TestForkFlowEngineGitHubEndsWithPullRequestGateCIJudgeMerged | Pull request, Gate, CI, Judge, Merged on the Go runner. Writes the fixture flow-engine-simple-github.json. |
| test_ci_local_ends_with_affected_tests_and_land | TestForkFlowEngineLocalEndsWithTestsAndLand |  |
| test_children_are_listed_with_state_and_rounds | TestForkFlowEngineChildrenAreListed |  |
| test_the_task_page_draws_the_same_workflow_as_the_goal | TestForkFlowEngineTaskAndGoalDrawTheSameWorkflow |  |
| test_every_drawn_box_and_arrow_has_a_place | TestForkFlowEngineEveryBoxAndArrowHasAPlace | Plus TestForkFlowLayoutNoOverlap over all ten diagrams. |
| test_workflow_db_is_never_written | TestForkFlowEngineNeverWritesWorkflowDB | Bytes, modification time and the folder listing unchanged after a goal and a task build. |
| test_incidents_are_timeline_marks_with_their_reason | TestForkFlowEngineIncidentsAreMarksWithTheirReason |  |
| test_the_old_workflow_has_no_incident_marks | TestForkFlowEngineRunnerDiagramHasNoIncidentMarks |  |

## The debugger

`/fork/flow?k={task}` (or `?g={goal}`) draws the payload with main's flow app, copied from main's `web/flowapp/src` to `web/app/src/flow/` (HM-119). It is a lazy chunk, `flow.js`, served at `/assets/obs/fork/flow.js` (`forkui.BundleFiles`, `fork_assets.go`), so the console's `app.js` does not carry React Flow. The page's frame is described in [fork-console-api.md](fork-console-api.md) ("Addresses").

- Colours: main's flow tokens (`--text-1`, `--surface-1`, `--info-solid` ...) are mapped onto the console theme in `.root` of `flow/App.module.css`, plus three status hues (`--info`, `--warning`, `--success`) per theme in `styles/common/theme.css`, so Light, Dark and Gray all work.
- `flow/format.ts` is kept beside `lib/format.ts`: its duration and token formats and its handling of null differ.
- Instructions: a `prompt.sent` event rides the arrow between its two boxes (`forkFlowEdgeOf`, main's `edge_of`), so the task's prompt sits on the dispatch arrow (`ps`) and the arrow opens it.
- Tests, from main's `web/flowapp/src/__tests__/` to `web/app/src/__tests__/flow/`, with the same file names, on the Go-written fixtures `flow-runner-task.json` and `flow-runner-goal.json`:

| main | here |
|---|---|
| app, diagram, format, inspector, instructions, reference, selection, timeline, useFlowData, workflow | the same file names |
| devtools.test.tsx | dropped: the dev panel (main's dev-only Agentation toolbar) is not carried into the console app |

  Cases dropped because only the old workflow has the thing they check: the Review gate frame with Reviewer and QA (diagram), a box in a group owning the group's arrows (selection), and the old workflow's fixed layout (workflow). The old box, arrow and lane ids map to the runner's: Coders to Session, Rework to Blocked (`gb`), PmCoders and BossDirector to Dispatch (`ps`).

