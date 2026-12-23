# Stop and pause

The owner's stop controls on the Go runner (HM-111): pause, resume and stop one goal. Halt and start of the whole factory (HM-113), and the console controls (HM-114).

## Goals

```
hivemill goal pause G-001 [--reason TEXT]
hivemill goal resume G-001 [--reason TEXT]
hivemill goal stop G-001 [--reason TEXT]
hivemill goal restart G-001 [--reason TEXT]
```

- **pause:** writes the hold first (table `fork_holds`, hold `paused`, with reason, time and who), so nothing of the goal starts even when a stop fails. Then the goal gets upstream's status `blocked`, which upstream's dispatch already skips, and every active run of this goal ends through upstream's `run stop` (`Runner.Stop`): its sessions close and the task goes back to `todo`. Branch, pull request and clone stay. The stopped tasks are recorded in the hold. Other goals keep running. Refused for a done or cancelled goal and for a goal that is already held.
- **resume:** refused without a `paused` hold, and for a stopped goal (start a new goal instead). It sets the goal `active` and restarts each recorded task that is still a stopped run through upstream's `task retry`: the run starts again on its branch and open pull request, and no retry is counted. A task the retry refuses (for example because its pull request was closed or merged meanwhile) is reported and left as it is. The hold is cleared.
- **stop:** as pause with hold `stopped`; then the goal's open tasks and the goal are cancelled. Open pull requests are listed (`open PR left as it is: T-0001 URL`) and never closed. The hold row stays as the record.
- **restart** (from scratch, HM-74): refused (exit 3, nothing changed) when anything of the goal is merged: a task `done`, or a run that merged; the refusal names those tasks. Otherwise the goal stops as above, each cancelled task's open pull request is closed through upstream's `CloseTaskPR` (with a comment, **branch kept**, recorded as the runner's own close so a re-file reopens it), and a new goal with the same project, title, intent, success criteria and priority is filed (`NewGoal`). The worktrees go with `hivemill clean`, which saves dirty or unmerged ones to the attic first. Events: `goal.restarted` on the old goal (data `new`, `closed`, `not_closed`) and `goal.restart_of` on the new one (data `old`). When a run does not stop, no new goal is filed (exit 1). A pull request that could not be closed is named, the new goal is still filed, exit 1. Unlike the Python line's task text, branches are not deleted: deleting cannot be undone, and upstream's cancel path keeps them (planner decision, 2026-12-22).
- While a goal is held, `hivemill goal status G active` (and any other path through `SetGoalStatus`) is refused: `goal G is paused: hivemill goal resume G`.
- Output: one line per stopped or restarted task, then a summary. Exit 0; 1 when a run did not stop (the others did; run the command again); 3 for a refusal.
- Events: `goal.paused`, `goal.resumed`, `goal.stopped`, with the reason, who, and the stopped, restarted, refused or cancelled task ids.

Who: the owner or the director. The boss only with the owner's words (`--owner-words`), and only words that name the goal and the control ("pause G-001"). The planner never. Every other role is refused by upstream's role gate.

## Factory

```
hivemill halt [--reason TEXT]
hivemill start [--reason TEXT]
```

- **halt:** writes the halt record first (`fork_holds`, scope `factory`): reason, time, who, and whether drain, planner and boss were on. Then it turns drain on, stops every active run through `run stop` (branch and pull request kept; each stopped task is added to the record), and stops the planner and the boss. A step that fails is reported and the rest still run; exit 1 then. Runs of a paused goal are not recorded: that goal's resume brings them back.
- **start:** clears the record, then restores what it holds: drain off unless it was on before the halt, each recorded task that is still a stopped run restarted through `task retry` (no retry counted; skipped when its goal was paused meanwhile), the planner and the boss when they were on.
- **While halted** these are refused with `the factory is halted (REASON): hivemill start lifts it`, exit 3: `hivemill resume` (with or without `--project`), the owner's approval of a `resume` proposal, `planner start`, `boss start`, the console's agent start (422), `task retry` and `task requeue`, the automatic retry after a budget extension, and `goal resume`. The refusals sit in the functions that do the starting (`SetDrain`, `SetProjectDrain`, `PlannerStart`, `BossStart`, the retry), so no route around the commands lifts a halt. `drain` and every stop command stay allowed. A daemon that restarts while halted starts nobody: it revives the planner and the boss only while they are on, and halt turned both off.
- **Unlike upstream's `drain`:** drain only stops new dispatch, and running sessions go on. Halt also stops the running sessions, the planner and the boss, and remembers them for start.
- **A halt cut short** (the record is written, but the runs were not all stopped): a second `halt` is refused. Run `hivemill start`, then `hivemill halt` again.
- Events: `factory.halted`, `factory.started`.

Who: the owner only. Every agent is refused, including the director and the boss, even with the owner's words.

## In the console

Signed in to the React console (`hivemill console login`):

- **Urgent stop** in the top bar, while not halted: the confirm lists the running sessions and their open pull requests, with an editable reason; confirming halts the factory as `owner-ui`.
- **The banner** above every screen while halted: since, by whom, the reason and how many sessions are still closing, with **Start again**.
- **On a goal's screen**: Pause and Stop for an open goal, Resume, Stop and Restart from scratch for a paused one (with its reason and since); a closed or stopped goal has none. Pause, Stop and Restart confirm first and list the goal's sessions and open pull requests; Stop leaves those pull requests open, Restart marks them "closed, branch kept". A restart refused for merged work answers 409 with the tasks it names.
- Badges `paused` and `stopped` on the goal's header, the Goals list and the sidebar's goals.

Signed out, no buttons: the banner and the goal screen show the commands to run instead (`hivemill start`, `hivemill goal pause G-001`, ...). The routes and fields are in [fork-console-api.md](fork-console-api.md) "Writes".

Code: `go/internal/hm/fork_holds.go`, `go/internal/hm/fork_goal_control.go`, `go/internal/hm/fork_goal_restart.go`, `go/internal/hm/fork_halt.go`, `go/cmd/hivemill/fork_goal_cmd.go`, `go/cmd/hivemill/fork_halt_cmd.go`, `go/internal/hm/fork_control_post.go`, `web/app/src/components/Control.tsx`; seams S54 to S67 in `docs/fork-seams.md`.
