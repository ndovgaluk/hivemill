# Story-run engine on the Go runner

The fork's story-run engine runs a Taskosaur story child by child: one builder session works through the children,
a read-only reviewer checks each child, and the story finishes in one of three ways (`workflow_ci`): a pull request
through the runner's gate, CI, judge and merge (`github`), the project's tests here and then a direct landing
(`local`), or a direct landing without tests (`none`). It is its own binary (`hivemill-workflow`) with its own
database (`workflow.db`) and drives upstream's Go runner by importing package `hm`. Story [HM-134] built it.

## Switching it on

1. Install the units: `systemd/install.sh` links `hivemill-workflow.service` and `.timer` with upstream's units (the
   fork's list is `systemd/fork-units.sh`, read through seam S97) and enables the timer for the next boot; it starts
   nothing. The service's start step (`systemd/hivemill-workflow-build.sh`) builds `~/.local/bin/hivemill-workflow`
   from the factory home at the commit in `build.json` whenever the binary there was built from another commit, so
   the build check below holds after every runner update. A failed build keeps the old binary, which then does
   nothing and alerts once an hour.
2. Switch it on: Settings, Fork tab, group "Workflow engine", or `hivemill config workflow_engine 1`. Until then
   the timer's tick does nothing. Pick the finish (`workflow_ci`) and the reviewer mode there too.
3. Start a story: `hivemill-workflow start --story KEY` (owner or boss); follow it with `hivemill-workflow status`.
4. Watch it in the console: the goal page of the run shows a "Story run" card (story, workflow, CI mode, run state,
   children reviewed, open incidents) and, in its Flow section, the engine's diagram, the children with their state
   and fix rounds, and each incident as a mark on the timeline ([fork-flow.md](fork-flow.md), "Story-run
   workflows").

The Go installer (`hivemill-install`, `go/internal/install`) installs the same two units after upstream's and
enables and starts the timer (seam S99, `go/internal/install/fork_units.go`); a clone without them installs none.

## Commands

`go/cmd/hivemill-workflow` (package `go/internal/workflow`). Exit codes: 0 done, 1 error, 2 usage or refusal (a
bad argument, or a writing command while the build check fails), 3 the caller may not.

| Command | Who | What it does |
|---|---|---|
| `version` | anyone | The binary's commit (`dev` for a build without one) |
| `status [--goal ID]` | anyone | One line per run (goal, story, workflow and how it was chosen, state, CI mode); with `--goal`, its children and rounds. Works without the runner's database |
| `tick` | owner | Advances every run by one step, under a non-blocking lock (`workflow.lock` in the state folder). Does nothing while `workflow_engine` is off; while the build check fails it only alerts the owner, at most once an hour. A step that fails or panics becomes an `engine-error` incident and the other runs still move |
| `incidents [--goal ID] [--kind KIND] [--json]` | owner, boss | The incidents, newest first; `--json` prints each one's whole detail |
| `start --story KEY [--story KEY ...] [--workflow W] [--project ID] [--ci MODE] [--budget USD [--owner-words WORDS]]` | owner, boss | Starts one run for the stories, in the order given (see "Starting a run") |
| `proof CHILD` | anyone | Run inside the clone: exit 0 once the child is reviewed (or merged) in its newest run that was not cancelled, at a head that is HEAD or an ancestor of it; the story task's acceptance runs it |

| `blocked CHILD --reason TEXT` | the run's builder | Stops the run on a child that cannot be built as written; the boss is asked |
| `built` | the run's builder | Every child is In Review; the run waits for its reviews |
| `resume --goal ID [--fresh-builder]` | owner, boss | Lets a blocked run go on (see "Building") |
| `review` and verdicts | the child's reviewer | A reviewer ends its last message with the verdict block; the engine reads it (see "Review of a child") |
| `tsr show\|children\|attachments\|attachment\|comment\|status ...` | see "Taskosaur commands for agents" | The task manager for engine sessions |

The texts an engine session reads
(workflow descriptions, prompts, the story-builder rules) are embedded from `go/internal/workflow/assets/`; nothing
is read from a checkout at run time.

**Build check.** The engine's own commit (`vcs.revision`) must equal the installed runner's (`build.json`, read by
`ForkInstalledBuild`); an abbreviated commit matches its full form. With no build record, or a binary built without
a commit, the check is skipped.

## Starting a run

`start` checks everything before it makes anything; a refusal (exit 2) makes nothing and is recorded as a
`start-refused` incident of goal `-`.

1. **Checks.** No story is listed twice or is in an unfinished run (a failed run counts as unfinished until its goal
   is cancelled). Every child, read in full from Taskosaur, is prepared: a description, an "Acceptance criteria"
   section with list items, and its tests field. A task without children is a story with one child: itself. In a
   batch the stories are in one Taskosaur project and each story is prepared too. The project is the one named, or the
   runner's only one, and has a repository path. The workflow is the one named, or chosen from size and complexity.
2. **Goal and run.** The goal is filed in the project (title `{first story title} ({keys})`, the first story's
   description as intent, its acceptance criteria as success criteria). The run and its children are recorded in
   `workflow.db`, then the events `workflow-chosen` or `workflow-given`, `ci-mode` and `story-run-links`, and the
   runner's Taskosaur links (`story` for each story, `child` for each child).
3. **Task.** One task, filed `in_progress` so upstream never dispatches it. Its acceptance has one criterion per
   child, `N. {child} {title}: cmd: hivemill-workflow proof {child} => exit 0`, which upstream's spec gate accepts; the
   child's title loses any text that would change how the gate reads the line. `--budget` sets the task's budget
   through upstream's rule (the owner's, or the boss's with `--owner-words`).
4. **Builder.** When the runner has a slot (`ForkSlot`), the task's clone is made on its work branch, the builder's
   prompt (the story-builder rules) is written to the state folder, and `claude-coder-{task}-a7` is started with
   launch role `task` and the kickoff; the run is `building` with the session id recorded. Without a slot the run
   stays `starting` and the next tick with a slot starts the builder.

Any failure after the goal exists leaves the run `failed` with an incident naming the step (`taskosaur links`,
`task add`, `record task`, `budget`, `clone`, `prompt`, `kickoff` or `spawn`); the goal stays for the owner to cancel.

## Building

Each tick, a run in `building` (or `built`) first does its queued actions, then its step:

- **Queued actions** (`pending`), in order, each once: `comment` and `mark` on a Taskosaur task, `prompt` (text typed
  into a session, only while that session is idle or done; until then it and that session's later prompts wait
  without a warning, and the other items go on) and `ask` (a question to the boss through the runner's asks). A failed item stops the queue until the next tick with one
  warning. A version-2 database's `mail` rows become `ask` (to the boss) or `prompt` (to any other session).
- **Children.** A child `todo` or `fixing` becomes `in_review` when Taskosaur shows it in the review status and its
  commits for the next round are recorded. They are recorded when the builder runs `tsr status CHILD in_review`
  in its clone: the clone must be clean and pushed, and only commits whose subject names the child count.
- **The builder.** Liveness comes from the runner's terminal list; when the list cannot be read nothing happens and
  nothing is counted that tick. A builder that ended while work is left is resumed in its own session
  (`Launch.Resume` = the recorded session id; when none was recorded, the newest session upstream recorded under the
  builder's name) with the resumed-builder text. An early end with work in hand counts, at most 3 times; a resume
  that only hands over new work does not. Past the limit, without a session id, or after 5 refused starts in a row,
  the run is `blocked` with an incident and an ask to the boss. A run in `starting` whose builder is already live
  (the engine stopped between start and record) adopts that session.
- **Resume** (`resume --goal`, owner or boss) works only on a blocked run: stuck children get their rounds back,
  blocked children wait to be built again, and early-end counts start over. `--fresh-builder` starts a new session
  under the same name (refused while the old one is live or its state is unknown), told what is built.

## Review of a child

One review at a time per run, for the first child in `in_review`:

- **The reviewer** is a session the engine starts: launch role `task-judge`, session role `story-review`, name
  `claude-story-review-{child}-r{round}`, working folder the builder's clone, prompt file the rendered child-review
  text (the child's own commits, the earlier rounds' findings). Its guard refuses edits, commits and pushes. Name and
  session id are recorded in `children.reviewer` and `children.reviewer_sid`.
- **The verdict** is read, once the reviewer is idle or has ended, from the last assistant text of exactly the
  recorded session id. It must end with one fenced JSON block `{"verdict": "pass" | "changes", "notes": "..."}`;
  unknown fields, an unknown verdict, `changes` without notes, or no block count as no verdict. There is no review
  command: nobody else can give a child's verdict.
- **No verdict:** an idle reviewer is nudged once; when it stops again without one (or ends), it is closed and the
  child waits for a new reviewer; the second silent reviewer blocks the run with an ask to the boss.
- **pass:** the child is `reviewed`. **changes:** the child goes back to `fixing` with its round counted, and the
  findings text is queued as a prompt to the builder. Both queue a Taskosaur comment with the notes and the review
  mark. The fourth change request makes the child `stuck` and blocks the run with an ask holding every round's findings; the same reason (its "Where" line) twice in a row blocks it sooner, with a question to the boss.
  The reviewer is closed after its verdict.
- **Keep mode** (`workflow_reviewer` = `keep`): a child's next round resumes its last reviewer session; with no
  session id, or a refused resume, a fresh reviewer runs and a `reviewer-resume-fallback` warning is recorded.

## Finish: GitHub

In CI mode `github` the run goes from `built` through `merging` to `done`, and everything after the pull request exists
is upstream's own pipeline:

- **The pull request.** When the builder ran `hivemill-workflow built` and every child is reviewed, the builder is
  prompted once with the open-PR text: the title and a complete body in the repository's template (it passes
  upstream's body check), and upstream's own steps after a pull request exists, from `roles/hivemill/task.md`
  (`hivemill pr create`, push and stop, fix what CI or the judge names in the same session). While the `/code-review`
  step is off the fork's note is added. The run is `merging`.
- **The handoff.** The tick finds the open pull request and its head (`ForkStoryPR`) and calls `TaskReview` for the
  task and that head. Upstream then owns the run: gate, CI, judge, merge, with the builder as the run's agent. A reject
  or red CI is typed into the builder by upstream. A refused handoff (spec, budget, state) is a `handoff-refused`
  warning with upstream's text and is tried again next tick; the third since the last resume blocks the run with an
  ask to the boss.
- **What the engine waits for.** The task `done` with a `merged` event starts the finish steps. Upstream's run ended
  `failed`, `cancelled` or `reverted` is a `handoff-ended` escalation and blocks the run; `hivemill-workflow resume`
  hands the pull request off again (a new round of upstream's run). The task `done` without a `merged` event is
  reported once (`closed-without-merge`) and the run waits. Before the pull request exists, an ended builder is
  resumed as in building.
- **Finish steps**, each once and retried next tick on a failure (one `taskosaur-error` warning per step): `linking`
  (each child's commits on the child, the merge commit on the story), `reporting` (a closing comment on each story with
  the fix rounds per child), `closing` (children, then stories, to Done), `announcing` (an owner alert; the builder and
  every reviewer session are closed).

A failed story task is continued only with `hivemill-workflow resume`, never with `hivemill task retry`: a retry would
start an upstream worker session on the story's branch.

## Finish: local and none

In CI modes `local` and `none` the run goes from `built` to `done` by the engine's own landing; no pull request is
opened and the task never has an upstream run record.

- **Local tests** (`local` only, state `gating`): the project's gate command (`ForkProjectGate`) when it has one, else
  `hivemill affected --root {clone} --base origin/{base} --run`, started detached with a log file and an exit-code
  file and read on a later tick. Zero tests counted (`ForkTestsRan`) is a failure. Red sends the run back to
  `building` with the end of the log prompted to the builder; the third red run since the last resume blocks the run.
  Upstream's `hivemill affected` runs the Go packages of the tree in parallel (`go test -json -p 2 ./...`, a 20-minute
  budget); on this repository the whole tree took 385 s (2026-12-23, 6 CPUs, the largest package `internal/hm` alone
  309 s), so the engine adds no runner of its own and no group setting: splitting packages into groups cannot finish
  before the largest package does. A run with no result after 30 minutes (`localTestsStaleAfter`) is a
  `local-tests-error`, tried again. Events for the flow page, entity `workflow`, on the goal:
  `local-tests-started` (head, log path), `local-tests-progress` (packages done, failed packages, elapsed; once per
  change, read from upstream's `ok` and `FAIL` lines), `local-tests-passed` (ran, packages, elapsed) and
  `local-tests-failed` (exit code, ran, failing packages and tests, log path, elapsed). The failing tests are also in
  the incident's detail and the builder's prompt.
- **Before landing** (state `landing`): the builder's clone must be clean and pushed, and contain `origin/{base}`
  (otherwise the builder is told to merge it, and the run is building again: a new head means new tests and a new
  merge commit). The base branch's push run (`ForkMainRun`): red holds the landing (`base-red`, said once, tried each
  tick); pending, none or unknown does not wait. The risk tier (`ForkTier`): the sensitive tier, or a tier that cannot
  be decided, is refused (`tier-refused`, run blocked) with the advice to start the story with `--ci github`.
- **Landing**: one merge commit made with `commit-tree` (HEAD's tree, parents `origin/{base}` and HEAD) with the
  factory's no-reply identity, pushed with plain git from the owner's process, hooks on (never the runner's hooks-off
  git, never `--no-verify` or `--force`), so the clone's pre-push public-text check runs. A refused push is
  `push-refused`, tried again next tick; the third since the last resume blocks the run with an ask to the boss.
- **Done without a pull request**: the task `done` through the store, the runner event `merged` in upstream's form
  (`@{sha} by=hivemill-workflow: ...`), the engine event `story.landed`, then the finish steps of
  [Finish: GitHub](#finish-github) (the story's link and comment say there was no pull request).

Which of upstream's merge checks apply here: the clone's pre-push public-text check, the red-base hold, the risk tier
(sensitive paths refused), the local tests with the zero-test rule (`local` only), and a fast-forward push without
force. They do not apply: the gate's PR-body, findings, evidence and proof re-runs, GitHub's required checks and CI,
the judge, upstream's merge-commit and post-merge base checks, and its Changelog (landed stories are not in it). Mode
`none` runs no test at all before the merge.

## Taskosaur commands for agents

`hivemill-workflow tsr` reads the runner's token files in the engine process; the caller never sees the token, and
the guard refuses a session that names or reaches the files itself.

| Command | Who |
|---|---|
| `show KEY`, `children KEY`, `attachments KEY`, `attachment ID --out PATH` | the run's builder, a reviewer of the run, the boss, the owner |
| `comment KEY --file PATH` | the run's builder, a reviewer of the run, the owner |
| `status KEY in_progress\|in_review` | the run's builder only (in_review records the child's commits first) |

The builder is the session recorded in `runs.builder` (launch role `task`), a reviewer one recorded in
`children.reviewer` (launch role `task-judge`). Such a session may touch only the keys of its own run (its stories
and children, and their attachments); the boss and the owner are not limited. `attachment --out` writes only a new
file inside the current directory or the scratch folder, and a download over the size limit leaves nothing behind.

## State

`workflow.db` in the runner's state folder (`{home}/state/hivemill`), mode 0600, `user_version` 3; the runner's
`factory.db` is never opened by path, only through package `hm`.

| Table | Holds |
|---|---|
| `runs` | One row per goal: stories, workflow, the runner task, state, CI mode, and (v3) the builder's name and the session id the engine started |
| `run_stories` | The stories of a run, in order |
| `children` | One row per child: state, rounds, commit range, and (v3) the reviewer's name and session id for the round |
| `incidents` | Rejections, failures, warnings and escalations with their detail; each also writes one runner event (entity `workflow`, no free text) |
| `child_commits`, `pending`, `counters` | Commits per child, queued comments and mails, counters (the build alert's time among them) |

A version 1 or 2 file is migrated to 3 on open, keeping its rows; any other version, or an unversioned file that
already holds tables, is refused.

## Roles

| Caller | How it is recognised | May run |
|---|---|---|
| owner | `FACTORY_AGENT` unset or `owner` (the timer, the owner's shell) | every command |
| boss | `FACTORY_AGENT` is `boss` and its agents row has role `boss` | `incidents`, `start`, `resume`, `tsr show`, `tsr children`, `tsr attachments`, `tsr attachment` |
| builder | agents role `task` and the name recorded in `runs.builder` for that run | `built`, `blocked`, every `tsr` command of its own run's children |
| reviewer | agents role `task-judge` and the name recorded in `children.reviewer` for that child | `tsr` reading commands and `tsr comment` on its own child |

Anyone else, an unknown name included, is refused with exit 3. The worker guard already refuses a session that sets
`FACTORY_AGENT` to another name.

## How it attaches to the runner

While the engine builds, upstream has **no run record** for the story:

- the engine files the story as a task in status `in_progress` (`WorkflowTaskStatus`), which upstream never
  dispatches (it dispatches only `todo` tasks);
- it starts the builder and the reviewers with `ForkStartSession`, which calls upstream's `StartSession` with a run
  record that is never saved: the agents row carries the goal, the session row the task, and no `hm_runs` row exists;
- upstream's Stop, SessionStart and judge hooks look up the run of the session's agent and find none, so they do
  nothing: the idle watch, the working limit and the gate leave the builder alone. The SessionStart hook does not
  record a new session id either: the engine keeps the ids it starts itself.

In `github` mode, once every child passed review, the builder opens the pull request with `hivemill pr create`
(which needs only the agents row) and the engine hands the head to upstream with `TaskReview`. `TaskReview` makes
the first run record, gated, with the builder's name as its agent (`WorkflowBuilderName`), so a judge REJECT or a
red CI resumes the same builder.

`go/internal/hm/fork_workflow_test.go` pins each of these behaviours on upstream's code. If one fails after an
upstream merge, the design no longer holds: stop and re-plan, do not work around it.

| Behaviour | Test |
|---|---|
| An `in_progress` task is accepted and never dispatched | TestWorkflowInProgressTaskIsNeverDispatched |
| A session without a run writes agents and session rows, no run; the hooks do nothing for it | TestWorkflowSessionsWithoutRunAreLeftAlone |
| `TaskReview` takes over a story that never had a run, with the builder as the run's agent | TestWorkflowTaskReviewTakesOverTheStory |
| `hivemill pr create` works for the builder while the task has no run | TestWorkflowBuilderOpensThePRWithoutRun |

## The bridge (`go/internal/hm/fork_workflow.go`)

Each export is one line over an unexported runner function; no upstream file changes.

| Export | Over | What the engine uses it for |
|---|---|---|
| `ForkStartSession(task, goal, project, launch)` | `StartSession` | Start or resume (`Launch.Resume`) the builder and the reviewers |
| `ForkTaskEnv(run)` | `taskEnv` | The builder's environment: noreply identity, scrub terms, run marker |
| `ForkAlive(list, ok, name)` | `alive` | Whether a session is live in `Terminals` |
| `ForkSlot(project)` | `ReadCaps(...).DispatchBlock`, `Draining`, `ProjectDraining`, `runCapBlock` | Whether a new builder may start now |
| `ForkWorkBranch(task)` | `workBranch` | The branch `TaskReview` looks for |
| `ForkFindPR(run, task)` | `findPR` | The builder's open pull request |
| `ForkStoryPR(task)` | `findPR`, `PRView` | The open pull request of the task's work branch and its head, for the handoff |
| `ForkKickoffNote()` | `forkKickoffNote` | The fork's note while the `/code-review` step is off, added to the open-PR prompt |
| `ForkReviewGate(gate)` | `reviewGate` | Tests only: the gate `TaskReview` runs, as upstream's own `TaskReview` tests stub it |
| `ForkProjectGate(project)` | `projectGate` | The project's own test command in `local` mode |
| `ForkMainRun(slug, wt, base)` | `mainRun` | The base branch's push run before a local landing |
| `ForkTier(project, wt, base, head)` | `tierOf` | The risk tier: T3 is refused in `local` and `none` |
| `ForkTaskBudgetReason(task)` | `taskBudgetReason` | Whether the story is over its budget |
| `ForkLastText(sid)` | `transcriptText` | The reviewer's verdict, read from the transcript of the session id the engine started |
| `ForkTestsRan(text)` | `ranRe` | Upstream's "zero tests is a failure" count on a local test log |
| `ForkInstalledBuild(env)` | `readBuildRecord` | The build check: a stale engine does nothing |

Already exported and used as they are: `Prompt`, `Close`, `AskAdd`, `Alert` (the owner alert of the final report),
`Clone`, `TaskReview`, `Terminals`, the store's `AddTask`, `TaskClone`, `TaskStatus`, `Event`.

Names: the builder is `claude-coder-{task}-a7` (`WorkflowBuilderName`), launch role `task`; a reviewer is
`claude-story-review-{child}-r{round}` (`WorkflowReviewerName`), launch role `task-judge` (read-only), session role
`story-review` (coding spend, not the judge's budget).

## Settings

Group "Workflow engine" on the Fork settings tab:

| Key | Values | Default |
|---|---|---|
| `workflow_engine` | `0` off, `1` on: the timer's tick does nothing while off | `0` |
| `workflow_ci` | `github`, `local`, `none` | `github` |
| `workflow_reviewer_session` | `fresh` (a new reviewer per child and round), `keep` (the last one resumed) | `fresh` |

## Guard

The engine's sessions run under upstream's worker guard: the builder (launch role `task`) as `--role coder`, a child
reviewer (`task-judge`) as `--role reviewer`, both with `--permission-mode auto`. Upstream's guard already gives the
engine what it needs, unchanged: the builder runs `hivemill-workflow tsr show|status` and `hivemill-workflow built`
and pushes `HEAD` to its own `factory/{task}` branch (its name ends in `-a7`, which the push pin accepts); a reviewer
reads files and runs `go test`, and may not commit, push or change `FACTORY_AGENT`.

Two fork rules come first in the guard's dispatch (`go/internal/guard/fork_tsr_guard.go`, seam S88), for every role:

| Rule | What it refuses |
|---|---|
| Taskosaur files | Any Bash command that names `tsr-token` or `tsr-url`, or whose words resolve (after `~`, the cwd, globs, `..` and symlinks) to either file under `~/.config/factory`; a Read of either file in the same forms; a Grep or Glob over a directory that holds them |
| Story reviewer | Edit, Write, MultiEdit and NotebookEdit by a reviewer whose `FACTORY_AGENT` starts with `claude-story-review-`; upstream's own judges are not affected |

Every Go-runner role template (`roles/hivemill/*.json.in` and their embedded copies) also denies
`Read(~/.config/factory/tsr-*)` (seams S89 to S96), which covers the boss, whose guard hooks no Read. No environment
variable carries the token: the client reads only the two files. The guard does not follow a `cd` earlier in the same
command, nor a file name built at run time; the settings deny and the files' mode 0600 are the other layers.

`go/internal/guard/fork_workflow_guard_test.go` pins the accept and reject cases. The tree has no Python guard any
more, so there is no Python/Go comparison to run.

## Holds: pause, stop and halt

Before any step the tick checks the factory's halt (`ForkHalted`) and the goal's hold (`fork_holds`). While either is
set the run keeps its state and nothing is started, prompted, resumed, handed off or landed; the queued comments and
mails wait too.

- **Pause and halt** end the engine's sessions: `hivemill goal pause`, `hivemill goal stop` and `hivemill halt` call
  `ForkCloseWorkflowSessions` (in the fork's own files, no seam), which closes the live builder and reviewers of that
  goal (every goal for a halt) whose story task has no active upstream run. A run handed off to upstream's gate is
  stopped by the pause through upstream's run, like any task; the engine only waits.
- **Lifted** (`hivemill goal resume`, `hivemill start`): on the first tick after it the builder is resumed in its
  stored session (`builder-woken`, not counted against `MaxBuilderResumes`), and a review that was in progress
  restarts with a fresh reviewer for the same round (in keep mode too), not counted as a round or a silent end.
- **Stopped goal**: the goal is cancelled, so the run goes to `cancelled` (`goal-cancelled`), as on the Python line;
  clone, branch and any pull request are kept.

## Incidents and what to do

`hivemill-workflow incidents --goal ID` lists them; a blocked run tells the boss with the ask in the incident.
Warnings need nothing; the run goes on by itself.

| Cause | Kind | What to do |
|---|---|---|
| `start-refused` | rejection | Fix what the message names (description, acceptance criteria, tests field, project, a story already in a run), then start again |
| `start-failed`, `engine-error` | failure | Read the detail; fix the step it names; `resume` (an engine error repeats each tick until fixed) |
| `spawn-refused`, `spawn-retry-limit` | warning, escalation | No slot or the terminal refused: wait; at the limit check the runner's slots and memory, then `resume` |
| `builder-blocked` | escalation | The builder says a child cannot be built as written: change the child in Taskosaur, then `resume` |
| `builder-resumed`, `builder-woken` | warning | None |
| `builder-resume-limit` | escalation | The builder ended three times: read its session, then `resume` (`--fresh-builder` for a new one) |
| `review-changes` | warning | None: the builder gets the findings |
| `round-limit` | escalation | Five rounds of changes on one child: decide (change the child, or accept), then `resume` |
| `reviewer-ended-silently` | warning, escalation | At the limit read the reviewers' sessions, then `resume` |
| `reviewer-resume-fallback` | warning | None |
| `handoff-refused` | warning, escalation | Upstream's gate refused the PR head; at the third read its reason (PR body, findings, evidence), have the builder fix it, then `resume` |
| `handoff-ended` | escalation | Upstream's run failed, was cancelled or reverted: look at the pull request, then `resume` hands it off again |
| `closed-without-merge` | escalation | The task was closed without a merge: nothing to do unless the work should go on (start again) |
| `land-refused` | warning | None: the builder is told what to fix (dirty or unpushed clone, base moved) |
| `local-tests-failed`, `local-tests-error`, `local-tests-limit` | warning, escalation | At the limit read the test log in the state folder, then `resume` |
| `base-red` | warning | The base branch's CI is red: fix main; the landing goes on once it is green |
| `tier-refused` | escalation | The change touches sensitive paths: start the story again with `--ci github` |
| `push-refused`, after `MaxPushRefusals` | warning, escalation | The push (hooks on) was refused, usually by the public-text check: fix the branch, then `resume` |
| `taskosaur-error`, `pending-failed` | warning | Taskosaur was unreachable; retried each tick |
| `goal-cancelled` | warning | None: the run is closed |

## The boss's steps for story runs

The boss is started with upstream's `roles/hivemill/boss.md` followed by a short form of these steps
(`go/internal/hm/assets/fork/boss-story-runs.md`, written next to it in the home as `fork-boss.md` at each start;
seam S98, the same way as the judge's addendum). The long form:

1. A story run is for task-manager keys only; free text stays a normal goal.
2. Check `hivemill config workflow_engine` is `1`; if not, say so and start nothing.
3. One key: `hivemill-workflow start --story KEY` (add `--project ID`, `--workflow W`, `--ci MODE` only when the
   owner names them). Several keys "as a batch": one start with `--story` per key, in the order given; otherwise one
   run per key, the next after the previous is merged.
4. A refusal: give the owner the engine's message as it is; never fill a task's gaps or retry with other arguments.
5. Progress: `hivemill-workflow status --goal ID`. Blocked: `hivemill-workflow incidents --goal ID --json`, the newest
   incident in plain words, then after the owner's decision `hivemill-workflow resume --goal ID` (`--fresh-builder`
   only when asked).
6. Never message the builder or a reviewer, never start a key the owner did not name, never change a task's text.

## What differs from the Python line

- No mail: the engine prompts sessions and alerts the owner through the runner; the boss reads incidents.
- No plugin folder: the builder's rules, workflow texts and prompts are embedded in the binary.
- The reviewer's verdict is pulled from its last message, not posted with a command.
- No qa or staff-engineer role: one reviewer per child; the GitHub finish adds upstream's gate, CI and judge.
- The holds are the fork's `fork_holds` (pause, stop, halt) instead of `goals.hold`.

## Known risk

`hivemill task retry` on a failed story task would start upstream's own task session under the builder's name.
Continue a story only with `hivemill-workflow resume`.
