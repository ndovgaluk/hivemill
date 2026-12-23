# Workspaces on the Go runner

The fork's workspace features on upstream's Go runner (area D of the port, HM-122). They cover **local task clones only**: clone-mode remote machines are not covered (the fork never had them there).

## Post-init

Right after upstream prepares a task clone (`Clone` in `go/internal/hm/run.go`, fresh or reused), the factory copies local files a build needs from the project's checkout into the clone. Before, an agent was asked to do it by hand.

```
hivemill config fork_postinit_files .env,.env.test,.tsr   # the default; empty turns the step off
```

Per file in the list:

- the checkout has no such file: skipped, silently;
- not a regular file (a symlink, a folder): skipped with a note, so nothing is followed out of the checkout;
- `git check-ignore` in the clone says it is **not ignored**: not created, with a note; a copy can never be committed;
- otherwise copied with its mode kept, over any older copy (through a temp file and a rename, so a symlink in the clone is replaced, never followed).

A failure never fails the clone; it is a note. The event `fork.postinit` names the files copied and skipped with the reason, never their content; a note is also printed on the run's output. The setting is checked when set: comma separated, each a path inside the checkout (no `..`, no leading `/`, no empty name). It is on Settings, Fork, group "Workspaces".

It runs for every caller of upstream's `Clone`: a task's start, a resumed session, the judge's and review's clones, and evaluation runs. The deny rules that keep sessions from reading these files are unchanged.

Code: `go/internal/hm/fork_postinit.go`; seam S78 in `docs/fork-seams.md`.

| Old Python rule (`worktree-postinit-rules.md` on `main`, prompt only) | New test |
|---|---|
| copy `.env`, `.env.test`, `.tsr` when ignored, keeping the mode | `TestForkPostInit` (`.env` copied with mode 0600) |
| not ignored: do not create it | `TestForkPostInit` (`.env.test` not created, its note in the event) |
| skip a file the source lacks | `TestForkPostInit` (`.env.test` removed from the checkout, the reused clone gets no error) |
| always over a reused copy | `TestForkPostInit` (the reused clone holds the newer `.env`) |
| at the end `git status --porcelain` lists none of them | `TestForkPostInit` |
| never print values | `TestForkPostInit` (neither event nor output holds the value) |
| none | `TestForkPostInit` (a symlinked `.tsr` is not followed; empty setting copies nothing); `TestForkPostInitSettingCheck` |

## Pool: release

Instead of removing a finished task's clone, the clean step can keep it for the next task of the same project, with its installed dependencies. **Off until you switch it on.**

```
hivemill config fork_pool on        # off (the default): ended clones are removed, as upstream does
hivemill config fork_pool_max 4     # free clones kept per project, 1 to 50
```

When upstream's clean step (`cleanWorktree` in `go/internal/hm/clean.go`) is about to remove an ended plain clone, all of upstream's keep rules have already run: open tasks, recent ended ones (`worktree_keep_h`), dirty trees, unsaved commits, busy directories, reserved work. The fork then keeps the clone when:

- the pool is on, the disk is not under pressure, and fewer than `fork_pool_max` clones of the project are free;
- it is a plain clone (`.git` is a directory, not a symlink) whose `origin` is the project checkout's `origin`.

The steps:

1. Reset: `fetch`, check out `origin/{base}` detached, `reset --hard`, `clean -f -d`. Ignored build folders stay on purpose: they make a reuse fast.
2. Remove the task's `.hivemill` files.
3. Drop the clone's trust entry and delete the task's merged branch in the project checkout, as upstream's removal does.
4. Move it to `worktrees/pool-{n}` and record it free (table `fork_pool`), with the event `fork.pool_released`.

Any failed step means upstream removes the clone as before; a failed git step is listed in the clean report's errors. The dry run lists "would keep in pool" and changes nothing.

`pool-*` entries of `worktrees/` are the pool's; upstream's rule for unknown entries never sees them. A free pooled clone is removed when the disk is under pressure or the pool is switched off. A `pool-*` folder without a row in `fork_pool` is removed too: a claim only uses rows. Event: `fork.pool_removed`.

Local clones only: clone-mode remote machines keep upstream's rules.


| Old Python test (on `main`) | New test | Note |
|---|---|---|
| `test_worktree_reuse_clean.py` `test_release_pools_clean_worktree_and_keeps_ignored_files` | `TestForkPoolRelease` | the ignored `node_modules` stays, the task's files and `.hivemill` go, HEAD at `origin/main` |
| `test_flag_off_removes_as_today` | `TestForkPoolNotPooled/off`; upstream's `TestCleanRemovesFinishedWorktree` unchanged | |
| `test_cap_and_trim_order` | `TestForkPoolNotPooled/full` | a clone beyond the cap is removed; the pooled one stays |
| `test_safety_verdicts_still_gate_pooling` | `TestForkPoolNotPooled/dirty` | upstream's keep rules run first |
| `test_dry_run_changes_nothing` | `TestForkPoolRelease` (dry run) | |
| `test_merged_clone_is_removed_not_flagged_with_flag_on` | `TestForkPoolRelease` | a merged clone is pooled and its merged branch deleted, as upstream's removal does |
| none | `TestForkPoolNotPooled/reset fails`, `TestForkPoolNotPooled/pressure`, `TestForkPoolRelease` (survives a walk; removed with the pool off) | |
| `test_claimed_row_never_removed`, `test_claimed_done_task_with_live_pane_kept`, `test_stale_claim_*` | HM-131 (claim) | claims are the next step |
| `test_locked_and_submodule_worktrees_not_pooled`, `test_forged_gitdir_*`, `test_no_git_dir_*`, `test_replace_ref_cannot_hide_gitmodules`, `test_t1` to `test_t12`, `test_symlinked_*`, `test_alert_*`, `test_reason_*` | do not apply | the Python line pooled linked worktrees (`.git` a file pointing at an admin dir, which can be forged); the Go runner's clones have a `.git` directory, and upstream's clean already refuses a `.git` that is not one |
| `test_worktree_reuse_config.py` `test_defaults_off`, `test_reuse_validation`, `test_pool_max_validation`, `test_table_on_fresh_init` | `TestForkPoolSettings` | |
| `test_migration_idempotent`, `test_state_dump_includes_table` | do not apply | the fork's tables are created with `CREATE TABLE IF NOT EXISTS` on every open; the Go runner has no state dump |

## Pool: claim

When a task starts (`Start`, the only caller that claims), the fork takes the oldest free pooled clone of the task's project before upstream's `Clone` runs:

1. The claim marks the row in one statement, so two starts never take the same clone.
2. The clone must still be there with a `.git` directory and the project's `origin`. If not, the row is dropped and `fork.pool_reuse_failed{path, reason}` is written. A clone with the wrong origin stays on disk; without its row, the next clean removes it.
3. The clone is moved to `worktrees/{goal}-{task}`, the path upstream's `Clone` computes. A `clone --shared` clone keeps working after the move: its alternates file holds the source repository's absolute path.
4. It is reset for the task: `fetch`, then `checkout -f -B {branch}` at `origin/{branch}` when the task pushed before, else at `origin/{base}`, then `reset --hard` and `clean -f -f -d`. Ignored build folders stay.
5. The row is deleted, and `fork.pool_reused{path, project, task, released}` is written. The task page's trace reads "reused the pooled clone pool-{n} (fork_pool on)".

The claim does nothing when the pool is off, nothing is free for the project, or `worktrees/{goal}-{task}` already exists. Any failure after the move removes the directory. In every case, upstream's `Clone` then runs as for any clone: its reuse branch (origin check, fetch, checkout, fast-forward), `prepareClone` (exclude, `.hivemill`, the pre-push hook), the trust entry, and the post-init files. A failed claim never stops a start; it only means a fresh clone.

Review, eval and revert clones are not claimed. Clone-mode remote machines keep upstream's rules.

**In the console:** the Machines page shows a "Workspace pool" card while the pool is on, with the free clones per project and the cap (`derived.pool`).

**Switching it on and emptying it:**

- On: `hivemill config fork_pool on`, or Settings, Fork, Workspaces.
- Off: `hivemill config fork_pool off`. The next `hivemill clean` removes every free pooled clone; claimed ones are never touched.
- Under disk pressure, `hivemill clean` removes free pooled clones even with the pool on, and pools nothing.

Code: `go/internal/hm/fork_pool.go`; seams S79, S80 and S81 in `docs/fork-seams.md`.

| Old Python test (`tests/test_worktree_reuse_spawn.py` on `main`) | New test | Note |
|---|---|---|
| `test_flag_off_makes_a_fresh_worktree` | `TestForkPoolClaimFallbacks/off` | the row stays free |
| `test_reuse_keeps_ignored_files_and_resets_branch`, `test_isolation_from_the_previous_task` | `TestForkPoolClaimStart` | the ignored folder stays, the untracked leftover goes, the task branch at `origin/main` |
| `test_per_worktree_leftovers_removed_and_hook_installed`, `test_consumers_see_the_claimed_path` | `TestForkPoolClaimStart` | the pre-push hook, the trust entry and `tasks.worktree` as for a fresh clone; `.hivemill` was already removed on release |
| `test_branch_already_exists_is_reset` | `TestForkPoolLifecycle` | `checkout -f -B` resets the branch |
| `test_broken_pool_dir_falls_back_to_fresh` | `TestForkPoolClaimFallbacks/vanished`, `/wrong origin` | |
| `test_task_clones_win` | the claim does nothing when `worktrees/{goal}-{task}` exists | upstream's reuse of its own clone wins |
| `test_claim_row_is_won_by_exactly_one`, `test_two_real_spawns_never_share_a_row` | `TestForkPoolClaimRace` (with `-race`) | |
| `test_claim_takes_the_write_lock`, `test_claim_inside_transaction_dies` | do not apply | one `UPDATE … RETURNING` statement, no explicit transaction |
| `Lifecycle.test_lifecycle` | `TestForkPoolLifecycle` | release in clean, claim for the next task, through upstream's `Clone` |
| `Guard.*`, `test_a_` to `test_d_`, `test_drop_keeps_*`, `test_pool_functions_touch_worktrees_only_through_the_choke_point`, `Crash.*`, `CapAndRealpath.*`, `test_nested_repo_and_sequencer_leftovers_removed` | do not apply | the Python line reused linked worktrees in place (forgeable `gitdir`, a shared repo config, a reset that could stop half-way); the Go runner moves a plain clone, and every claim failure ends in a fresh clone |
