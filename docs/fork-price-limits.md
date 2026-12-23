# Price limits (fork, Go runner)

The fork ties the factory's work to estimated Taskosaur tasks (story HM-2). This page grows with each part of it.

## No work without an estimated task

A task starts only when it, or its goal, is linked to a Taskosaur task whose **size** (XS, S, M, L, XL) and
**complexity** (1 to 5) are set. That holds for small tasks too, and for the dispatcher and the story-run engine alike.

- **The estimate is read once, at link time.** `hivemill tsr link KEY --goal G` (or `--task T`) reads the task from
  Taskosaur and stores its size and complexity with the link (`fork_tsr_links.size`, `.complexity`, `.estimated`).
  Linking again refreshes them: after rating a task in Taskosaur, run the same link command once more. When Taskosaur
  cannot be read, the link is refused and nothing changes. The console's Taskosaur panel links the same way and shows
  "Not linked: Taskosaur could not be read" in that case. A Taskosaur outage stops new links, not running work.
- **The refusal is upstream's spec-gate report.** A task with no estimated link is skipped with
  `lint: estimate: ...` (no Taskosaur task is linked, the linked task has no size, or has no complexity) and reported
  once as `task.unstartable`, the way an unstartable spec is, not on every pass. `hivemill task list --blocked` shows
  the reason. When the links cannot be read the task is refused too (fail closed).
- **The story-run engine** links the story and its children with their estimates when it starts a run, then applies
  the same rule to the goal: a story with no estimated link anywhere is refused with exit 2 and the reason.
- **Who may link.** The owner links anything. The boss may link a goal that the boss or the planner made with
  `hivemill goal new`, and nothing else; every other `tsr` command, and every other session, is refused (exit 3).
- **Switch.** Setting `fork_require_estimate` (Fork settings, group "Price limits"), on by default. Off removes the
  rule: tasks start with no Taskosaur task at all, for a home without Taskosaur.

Code: `go/internal/hm/fork_estimate.go` (the rule, the setting), `fork_tsr.go` (the columns and their migration),
`go/cmd/hivemill/fork_tsr_cmd.go` (the link command). Seams S45, S100 and S101 in [fork-seams.md](fork-seams.md).

## The price per size

A run's cost limit is the price of the Taskosaur size it is linked to: settings `fork_price_xs` 40, `fork_price_s` 50,
`fork_price_m` 80, `fork_price_l` 120 and `fork_price_xl` 200 USD (Fork settings, group "Price limits"). It replaces
`task_budget_usd` for linked work; unlinked work keeps upstream's limit.

- **Unit.** A goal linked to a story is measured as a whole: every session of every task of the goal (builder,
  reviewers, judge) counts against the story's price. Otherwise the task's own link prices it, counted as upstream does.
- **Kept per run.** The price is read once per run and kept with the link row: a story keeps it for its goal, a task per
  attempt. A setting change reaches runs started after it.
- **Reached.** The run is held for the owner (its branch and PR stay) with one question:
  "price of size S reached: $spent of $limit". To continue, raise the limit with
  `hivemill task budget T USD --owner-words ...`: the run is retried in place on its branch and PR. To stop, stop the goal.
- **Off by default in the fork:** `judge_budget_usd` and `retry_min_headroom_pct`, whose job the one ceiling takes.

Code: `go/internal/hm/fork_price.go`; seams S102 to S105.

## Rounds

- **At most 4 judge rejections** (`judge_rounds_max`, fork default 4 instead of upstream's 2). The fourth does not fail
  the run: it is held with its branch and PR, and the owner gets one question listing the reasons in short. An answer
  resumes the work (upstream's answer to a held run); stopping the goal ends it.
- **The same reason twice.** A REJECT is compared with the previous one by a key: the "Where:" line of each rework
  brief (else its first line), lower-cased, numbers and spaces collapsed, so the same place on another line number still
  matches. A match holds the run before the next round with a question to the boss naming both texts; its answer resumes
  the round. Different reasons go on as upstream.
- **Story-run engine:** a child gets at most 4 change requests (`MaxFixRounds`), and the same reason twice in a row stops
  the run with a question to the boss until `hivemill-workflow resume`.
- Not covered: the outside review step's change requests (`review.go`) still count against `judge_rounds_max` and fail
  at the limit, as upstream does.

Code: `go/internal/hm/fork_rounds.go`; seam S106; `go/internal/workflow/review.go`.

A boss question closed without an answer does not leave the run held with nobody asked: the same question is reopened
for the owner, with "The boss gave no answer" added, and shows with the other owner questions. The run resumes only
when it is answered (seam S108).

## The real price in Taskosaur and the console

- **Written back** after every run's sessions end and at a story run's finish, as Taskosaur **cost entries**
  (`POST /tasks/:id/costs`, Taskosaur TSK-690; [HM-185]): one entry per role and model, with the four token counts and
  the USD at API prices, source `hivemill`, key `{unit}:{role}:{model}` (the unit is the goal for a story, the task
  otherwise). A story writes every session of its goal to the story key (a child's own share is not written); a task
  writes its own sessions to its key. The values are totals under fixed keys, so a repeat replaces them. Taskosaur sets
  `actualCost` to the sum of all entries on the task, Hivemill's and other sources' alike, so Hivemill does not PATCH it.
- **An older Taskosaur** without the cost entries route (404 there) gets the USD total in `actualCost` instead, and
  tokens only once `tsr.FieldActualTokens` names a field.
- A Taskosaur error is recorded as the event `fork-price-writeback-failed` (without the token) and never stops a run;
  the next call writes again.
- **Console:** the Task and Goal pages show a "Price" line: what the ceiling counts against the limit, amber from 75%,
  red at the limit, "held for you" while a price hold stands. No line without a sized link (the goal page shows only a
  story's price).

Code: `go/internal/hm/fork_price_writeback.go`, seam S107; `web/app/src/components/PriceLine.tsx`.
