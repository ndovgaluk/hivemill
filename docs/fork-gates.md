# Gates on the Go runner (fork)

The fork's gate rules on upstream's Go runner (story HM-121, area C). Fork code lives in `go/internal/hm/fork_gate_*.go`; every touch of an upstream file is one line, listed in [fork-seams.md](fork-seams.md).

## The code-review step is optional

Upstream's Stop-hook gate refuses a finish until the task session ran `/code-review` in that round. The fork makes that one step optional, with one setting for the whole factory, **off by default** (owner decision F2):

```
hivemill config fork_code_review off   # the default: no /code-review needed
hivemill config fork_code_review on    # upstream's behaviour
```

It is also on the Fork settings page, group Gates.

**Off loosens the gate on purpose.** What still guards quality while it is off:

- `.hivemill/findings.json` is still required for the head: without it the stop is deferred, as upstream does. The session writes it with an empty list (`{"head": "SHA", "findings": []}`).
- Every other gate check is unchanged: committed tree, pushed branch, the PR and its body, identity, public-text scan, evidence, proof reruns, required checks, affected tests.
- CI and the judge decide as before; the outside review stage (`review.go`) and evals (`EvalGate`) are unchanged.

How it works:

| Where | Seam | Off | On |
|---|---|---|---|
| `Gate`, the review check | S68 | check `review` reads `code review not required (fork_code_review off)`, no problem | upstream's check, unchanged |
| the first prompt (`Start`) | S69 | a note: skip `/code-review`, still write findings.json for the head | nothing added |
| every re-prompt through `resumeAs` that asks for `/code-review` | S70 | the same note appended | nothing added |
| the gate's block reason when it asks for `/code-review` (findings for an older head) | S71 | the same note appended | nothing added |

The re-prompts that ask for `/code-review`, and how each reaches the session: `judge.go` (no passing required checks before the judge), `required_checks.go` (new gate round for required-command records), `gatefresh.go` (gate record does not verify the task text; criteria with no passing rerun) all go through `r.resume` → `resumeAs` (S70). `held_answer.go` answers through `resumeAs` with a text that does not ask for `/code-review`, so no note is added there. The role file `roles/hivemill/task.md` (steps 5 and 6) still describes the review; the note in the first prompt tells the session to skip it.

- **A setting that cannot be read** counts as on: fail closed.
- **Off, then on, same head:** a round that passed with the fork's check text is not a carried review: upstream's `reviewedBefore` accepts only its own text `/code-review ran in this round`. That round's head needs a real review.
- **Tests:** upstream's gate tests run with the setting on (a test-binary default in `fork_gate_review_test.go` and `cmd/hivemill/fork_tsr_cmd_test.go`), so they keep proving upstream's behaviour. The fork's tests set it themselves.

| Old Python test | New test | Note |
|---|---|---|
| none: on `main` the review was a separate reviewer role, not a step of the task session | `TestForkReviewOnRejects`, `TestForkReviewOffAccepts`, `TestForkReviewOffStillNeedsFindings`, `TestForkReviewOffBlockNote`, `TestForkReviewOffThenOnNotCarried`, `TestForkReviewUnreadableIsRequired`, `TestForkReviewNotes`, `TestForkReviewKickoffNote`, `TestForkReviewResumeNote` | through the gate hook (`GateHook`), `Start` and `resume` |

## Local CI mode: no wait for a pending base-branch run

A project in local CI mode (`projects.ci_gate` = `none`: its tests run on the box, not on GitHub) is not held by "main's push run for its head is pending" (owner decision F6, no switch). `gatherMerge` reads the base branch's push run in both modes; in local mode the fork turns `pending` into `none` (seam S72, `forkLocalMainRun` in `go/internal/hm/fork_gate_mainrun.go`). What still holds:

- a **red** base run: held with upstream's text, unless the task is the fix task;
- **unknown** (the GitHub read failed): held, fail closed;
- GitHub mode: unchanged, a pending run holds as upstream.

Pull request checks are out of scope: upstream's local mode already skips them (`TestCIGateNoneSkipsChecks`). The engine's own landing is area I.

| Old Python test (`tests/test_gate_ignore_pending.py` on `main`) | New test | Note |
|---|---|---|
| `JudgeIgnoresPendingChecks`: must merge while GitHub checks are pending; key off still waits; not in local mode nothing changes | `TestCIGateNoneSkipsChecks` (upstream) | about PR checks: upstream's local mode reads none, with no key |
| `JudgeIgnoresPendingChecks`: must not merge on a failed local run | upstream's local gate verdict (`LocalCI.verdict` in `gatherMerge`) | the local run decides `in.CI` |
| `JudgeIgnoresPendingChecks`: must not merge on a finished red GitHub check | none: upstream's local mode does not read PR checks | left as upstream |
| `FirstReviewOnTheLocalPass`, `CoderRestartOnAFailedLocalRun`, `PrcheckOnTheLocalRun` | not this task | review start, coder restart and pre-check: no base-branch rule |
| none: the base branch's run was not part of the Python key | `TestForkLocalMainRunDecide` (local + pending merges; local + red holds with upstream's text; local + unknown holds; GitHub + pending holds), `TestForkLocalMainRunTable` (five states, both modes) | through `gatherMerge` then `Decide` |

## Hand merges: marked and verified, never refused

A pull request merged by hand on GitHub, outside the runner's own merge, closes its task as upstream does (owner decision F5, no switch). The fork adds a record and a check (seam S73 in `finish`, `go/internal/hm/fork_handmerge.go`).

**What counts as a hand merge:** `finish` called for a run with no `run.Car`. The runner sets the car before its own merge call (`mergeNow`), for its own merges, an owner's `hivemill merge` and a boss merge alike, so none of those is marked. The five hand-merge paths: the stop gate (`gate.go`), `mergedNoRound` (`run.go`), `reconcile` (`resilience.go`), `checkHeld` (`merge.go`) and the `done` case of `Merge` with no car.

**What is checked:** GitHub's compare of the base branch and the PR's merge commit, through the runner's own `gh` tool: `identical` or `behind` means the merge commit is on the base branch.

**What is recorded:** the event `fork.hand_merge` (`pr`, `merge_sha`, `verified`, `why`) and a DB event `hand-merge` on the task. When the check fails (no merge commit, another compare status, or GitHub cannot be read), the owner also gets an alert of kind `hand-merge-unverified`, once per task and reason. The task is done all the same: the check never refuses and never returns an error to `finish`. The alert is one open feed row per task, not `ReplaceAlert`'s one row per kind, so a second task's alert does not close the first one's.

The console's amber mark comes later (wave 5). Squash detection for a PR that is still open (the Python line's `MERGED_EXTERNALLY_MAIN_SCAN`) does not apply: upstream closes only merged PRs.

| Old Python test (`tests/test_task_merged_externally.py` on `main`) | New test | Note |
|---|---|---|
| `test_director_closes_merged_pr_and_dependants_become_ready`, `test_manual_close_also_records_a_merged_event_the_engine_reads`, `test_runs_after_merge_like_a_judge_merge` | `TestForkHandMergePaths` (each of the five paths: task done, one mark) | upstream closes a merged PR by itself and runs `finish`'s after-merge steps; `recordMerged` writes the merged event |
| `test_merge_commit_not_on_base_refused`, `HandMergeAcceptTests.test_on_but_merge_commit_not_on_base_closes_nothing_and_records_why_once` | `TestForkHandMergeVerify` (`ahead`, `diverged`: not verified, one alert, task done; a second pass: no second alert) | warns instead of refusing (F5) |
| `test_gh_failure_refused` | `TestForkHandMergeVerify` (read failure: not verified with its reason, task done) | warns instead of refusing |
| `HandMergeAcceptTests.test_on_and_verified_closes_the_task_as_a_hand_merge` | `TestForkHandMergeVerify` (`identical`, `behind`) | |
| none | `TestForkHandMergeRunnerMergesUnmarked` (runner, owner command, boss: no mark) | |
| `test_owner_may_close`, `test_wrong_role_refused`, `test_worker_claiming_director_refused`, `test_other_flags_refused`, `test_needs_reason`, `test_already_done_and_no_pr_refused` | does not apply | no `task merged-externally` command on the Go runner: it closes merged PRs itself |
| `test_not_merged_refused` | does not apply | upstream finishes only `MERGED` PRs; a closed one fails the run |
| `test_failing_hook_does_not_undo_close` | does not apply | no after-close hook; the check itself never undoes the close |
| `MergedExternallyOpenSquashTests` (four tests) | does not apply | squash on an open PR: see above |
| `HandMergeAcceptTests.test_off_by_default_leaves_the_task_in_review_with_its_drift_line`, `test_switch_takes_only_off_or_on` | does not apply | no switch (F5) |

## The judge's REJECT reasons are a rework brief

The judge is started with upstream's prompt plus a fork addendum (owner decision F7). The addendum makes every REJECT reason a rework brief: one string in `reasons` per blocking finding, with four parts on separate lines (**Where:**, **What breaks:**, **What correct looks like:**, **Proof:**). On a later round it lists the previous REJECT's reasons as RESOLVED, OPEN or DECLINED first. MERGE and HOLD are unchanged, and so is the verdict JSON: `reasons` stays a list of strings, and the runner passes each one to the session as a bullet with its lines intact.

- The addendum is `go/internal/hm/assets/fork/judge-rework-brief.md`, embedded by `fork_judge_prompt.go` (not upstream's asset list).
- At each judge start, `forkJudgePrompt` writes the file `fork-task-judge.md` next to upstream's prompt in the home: upstream's `task-judge.md` as upstream loads it (the home file, else the built-in copy), then the addendum. The judge is started with that file. If it cannot be written, the judge starts with upstream's prompt alone.
- Seams: S74 (`StartJudge`, `judge.go`) and S75 (`resumeSession`, `resilience.go`: only a judge's prompt changes there).
- Upstream's `roles/hivemill/task-judge.md` and its embedded copy are not edited. The Settings review page still shows upstream's prompt path; the addendum is added at start.
- Not ported: the Python brief's "PR comment URL" line. The Go runner's judge posts no review comment: its reasons go to the session.

| Old Python test (`tests/test_prompt_rules_review.py` on `main`) | New test | Note |
|---|---|---|
| `test_rework_brief_skill_names_every_part` | `TestForkJudgeAddendumNamesEveryPart` | four parts and RESOLVED, OPEN or DECLINED; not the PR comment URL (see above) |
| none | `TestForkJudgePromptFile` (upstream's prompt byte for byte then the addendum; a changed home prompt read again; built-in copy without one; an unwritable home gives upstream's path), `TestForkJudgeStartedWithTheBrief` (`StartJudge` and `resumeSession` launch with it), `TestForkJudgeBriefReachesTheSession` (a four-line reason parses and reaches the re-prompt intact) | |

## The merge gate per project, and the marks in the console

**Per project:** what a project's merges wait for, `projects.ci_gate`, which upstream reads (`ciMode`) but cannot set. `pr` reads GitHub's pull request checks, `none` tests on the box (its `gate_cmd`), and empty follows the factory's `judge_ci_gate`. A change applies to runs dispatched after it: a run keeps the mode it started with (`Run.CINone`). The factory value itself stays the owner's, with no setter, as upstream has it.

```
hivemill project ci-gate PROJECT pr|none|default   # the owner's only; a session role gets exit 3
```

In the console it is the group "Merge gate per project" on Settings, Fork: one row per project with its mode, the factory value it would follow, and a Save. The post (`/act/fork/project-gate`, fields `project`, `mode`, `csrf`) goes through upstream's sign-in, origin and token checks and is audited as `console.change`. Code: `go/internal/hm/fork_project_gate.go`, `go/cmd/hivemill/fork_ci_gate_cmd.go` (seam S76 in `cmdProject`).

**On the Task page** (`derived.gate`): the line "Code review: required" or "not required" comes from the run's last gate record; nothing is shown before the first gate. An amber "Merged by hand" chip comes from the `fork.hand_merge` event, with its reason when the merge was not verified. The trace shows that event as one readable line (seam S77 in `traceSummary`).

| Old Python test (`tests/test_web_settings.py` on `main`) | New test | Note |
|---|---|---|
| `MergeGatePage.test_group_lists_each_project_with_its_mode_and_no_run_yet` | `Fork.test.tsx` "merge gate per project: one row per project ..." | the Go runner shows no last gate run in this group |
| `MergeGatePage.test_refusals_run_nothing` | `TestForkProjectGatePost` (signed out 401, wrong token 403, bad mode 422: the mode unchanged) | |
| `MergeGateWrite.test_switch_to_local_and_back_leaves_the_row_as_it_was` | `TestForkProjectCIGateSet` (each mode read back; empty again for default); `TestForkProjectCIGateCmd` | |
| `MergeGatePage.test_a_database_without_the_gate_columns_shows_no_rows` | does not apply | `OpenSQLite` always adds `ci_gate` |
| `MergeGatePage.test_local_and_custom_commands_are_told_apart_and_custom_is_read_only`, `test_last_run_is_shown`, `test_query_count_does_not_grow_with_gate_runs` | does not apply | the Python line's gate commands and run history per project; on the Go runner `gate_cmd` is set with `hivemill project gate` |
| none | `TestForkGateDerived`, `TestForkGateTrace`, `GateMarks.test.tsx` (unverified hand merge: chip and reason; runner merge: no chip) | |
