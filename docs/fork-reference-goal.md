# The reference goal G-001 (fork)

G-001 (worktree reuse) is the benchmark every factory workflow is measured against (owner decision of 2026-11-13,
task HM-5). This page keeps what a comparison run needs on the Go runner: the goal text, the starting code, the numbers
of the original runs and how to compare. A comparison run has not been made on the Go runner yet.

## The goal text

Give the boss this text word for word, every time (owner rule: no rewording, no added criteria, no reformatting):

> New goal for project hivemill: add an opt-in config worktree_reuse (default off). When on, a new coder task reuses a
> free, clean worktree of the same project instead of creating one: reset to origin/{base} on the task's new branch,
> keep ignored files such as node_modules, remove untracked non-ignored files, and re-run the git config guard. Two
> tasks must never share a worktree (claim it in the DB). factory clean keeps up to N pooled worktrees per project.
> Success: off = identical behaviour to today; on = a second task in the same project reuses the first task's worktree
> with ignored files intact; tests for reuse, isolation (no leftover untracked files or git config), concurrency and
> clean-up, through the real CLI.

## The starting code

Branch `baseline/pre-g-001` on the fork, commit `8d616f6e2a83ba3246d2d4abbd4c5caf78d14450`, the parent of G-001's
first merge (checked with `git ls-remote` on 2026-12-23). A run needs a repository whose `main` is that commit, because
the Python line's judge and CI accept only `main` as base; reference run 2 used a separate repository for this
(`docs/knowledgebase/39-reference-run-with-automation-switches.md` on `main`).

## The original runs (Python line)

| Measure | G-001 (2026-11-12/13) | G-002, reference run 2 (2026-11-13/14) |
|---|---|---|
| Wall time, created to closed | 8 h 55 m | 18 h 59 m (9 h 44 m of it one task stalled on an undelivered question) |
| Time to the first merge | 1 h 24 m | 3 h 45 m |
| Factory tasks | 11 | 13 |
| Merged pull requests | 8 | 7 |
| Merged diff | 18 files, +2,207, -57 | 19 files, +2,451, -8 |
| Agent sessions started | 67 | 147 (82 are restarts of the lead) |
| Coder / reviewer / QA / judge sessions | 22 / 15 / 13 / 8 | 13 / 12 / 15 / 6 |
| Messages | 253 to 258, see below | 342 |
| Events | 519 | 875 |
| Reviewer verdicts | 10 pass, 6 fail | 8 pass, 4 fail |
| QA verdicts | 10 pass, 3 fail | 11 pass, 1 fail |
| List-price cost | about 129 USD | not measured |

Sources: G-001 from the factory database, transcripts and git (`docs/knowledgebase/37-g-001-full-analysis-and-lean-flow.md`
on `main`, task HM-4); G-002 from the same queries on 2026-11-14 (`docs/knowledgebase/43-reference-run-2-result.md`
on `main`). Checked again read-only on 2026-12-23 on the live factory's console: G-001 is Done with 6 of 6 success
criteria met; its flow box counts 244 messages. The three message counts (244, 253, 258) come from different counts
(the flow box, the analysis, the run-2 comparison query) and were not reconciled.

The original run also found and fixed a real isolation hole (a worktree whose `.git` points at another task's git
directory). A run that misses it is worse, not faster.

## Comparing a run

The owner's order: quality of implementation, then speed of delivery; resources are not a criterion.

1. Quality: every success criterion of the goal text holds, the tests pass through the real CLI, an independent review
   raises no finding on the result, and the isolation hole is covered.
2. Speed: wall time from goal created to closed.
3. Then: messages, agent sessions, rejections, cost.

On the Go runner the per-run numbers come from the flow payload of the goal (HM-117, HM-118): every wait with its
seconds, the sessions per role, tokens and cost per step.

## What is not known yet

- No run of G-001 on the Go runner exists. It needs the port running in a trial home with real agents (the live
  factory stays on the Python line until the port is accepted, owner decision D11), so it waits for that.
- On the Go runner worktree reuse is already built (area D, HM-122: the clone pool), so the goal's subject is not new
  code there. Whether a Go-runner run should build it again on a baseline clone, or the benchmark needs a new goal of
  the same size, is not decided.
- The goal text says `factory clean` and "coder task", which are Python-line names; the Go runner's commands are
  `hivemill ...`. The text stays word for word by the owner's rule; how a Go-runner boss reads it is not tested.
- G-002's cost and model requests, and whether it covered the isolation hole, were not measured.
