# Fork features on the Go runner

The fork's features from its Python line (`main`), as they work in the React console on the Go runner (`port/go-runner`). One section per feature, then the table of the Python line's tests and the tests that replace them.

## Sidebar

The sidebar looks and behaves like the Python line's (HM-155):

- **Three groups with a heading each**, each item with a 16 px line icon: **Work** (Overview, Goals, Tasks, Board), **Insights** (Flow, Quality, Spend & tokens, Changelog), **System** (Machines, Settings). Exactly one item is marked as the page. The items come from upstream's own navigation (`nav.groups`, built from `PrimaryNav` and `SectionNav`), so a section upstream adds shows up in its group. The section links the sidebar shows are not repeated above the page; Investigate and Full history stay there. On the all-factories scope the sidebar keeps upstream's list.
- **Rows** are 30 px high with 13 px text, headings 11 px; the list entries are 12 px on a 16 px line, as main's `app.css`.
- **Resize:** drag the sidebar's right edge (200 to 480 px). Arrow keys move it by 16 px, Home and End jump to the limits, and a double click goes back to 240 px. The width is the factory setting `fork_sidebar_width` (Settings, Fork), so every browser starts at it. Signed out, or when the save is refused, the width is kept in this browser only (`localStorage` key `factory-nav-width`).
- **Theme:** chosen in Settings, Fork (`fork_theme`: Light, Dark or Gray, the default). No theme control is shown on other pages. A saved theme applies at once and is kept for the next start.

## Sidebar lists

The goal list hangs under **Goals** and the task list under **Tasks**: the goals and tasks that are moving, each one click away. Each entry starts with a status glyph in its tone (done, cancelled, blocked, in work, to do).

- **Goals:** the active goals, highest priority first (a goal without a priority comes last), then by id. Each entry shows its state, id and title, and a bar with "merged/total tasks". The first five are shown; the goal you are on is added when it is further down, and a "N more active" link opens the Goals page.
- Behind the **+** at the right end of the Goals row: the five done goals with the latest activity, then the three blocked or cancelled goals changed last. The **+** opens by itself when no goal is active or when the goal you are on is inside it.
- **Tasks:** the started tasks that are still open (the Tasks page's states Waiting on you, Working, Waiting on review, In CI and To merge), newest activity first; five shown, plus the one you are on, plus "N more in work". The second line names the goal, or "no goal". Behind the **+**: the three merged tasks updated last.
- The Tasks panel folds behind the chevron right after the word Tasks and stays closed until you open it; the **+** for finished tasks sits at the right end of the same row. Folding the panel also closes its **+**.
- The browser remembers each fold (`localStorage` keys `factory-nav-done-goals`, `factory-nav-done-tasks`, `factory-nav-tasks-panel`).

Where the Go runner differs from the Python line:

- Upstream's database records no close time for a goal. "Closed last" uses the goal's last activity: the newer of its own update and its tasks' last events.
- "In work" uses the Tasks page's states, which split the Python line's `in_progress` and `in_review` into the five above. A queued task has not started and is not listed.
- The lists cover the project chosen in the scope menu, not an org filter.
- An entry's accessible name leaves out an empty title (a task another machine ran has no title here).

Code: `go/internal/hm/fork_nav.go` builds `nav.lists` from the same reads as the Goals and Tasks pages, `fork_nav_groups.go` builds `nav.groups`, and `fork_settings_console.go` holds the width and theme settings; `web/app/src/layout/Sidebar.tsx`, `SidebarLists.tsx` and `navStyle.ts` (icons, glyphs, sizes) draw them.

## Console

Signed in (`hivemill console login` on the factory's machine, then the link it prints), the React console changes settings and answers the factory, as upstream's classic console does.

- **Settings:** every tab with forms (Limits, Projects, Agents, Review, Machines, Guardrails, Keys, Notifications) saves in place. A save shows its message in a toast and reads the page again; a value the server refuses stays in its field, marked with the reason; a change that needs a second look (an agent's model, for example) opens a dialog with what changes, and saves on confirm. **Sign out** ends the session.
- **Home inbox and a task's Decisions block:** answer a question (an offered answer or your own text), **Approve merge** a held run (a T3 hold asks to confirm first), or **Keep holding**. An answer that releases a build asks you to type `release build N`. If the hold changed since the page was drawn, the dialog says so and offers only **Back**, which reads the page again.
- **Users and sign-in** (`console_sign_in` on): a username and password before any page, two roles (admin, super admin; only a super admin manages users on Settings, Users), "Keep me signed in", lockout after five wrong passwords and per-address limits. Setup and limits: [fork-console-auth.md](fork-console-auth.md).
- Signed out, every control is hidden and the page says how to sign in. A session that ended while the page was open shows the sign-in hint on the next save.

Where the Go runner differs from the Python line: the writes are upstream's console handlers (session, form token, origin checks, audit), reached by one seam that answers in JSON (`docs/fork-console-api.md` "Writes", [ADR fork-0001](adr/fork-0001-console-json-answers.md)). Code: `go/internal/hm/fork_post_json.go`; `web/app/src/lib/submit.ts`, `lib/writes.tsx`, `lib/acts.tsx`.

## Taskosaur

When a goal or a task is linked to a Taskosaur key (`hivemill tsr link`, `docs/fork-taskosaur.md`), the console shows the key as a small chip with a copy button:

- **Where:** next to the goal's title on the goal screen (after a "TSR" label) and in the Goals list; next to the task in the task screen's header, on board cards, in Home's running and look rows, and in changelog entries.
- **Link:** with the Taskosaur web address set (`hivemill config tsr_web_url https://...`), the chip opens the task in Taskosaur in a new tab. Without it, the key is plain text and still copies.
- **Copy:** the button copies the key and shows a check mark for 1.5 s.
- **Taskosaur card** on the goal screen: the story key, each linked child task with the state of the Hivemill task it belongs to, and a hint when the web address is not set. Fix rounds per child are not shown yet: they come with the story engine.
- A goal or task without links shows nothing extra.

## Old tests and their replacements

| Python test (`main`) | Replaced by | Note |
|---|---|---|
| `tests/test_web_shell.py` `test_in_work_under_tasks_and_done_under_the_plus` | `TestForkNavLists` (tasks in work, merged tasks); `SidebarLists.test.tsx` "the chevron after Tasks folds the panel …" | |
| `test_the_current_task_stays_in_the_list_when_further_down` | `TestForkNavLists` (current task kept) | |
| `test_the_task_panel_folds_behind_a_chevron_closed_by_default` | `SidebarLists.test.tsx` "the chevron after Tasks folds the panel, closed by default, and folding closes its +" | |
| `test_open_when_nothing_in_work_and_no_plus_without_done` | `SidebarLists.test.tsx` "the current goal or task forces its list open" | the default-open rule without a current item has no vitest case since HM-155 (owner rule: only the vital UI cases) |
| `test_org_filter_and_current_task` | `TestForkNavLists` (current task) | no org filter on the Go runner: the project scope applies |
| `test_query_count_does_not_grow_with_tasks` | none | the lists reuse the Work pages' reads; no query of their own |
| `test_plus_lists_stopped_goals_after_the_done_ones` | `TestForkNavLists` (stopped goals) | |
| `test_only_three_stopped_goals_and_plus_open_with_only_a_blocked_goal` | `TestForkNavLists` (stopped goals, three) | the + opening by itself has no vitest case since HM-155 |
| `test_five_active_goals_and_a_more_row` | `TestForkNavLists` (five shown, "more" count) | |
| `test_only_active_goals_with_the_goals_page_indicators` | `TestForkNavLists` (a proposed goal is not listed, accessible names with progress) | |
| `test_plus_lists_the_five_done_goals_closed_last_newest_first` | `TestForkNavLists` (done goals, five, last activity first) | |
| `test_done_goals_open_by_themselves_when_no_goal_is_active` | none since HM-155 | the rule is unchanged in `GoalsItem`; no vitest case (owner rule: only the vital UI cases) |
| `test_no_done_goal_no_plus_and_no_goals_no_lists` | `TestForkNavLists` (empty factory) | |
| `test_current_goal_is_marked_and_a_done_one_opens_the_list` | `TestForkNavLists` (current goal); `SidebarLists.test.tsx` "the current goal or task forces its list open" | |
| `test_statement_count_does_not_grow_with_goals` | none | as for tasks: no reads of its own |
| `test_page_without_shell_data_has_no_goal_lists` | `TestForkNavGroups` (no groups on the all-factories scope) | the hub sends no `lists` and no `groups` |
| `test_phone_navs_are_unchanged` | none | the React console has no phone tab bar yet |
| `tests/test_web_tsrlinks.py` `test_goal_page_header_and_card_link_the_story_and_children_in_a_new_tab` | `Goals.test.tsx` "Taskosaur card lists the story and each child"; `TsrChip.test.tsx` "with a web address the chip is a link ..." | |
| `test_goals_list_row_shows_the_story_key` | `TestForkTsrDerived` (links on `/goals`) | the row draws `TsrChips` from the same `derived.tsr` |
| `test_without_the_address_the_keys_are_plain_text` | `TsrChip.test.tsx` "without a web address the chip is plain text" | |
| `test_a_goal_that_is_no_story_run_shows_no_key_and_no_card` | `Goals.test.tsx` "a goal without links shows no card and no chip" | |
| `test_the_link_needs_no_recorded_place` | `TsrChip.test.tsx` "with a web address ..." | the link is address + /tasks/ + key, nothing else |
| `test_every_key_is_a_chip_with_a_copy_button_for_that_key` | `TsrChip.test.tsx` "the copy button has an accessible name with the key" | |
| `test_without_the_address_the_chip_still_copies` | `TsrChip.test.tsx` "copy falls back when the Clipboard API is missing" (rendered without an address) | |
| `test_copy_js_copies_the_chip_key` | `TsrChip.test.tsx` "copy button writes the key to the clipboard and shows a check mark ..." | |
| `test_the_address_must_be_http_or_https` | `TestForkTsrDerived` (a stored non-http address is not sent); `TestForkTsrWebURLConfig`; `TsrChip.test.tsx` "without a web address ..." (a `javascript:` address) | |

## Settings

The fork's own settings have their own tab "Fork" in Settings. Each one shows what it does, its current value and its default; once you are signed in to the console you can change it there, and the value is checked by the same rule that `hivemill config` uses, so the console and the command line can never disagree. Each change is logged in the audit. Below them, the seven Automation switches of the Python line are listed with what the Go runner does instead, since they have no switch any more. Details: `docs/fork-settings.md`.

| Old Python test (`tests/test_web_settings.py`) | New test | Note |
|---|---|---|
| `test_sidebar_links_settings_and_page_lists_worktree_group_first` | `Fork.test.tsx` "replaced switches group ...; the tab is current"; `TestForkSettingsGet` (the fork tab in `derived.settings.tabs`) | the worktree group is upstream's; the fork tab comes last |
| `test_loopback_page_has_forms_lan_page_has_commands_only` | `Fork.test.tsx` "signed out: controls disabled, the CLI command shown ..." | on the Go runner the line is signed in or not, not loopback or LAN |
| `test_api_json_never_carries_the_form_token` | `TestForkSettingsGet` (no token signed out) | |
| `test_rejects_on_lan_bind` | `TestForkSettingsPostRefused` (signed out 401) | upstream's sign-in replaces the bind check |
| `test_rejects_without_or_with_foreign_origin` | `TestForkSettingsPostRefused` (cross-origin 403) | |
| `test_rejects_missing_or_wrong_token` | `TestForkSettingsPostRefused` (wrong token 403) | |
| `test_rejects_bad_body` | upstream's 64 KiB cap and `ParseForm` in `console()` | not the fork's code |
| `test_rejects_unknown_key_and_empty_value` | `TestForkSettingsPostRefused` (unregistered 403); `TestForkCheckSetting` (empty) | |
| `test_other_methods_and_paths_stay_405` | upstream's router | not the fork's code |
| `test_automation_group_lists_the_six_switches_with_their_options` | `TestForkSettingsGet` (seven replaced rows); `Fork.test.tsx` "replaced switches group lists seven rows" | the switches are replaced, read-only |
| `test_hand_merge_row_says_it_bypasses_the_gate_and_offers_off_and_on` | area C | merge gate |
| `test_lan_page_shows_commands_for_the_automation_group` | `Fork.test.tsx` "signed out: ... the CLI command shown for each row" | |
| `test_api_json_lists_the_options` | `TestForkSettingsGet` (groups, values); `Fork.test.tsx` "each row shows ... a select with the option labels" | |
| `test_rejects_a_value_the_page_does_not_offer_and_runs_nothing` | `TestForkSettingsPostRefused` (choice outside the options: 422, nothing stored or audited) | |
| `test_valid_value_accepts_exactly_what_the_page_offers` | `TestForkCheckSetting` | |
| `test_nothing_runs_when_a_check_fails` | `TestForkSettingsPostRefused`, `TestForkSettingsPostIntRefused` | |
| `test_valid_change_is_written_by_the_cli_and_logged` | `TestForkSettingsPostSaves` (stored, `console.change` with old and new) | saved through `SetCfg`, not a CLI subprocess |
| `test_automation_choice_is_written_by_the_cli_and_shown_by_its_label` | `TestForkSettingsPostSaves`; `Fork.test.tsx` "signed in: Save posts key and value with the token" | |
| `test_coder_self_review_off_is_saved_and_other_values_are_refused` | none | `coder_self_review` is not a fork setting on the Go runner |
| `test_value_the_cli_refuses_is_reported_and_not_written` | `TestForkConfigUsesTheForkValidator`; `Fork.test.tsx` "422 shows the error under the row ..." | |
| `MergeGatePage`, `MergeGateWrite` (all) | area C: `docs/fork-gates.md` | merge gate |

## Flow

Each task and goal has a flow view: a diagram of the steps it went through (session, gate, CI, judge, merge) with the time spent in each and the waits between them, a timeline, and every event, including the instructions an agent got. It sits on the task and goal pages, under the head; the session page links to it with the session selected. On the Go runner the data comes from the event log, so there are no message or verdict tables and some numbers stay unknown. Details: `docs/fork-flow.md`.

## Gates

The code-review step of a session is optional, off by default (`hivemill config fork_code_review on` brings back upstream's rule); the session still writes its findings file and the gate's other checks, CI and the judge still decide. In local CI mode a merge no longer waits for a GitHub run on main that is still pending; a failed or unreadable one still holds. A pull request merged by hand on GitHub is recorded and checked against main: you get one alert when the check fails, and the task closes all the same. The judge writes each reject reason as a rework brief. Each project's merge gate (GitHub checks, local tests, or the factory value) is set on Settings, Fork or with `hivemill project ci-gate`, and a task page shows the hand-merge mark and whether the code review was required. Details and every old test with its new one: `docs/fork-gates.md`.

## Workspaces

A new task clone gets the files listed in `fork_postinit_files` (by default `.env`, `.env.test` and `.tsr`) copied from the project checkout, when git ignores them there. With `fork_pool on`, an ended clean clone is reset and kept for the project's next task, with its installed dependencies, up to `fork_pool_max` free clones per project; a new task takes one before a fresh clone is made, and the Machines page shows the pool. Off by default. Details and every old test with its new one: `docs/fork-workspaces.md`.

## Boss and alerts

You get an alert when the boss cannot be woken (at once when its terminal is gone, after 15 minutes when it is busy or a line is half typed), and when boss work stays unanswered (three deliveries without an answer, or an hour open). Each alert comes once per episode. Open alerts show in the console: a banner on every screen and a list on Home, with the boss's wake state. Upstream's own wake, draft detection and question digest are kept as they are. Details and every old test with its new one: `docs/fork-boss-alerts.md`.

## Stop and pause

You can pause one goal: its running agents stop, their branches and pull requests stay, and nothing of the goal starts until you resume it. Resuming restarts exactly the work that was stopped, on the same branches, without counting a retry. Stopping a goal ends it for good: its open tasks are cancelled and any open pull request is listed for you, never closed. Restarting a goal from scratch files a new goal with the same text after stopping the old one and closing its pull requests (branches kept); it is refused once anything of the goal is merged. The director may do this too; the boss only when it quotes you; the planner never. Details: `docs/fork-stop-and-pause.md`.

| Old Python test (`tests/test_goal_controls.py`) | New test | Note |
|---|---|---|
| `test_pause_holds_the_goal_and_stops_its_agents_only` | `TestForkGoalPauseResume` (this goal's run stopped, the other goal's still working, the hold recorded) | |
| `test_a_paused_goal_refuses_a_start_and_another_goal_does_not` | `TestForkGoalPauseResume` (not dispatched; set active refused); `TestForkGoalControlRoles` (goal status active refused for owner, planner, boss) | |
| `test_resume_clears_the_hold_and_starts_are_accepted_again` | `TestForkGoalPauseResume` (ready again, retry count unchanged, old branch) | |
| `test_the_tick_skips_a_held_goal_and_goes_on` | `TestForkGoalPauseResume` (the queue skips the paused goal's task) | upstream's dispatch skips a blocked goal |
| `test_resume_of_a_goal_that_is_not_paused_is_refused` | `TestForkGoalPauseResume` (second resume); `TestForkGoalStop` (resume of a stopped goal) | |
| `test_stop_holds_cancels_and_lists_the_open_pr` | `TestForkGoalStop` | the open tasks are cancelled too |
| `test_a_lead_or_worker_may_not_and_the_director_may` | `TestForkGoalControlRoles` (director accepted, planner refused, boss with words only) | lead and workers: upstream's role gate |

You can also halt the whole factory at once: new work stops, every running agent stops, and the planner and the boss chat close. Nothing can start again by another route until you run start, which brings back exactly what was running before, without counting retries. Only you can run either command.

| Old Python test (`tests/test_halt.py`) | New test | Note |
|---|---|---|
| `test_halt_stops_every_agent_and_sets_the_switch` | `TestForkHaltAndStart` (both runs stopped, drain on, planner off, record) | |
| `test_a_pane_that_does_not_close_is_still_closing_exit_1_and_the_tick_retries` | none | a stop that fails is reported with exit 1 (`forkStepFailed`); upstream's `Stop` has no "still closing" state |
| `test_halt_and_start_are_refused_to_agents` | `TestForkHaltOwnerOnly` (director, boss with and without words, planner) | |
| `test_only_the_owner_sets_the_switch_through_config` | none | the halt is a fork table row, not a config key |
| `test_spawn_is_refused_for_every_role` | `TestForkHaltRefusesStarts`; `TestForkHaltAndStart` (every start refused) | the Go runner has no spawn command: these are its starts |
| `test_judge_is_refused` | `TestForkHaltAndStart` (drain on: no new run) | upstream's judge starts from a run's pass |
| `test_the_tick_starts_wakes_and_nudges_nobody` | `TestForkHaltAndStart` (a daemon start revives nobody) | |
| `test_start_clears_the_halt_and_spawn_is_accepted_again` | `TestForkHaltAndStart`; `TestForkHaltRefusesStarts` (accepted after start); `TestForkHaltRefusesApprovedResume` | |
| `test_spawn_is_accepted_when_not_halted` | `TestForkHaltRefusesStarts` (after start) | |

The same controls are in the console: an Urgent stop button at the top of every screen, a banner on every screen while the factory is halted with a Start again button, and Pause, Resume and Stop on a goal's screen, each asking you first and listing what will stop. They need you signed in; otherwise the commands are shown.

| Old Python test (`tests/test_web_halt.py`) | New test | Note |
|---|---|---|
| `test_button_on_every_page_on_loopback_and_absent_on_a_lan_bind` | `Control.test.tsx` "is in the top bar signed in, absent signed out" | the console's sign-in replaces the loopback bind |
| `test_button_links_to_a_confirm_page_with_the_form_and_the_count` | `Control.test.tsx` "opens the server's confirm with the running count and an editable reason"; `TestForkControlPostConfirmAndRun` | |
| `test_halted_banner_on_every_page_with_reason_and_closing_count` | `Control.test.tsx` "shows on every screen while halted" | |
| `test_no_banner_while_running` | `Control.test.tsx` "no banner while running" | |
| `test_post_halt_refused_without_token_from_another_origin_or_on_lan` | `TestForkControlPostRefusals` | signed out 401 instead of the LAN case |
| `test_post_halt_with_the_token_runs_factory_halt_with_the_reason` | `TestForkControlPostConfirmAndRun` | |
| `test_post_halt_then_start` | `TestForkControlPostConfirmAndRun`; `Control.test.tsx` "Start again posts the start" | |

| Old Python test (`tests/test_web_goal_controls.py`) | New test | Note |
|---|---|---|
| `test_an_active_goal_links_pause_and_stop_and_holds_no_form` | `Control.test.tsx` "an active goal offers Pause and Stop" | |
| `test_each_action_is_confirmed_on_the_control_page` | `TestForkControlPostConfirmAndRun` (stop answers a confirm and runs nothing) | resume needs no confirm |
| `test_a_paused_goal_says_so_and_offers_resume` | `Control.test.tsx` "a paused one says so and offers Resume and Stop" | |
| `test_a_closed_goal_has_no_controls_and_a_lan_bind_shows_commands` | `Control.test.tsx` "a closed goal has none; signed out the commands show" | |
| `test_stop_confirmation_lists_the_agents_and_open_prs` | `TestForkControlPostConfirmAndRun` | |
| `test_post_refused_without_token_from_another_origin_on_lan_or_with_a_bad_action` | `TestForkControlPostRefusals` | |
| `test_post_with_the_token_runs_the_command_and_comes_back_to_the_goal` | `TestForkControlPostConfirmAndRun`; `Control.test.tsx` (Pause posts goal and action) | |
| `test_pause_then_resume` | `TestForkGoalPauseResume`; `TestForkControlPostConfirmAndRun` (pause from the console) | |

## Story runs (area I)

A Taskosaur story can be built child by child by the fork's story-run engine, its own binary `hivemill-workflow` with
its own database: one builder session works through the children, a read-only reviewer checks each child, and the
story finishes through a pull request (upstream's gate, CI, judge and merge), or with the project's tests here and a
direct landing, or with a direct landing without tests. Off by default (Settings, Fork, "Workflow engine"); a timer
runs it every minute once `systemd/install.sh` has installed it. Pausing, stopping or halting holds the engine's runs
and ends their sessions; resuming continues where each run was. Details, commands, incidents and what to do for each:
`docs/workflow-engine.md`. The console shows a run on its goal page: a "Story run" card, and in the Flow section the
engine's diagram for its workflow and finish, the children with their Taskosaur chips, and the incidents as timeline
marks (`docs/fork-flow.md`, "Story-run workflows").

## Price limits (story HM-2)

No work starts without an estimated Taskosaur task; a run's limit is the price of its Taskosaur size (a story is
measured as a whole) and reaching it holds the run with a question; at most 4 judge rounds, and the boss is asked when
a reason repeats; the real price goes back to Taskosaur and shows on the Task and Goal pages. Details:
[fork-price-limits.md](fork-price-limits.md).


## Project filter (story DVDG-540)

Upstream's console already scopes every page by `?project=` (`page.PFilter`): Home, Board, Tasks, Goals, Flow,
Quality, Spend and Changelog are filtered on the server, and every nav and in-page link keeps the value. The fork adds
the missing control: a "Project" picker in the React console's top bar (`web/app/src/layout/ProjectPicker.tsx`) with
All projects plus every project the factory reports, the current one selected, which opens the same page in that
project. Goal rows also show their project. Upstream adds an unknown `?project=` value to the list instead of dropping it;
that is kept as upstream ships it.
