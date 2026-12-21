# Fork features on the Go runner

The fork's features from its Python line (`main`), as they work in the React console on the Go runner (`port/go-runner`). One section per feature, then the table of the Python line's tests and the tests that replace them.

## Sidebar lists

Under **Work** in the sidebar, every page shows the goals and tasks that are moving, each one click away.

- **Goals:** the active goals, highest priority first (a goal without a priority comes last), then by id. Each entry shows its state, id and title, and a bar with "merged/total tasks". The first five are shown; the goal you are on is added when it is further down, and a "N more active" link opens the Goals page.
- Behind the **+** under the goals: the five done goals with the latest activity, then the three blocked or cancelled goals changed last. The **+** opens by itself when no goal is active or when the goal you are on is inside it.
- **Tasks:** the started tasks that are still open (the Tasks page's states Waiting on you, Working, Waiting on review, In CI and To merge), newest activity first; five shown, plus the one you are on, plus "N more in work". The second line names the goal, or "no goal". Behind the **+**: the three merged tasks updated last.
- The Tasks panel is folded behind its heading and closed until you open it. Folding it also closes its **+**.
- The browser remembers each fold (`localStorage` keys `factory-nav-done-goals`, `factory-nav-done-tasks`, `factory-nav-tasks-panel`).

Where the Go runner differs from the Python line:

- Upstream's database records no close time for a goal. "Closed last" uses the goal's last activity: the newer of its own update and its tasks' last events.
- "In work" uses the Tasks page's states, which split the Python line's `in_progress` and `in_review` into the five above. A queued task has not started and is not listed.
- The lists cover the project chosen in the scope menu, not an org filter.
- An entry's accessible name leaves out an empty title (a task another machine ran has no title here).

Code: `go/internal/hm/fork_nav.go` builds `nav.lists` from the same reads as the Goals and Tasks pages; `web/app/src/layout/SidebarLists.tsx` draws them.

## Old tests and their replacements

| Python test (`main`) | Replaced by | Note |
|---|---|---|
| `tests/test_web_shell.py` `test_in_work_under_tasks_and_done_under_the_plus` | `TestForkNavLists` (tasks in work, merged tasks); `SidebarLists.test.tsx` "lists the server's entries under their names" | |
| `test_the_current_task_stays_in_the_list_when_further_down` | `TestForkNavLists` (current task kept) | |
| `test_the_task_panel_folds_behind_a_chevron_closed_by_default` | `SidebarLists.test.tsx` "the tasks panel is closed by default and shows N more", "folding the tasks panel closes its + and stores both" | |
| `test_open_when_nothing_in_work_and_no_plus_without_done` | `SidebarLists.test.tsx` "nothing to list draws no task panel", "the + is open when nothing is active or the current goal is inside" | |
| `test_org_filter_and_current_task` | `TestForkNavLists` (current task) | no org filter on the Go runner: the project scope applies |
| `test_query_count_does_not_grow_with_tasks` | none | the lists reuse the Work pages' reads; no query of their own |
| `test_plus_lists_stopped_goals_after_the_done_ones` | `TestForkNavLists` (stopped goals) | |
| `test_only_three_stopped_goals_and_plus_open_with_only_a_blocked_goal` | `TestForkNavLists` (stopped goals, three); `SidebarLists.test.tsx` "the + is open when nothing is active …" | |
| `test_five_active_goals_and_a_more_row` | `TestForkNavLists` (five shown, "more" count) | |
| `test_only_active_goals_with_the_goals_page_indicators` | `TestForkNavLists` (a proposed goal is not listed); `SidebarLists.test.tsx` (accessible names with progress) | |
| `test_plus_lists_the_five_done_goals_closed_last_newest_first` | `TestForkNavLists` (done goals, five, last activity first) | |
| `test_done_goals_open_by_themselves_when_no_goal_is_active` | `SidebarLists.test.tsx` "the + is open when nothing is active or the current goal is inside" | |
| `test_no_done_goal_no_plus_and_no_goals_no_lists` | `TestForkNavLists` (empty factory); `SidebarLists.test.tsx` "nothing to list draws no task panel" | |
| `test_current_goal_is_marked_and_a_done_one_opens_the_list` | `TestForkNavLists` (current goal); `SidebarLists.test.tsx` (current marked, + forced open) | |
| `test_statement_count_does_not_grow_with_goals` | none | as for tasks: no reads of its own |
| `test_page_without_shell_data_has_no_goal_lists` | `SidebarLists.test.tsx` "an envelope without lists draws none" | the hub sends no `lists` |
| `test_phone_navs_are_unchanged` | none | the React console has no phone tab bar yet |
