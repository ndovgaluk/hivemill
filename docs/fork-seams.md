# Fork seams

This fork keeps its own code in its own files (`fork_*.go` or its own packages), so a weekly merge of upstream applies cleanly. Where the fork must change a file that upstream owns, the change is a seam: as small as it can be, listed in the table below, and pinned by `TestForkSeamsPresent` (`go/internal/hm/fork_seams_test.go`), which fails when a listed line is missing from its file. A merge that drops a seam therefore fails the tests instead of silently losing the fork's change. Add a row with every new seam; remove a row only together with its seam.

| Id | File | Line | Why |
|---|---|---|---|
| S1 | `go/internal/citools/tier/doc_contracts_test.go` | `if rel == "demo" \|\| rel == "knowledgebase" {` | The fork's session notes in `docs/knowledgebase` are not feature docs and are not linked from the docs index. |
| S2 | `roles/settings/coder.json.in` | `"Edit(/@FACTORY_LIVE_HOME@/.tsr)",` | The coder may not edit the fork's top-level entries (`.tsr`, `.pi`, `CLAUDE.md`, `workflows`, `worktree-postinit-rules.md`, `THIRD_PARTY_TASKOSAUR_LICENSE.md`, `scripts`) in the live checkout. The block is one run of lines under the S2 line in each of S2 to S5; a new top-level tracked entry gets its two lines there in all four files, or `TestLiveCheckoutTrackedEntries` fails. |
| S3 | `roles/settings/qa.json.in` | `"Edit(/@FACTORY_LIVE_HOME@/.tsr)",` | QA may not edit the fork's top-level entries in the live checkout. |
| S4 | `roles/hivemill/task.json.in` | `"Edit(/@FACTORY_LIVE_HOME@/.tsr)",` | The runner's task session may not edit the fork's top-level entries in the live checkout. |
| S5 | `go/internal/hm/assets/task.json.in` | `"Edit(/@FACTORY_LIVE_HOME@/.tsr)",` | The embedded copy of S4, made by `go generate ./internal/hm/`. |
| S6 | `docs/README.md` | `- [fork-seams.md](fork-seams.md): every line this fork changes in an upstream file, pinned by a test.` | Links this page from the docs index, as the docs index test requires. |
| S7 | `go/internal/hm/obs_http.go` | `return serveForkAsset(w, req)` | The console's asset switch hands every other path to the fork's asset handler (`fork_assets.go`). |
| S8 | `go/internal/hm/obs_http.go` | `h.Set("Content-Security-Policy", forkCSP)` | The console's policy is the fork's constant `forkCSP` (`fork_assets.go`): own script and fetches from the console's origin, inline styles for the copied kit, no inline script. |
| S9 | `go/internal/hm/obs_design_test.go` | `const obsCSP = forkCSP` | Upstream's policy constant in its tests is the fork's policy. |
| S30 | `docs/design/obs-ui.md` | `**Fork: script.** This fork does not keep principle 7 (owner decision of 2026-12-21).` | States in upstream's design doc that the fork allows its own script and React, and names the test. |
| S32 | `docs/README.md` | `- [fork-ui.md](fork-ui.md): the fork's React part of the console (web/app), its build and the committed bundle.` | Links the fork UI page from the docs index, as the docs index test requires. |
| S33 | `THIRD_PARTY.md` | `## Taskosaur UI kit (fork console)` | Names the Taskosaur files copied into `web/app`, their licence and the packages added. |
| S34 | `go/internal/hm/obs_http.go` | `if forkPageJSON(w, req, p, code) {` | renderObs: a page JSON request gets the envelope instead of the HTML (fork_page_json.go). |
| S35 | `go/internal/hm/obs_http.go` | `if forkPageJSON(w, req, p, http.StatusInternalServerError) {` | loadFail: a page whose data did not load answers the envelope too. |
| S36 | `go/internal/hm/obs_http.go` | `if w, req = forkPageRequest(w, req, s.consoleDir(), s.now(), s.forkNav); req == nil {` | ServeHTTP: a request under /api/fork/v1/page (or a settings page asking for JSON) is routed as its page; `s.forkNav` builds the sidebar lists (`fork_nav.go`). |
| S37 | `go/internal/hm/obs_hub.go` | `if w, req = forkPageRequest(w, req, "", s.hub.now(), nil); req == nil {` | hubServer.ServeHTTP: the same for the hub-only server, never signed, no sidebar lists. |
| S38 | `docs/README.md` | `- [fork-console-api.md](fork-console-api.md): the fork console's page JSON: one twin per console page, its envelope and rules.` | Links the fork's page JSON doc. |
| S39 | `go/internal/hm/obs_http.go` | `if forkShell(w, req) {` | ServeHTTP: a browser navigation to a console page gets the React shell (fork_shell.go); since HM-168 there is no classic switch. |
| S40 | `go/internal/hm/obs_hub.go` | `if forkShell(w, req) {` | hubServer.ServeHTTP: the same for the hub-only server. |
| S41 | `go/internal/hm/obs_console.go` | `w, req = forkPostRequest(w, req, s.consoleDir(), s.now(), s.forkNav)` | console: a console post that asks for JSON gets a JSON answer instead of a redirect or a page (fork_post_json.go); a plain form post is unchanged. |
| S42 | `docs/README.md` | `- [adr/fork-0001-console-json-answers.md](adr/fork-0001-console-json-answers.md): the fork's decision to answer console posts in JSON.` | Links the fork's ADR on console writes. |
| S43 | `docs/README.md` | `- [fork-taskosaur.md](fork-taskosaur.md): the fork's optional Taskosaur connection on the Go runner.` | Links the fork's Taskosaur doc. |
| S44 | `go/internal/guard/retro.go` | `if retroRolesGlob(t, false) \|\| retroRolesGlob(pyRealpath(t), false) {` | retroRolesPath: a glob path is also matched with its linked prefix resolved, because the live homes are stored resolved; a redirect into a role file through a linked factory home was let through (HM-154). |
| S45 | `go/internal/hm/store.go` | `if err := forkCreateTables(db, schema); err != nil { // seam S45: the fork's tables and columns (fork_tsr.go)` | OpenSQLite: the fork's tables (`fork_tsr_links`, fork_tsr.go) are created with upstream's schema, if missing, and the estimate columns added to an older `fork_tsr_links` ([HM-148]). |
| S46 | `go/internal/hm/store.go` | `if err := checkForkCfg(key, &value); err != nil {` | SetCfg: a registered fork setting is checked and normalised by `ForkCheckSetting` (fork_settings.go), for the console and `hivemill config` alike. |
| S47 | `go/cmd/hivemill/main.go` | `case "tsr": // the owner's Taskosaur commands (fork_tsr_cmd.go), owner only` | Main: `hivemill tsr ...` (fork_tsr_cmd.go). |
| S48 | `go/cmd/hivemill/docs_commands_test.go` | `if rel, _ := filepath.Rel(docs, path); rel == "releases" \|\| rel == "adr" \|\| forkDocsSkip(rel) {` | TestDocsCommandsAndRolesExist skips docs/knowledgebase only (dated notes of the Python line); `TestForkDocsSkipOnlyKnowledgebase` pins the skip to that folder. |
| S49 | `go/cmd/hivemill/main.go` | `"waste [--since 24h] [--json] [--alert]" + forkUsage` | Main's usage text lists the fork's commands (`forkUsage`, fork_tsr_cmd.go). |
| S50 | `go/internal/hm/obs_console.go` | `Fork       *forkSettingsPage  // /settings/fork (fork_settings.go)` | consoleView carries the fork settings page model. |
| S51 | `go/internal/hm/obs_console.go` | `if s.forkSettingsPost(w, req, sess) {` | console(): POST /settings/fork, after upstream's origin, session and token checks. |
| S52 | `go/internal/hm/obs_console.go` | `if s.forkSettingsGet(w, req, cv) {` | console(): GET /settings/fork. |
| S53 | `docs/README.md` | `- [fork-settings.md](fork-settings.md): the fork's own settings: registry, one check, the Fork settings page.` | Links the fork settings doc. |
| S54 | `go/internal/hm/store.go` | `if err := s.forkGoalHeld(id, status); err != nil { // seam S54: a held goal is not set active (fork_holds.go)` | SetGoalStatus refuses to set a paused or stopped goal active, for every caller; only `goal resume` lifts the hold. |
| S55 | `go/cmd/hivemill/admin.go` | `case forkGoalPause, forkGoalResume, forkGoalStop, forkGoalReset: // seam S55: the fork's goal controls (fork_goal_cmd.go)` | cmdGoal: `goal pause|resume|stop|restart`. |
| S56 | `go/cmd/hivemill/planner_cmd.go` | `if forkGoalControl(args) { // seam S56: the goal controls are never the planner's (fork_goal_cmd.go)` | plannerMay: the planner may run other goal commands, never the controls. |
| S57 | `go/cmd/hivemill/boss_cmd.go` | `if need := forkBossOwnerOnly(args); need != "" { // seam S57: goal pause|resume|stop (fork_goal_cmd.go)` | bossOwnerOnly: the boss runs a goal control only with the owner's words. |
| S58 | `go/cmd/hivemill/boss_cmd.go` | `case forkGoalCmd0: // seam S58: the words name the goal and the control (fork_goal_cmd.go)` | ownerWordsFit: the quoted words name the goal and ask for this control. |
| S59 | `go/cmd/hivemill/admin.go` | `"goal approve G-001 --tasks T-1,T-2 --words 'OWNER WORDS' (the owner's standing approval of a T3 chain)" + forkGoalUsage` | The goal usage text lists the controls. |
| S60 | `docs/README.md` | `- [fork-stop-and-pause.md](fork-stop-and-pause.md): pause, resume and stop a goal; halt and start the factory.` | Links the stop and pause doc. |
| S61 | `go/internal/hm/resilience.go` | `if err := r.forkHaltedErr(); err != nil && !on { // seam S61: drain stays on while the factory is halted (fork_halt.go)` | SetDrain: drain off is refused while halted (`hivemill resume`, the owner-approved `resume` proposal). |
| S62 | `go/internal/hm/project_drain.go` | `if err := r.forkHaltedErr(); err != nil && !on { // seam S62: drain stays on while the factory is halted (fork_halt.go)` | SetProjectDrain: `resume --project` is refused while halted. |
| S63 | `go/internal/hm/planner.go` | `if err := r.forkHaltedErr(); err != nil { // seam S63: refused while the factory is halted (fork_halt.go)` | PlannerStart: `planner start` and the console's agent start are refused while halted. |
| S64 | `go/internal/hm/boss.go` | `if err := r.forkHaltedErr(); err != nil { // seam S64: refused while the factory is halted (fork_halt.go)` | BossStart: `boss start` and the console's agent start are refused while halted. |
| S65 | `go/internal/hm/retry.go` | `if err := r.forkHaltedErr(); err != nil { // seam S65: refused while the factory is halted (fork_halt.go)` | retryTaskH: `task retry`, `task requeue` and the automatic retry after a budget extension are refused while halted. |
| S66 | `go/cmd/hivemill/main.go` | `case forkHaltCmd0, forkStartCmd0: // seam S66: the owner's halt and start (fork_halt_cmd.go)` | Main: `hivemill halt` and `hivemill start`. |
| S67 | `go/internal/hm/obs_console.go` | `if s.forkControlPost(w, req, sess) { // seam S67: /act/fork/* stop controls (fork_control_post.go)` | console(): the halt, start and goal controls, after upstream's origin, session and token checks. |
| S68 | `go/internal/hm/gate.go` | `case r.forkReviewSkip(rec): // seam S68: the /code-review step is optional (fork_gate_review.go)` | Gate: the review check when `fork_code_review` is off. |
| S69 | `go/internal/hm/run.go` | `kick := Kickoff(run, t) + r.kickoffBudgetNote(id) + r.forkKickoffNote() // seam S69: review step off (fork_gate_review.go)` | Start: the first prompt's note while the step is off. |
| S70 | `go/internal/hm/run.go` | `text += r.forkReviewNoteFor(text) // seam S70: a re-prompt that asks for /code-review while it is off (fork_gate_review.go)` | resumeAs: the note on a re-prompt that asks for /code-review. |
| S71 | `go/internal/hm/gate.go` | `reason += r.forkReviewNoteFor(reason) // seam S71: no /code-review while it is off (fork_gate_review.go)` | blockGate: the note on a block that asks for /code-review. |
| S72 | `go/internal/hm/merge.go` | `in.MainRun = forkLocalMainRun(none, in.MainRun) // seam S72: local CI waits for no pending base run (fork_gate_mainrun.go)` | gatherMerge: in local CI mode a pending base run is none. |
| S73 | `go/internal/hm/merge.go` | `r.forkNoteMerge(run, pr, before.Car != nil) // seam S73: mark and verify a hand merge (fork_handmerge.go)` | finish: a hand merge's event, check and alert. |
| S74 | `go/internal/hm/judge.go` | `PromptFile: forkJudgePrompt(filepath.Join(r.Env.Home, "roles", "hivemill", "task-judge.md")), Kickoff: kick, // seam S74: rework brief (fork_judge_prompt.go)` | StartJudge: the judge's prompt with the rework-brief addendum. |
| S75 | `go/internal/hm/resilience.go` | `PromptFile: forkJudgePrompt(filepath.Join(r.Env.Home, "roles", "hivemill", prompt)), Kickoff: kick, Env: env, Resume: sid, // seam S75: rework brief for a judge (fork_judge_prompt.go)` | resumeSession: a resumed judge gets the addendum too. |
| S76 | `go/cmd/hivemill/admin.go` | `case len(args) >= 1 && args[0] == forkCIGateCmd: // seam S76: the merge gate per project (fork_ci_gate_cmd.go)` | cmdProject: `hivemill project ci-gate`. |
| S77 | `go/internal/hm/obs_trace.go` | `if s, ok := forkTraceSummary(e); ok { // seam S77: the fork's events in the trace (fork_project_gate.go)` | traceSummary: the fork.hand_merge line. |
| S78 | `go/internal/hm/run.go` | `r.forkPostInit(t, wt) // seam S78: the fork's post-init files copied in (fork_postinit.go)` | Clone: after prepareClone, every fresh or reused local task clone gets the post-init files. |
| S79 | `go/internal/hm/clean.go` | `if stale == "" && unsaved == "" && !linked && r.forkPoolRelease(t, wt, mergedHead, rep) { // seam S79: the fork's clone pool (fork_pool.go)` | cleanWorktree: an ended, clean, saved plain clone goes to the pool instead of being removed (pool on, under the cap, no disk pressure). |
| S80 | `go/internal/hm/clean.go` | `if r.forkPoolEntry(e.Name(), path, rep) { // seam S80: pool-* clones are the fork's pool (fork_pool.go)` | cleanUnknownEntry: `pool-*` entries are the pool's; free ones go under pressure or with the pool off. |
| S81 | `go/internal/hm/run.go` | `r.forkPoolClaim(t, branch) // seam S81: a pooled clone of the project, when there is one (fork_pool.go)` | Start, before Clone: a free pooled clone of the project is moved to the task's clone path and reset to its branch. |
| S82 | `go/internal/hm/resilience.go` | `r.forkBossAlerts(time.Now()) // seam S82: alerts on an undeliverable wake and unanswered boss work (fork_boss_alerts.go)` | Daemon, after the backup pass: owner alerts on an undeliverable boss wake and on unanswered boss work. |
| S83 | `go/internal/hm/obs_http.go` | `if s.forkFlowAPI(w, req) { // seam S83: the flow payload of a task (fork_flow.go)` | ServeHTTP, after the shell: `/api/fork/v1/flow/task` answers the flow payload of one task. |
| S84 | `go/internal/hm/obs_http.go` | `if s.forkTsrAPI(w, req) { // seam S84: the live Taskosaur list of a goal (fork_tsr_live.go)` | ServeHTTP, after S83: `/api/fork/v1/tsr/goal` answers a goal's linked Taskosaur keys read live (HM-158; tests in fork_tsr_live_test.go). |
| S85 | `go/internal/hm/obs_settings_search.go` | `out = append(out, forkSettingsIndex()...) // seam S85: the fork's own settings (fork_settings.go)` | settingsIndex, last line: the settings search also finds every fork setting (Fork tab), linked to its row (TestForkSettingsInSearch). |
| S86 | `go/internal/hm/obs_http.go` | `go s.forkTsrFeedRun(ctx) // seam S86: Taskosaur's realtime feed while the server runs (fork_tsr_feed.go)` | serveObsTracked, before the usage warm-up: the Taskosaur feeds run while the console server runs and stop with it (TestForkTsrFeedWiring). |
| S87 | `docs/README.md` | `- [workflow-engine.md](workflow-engine.md): the fork's story-run engine on the Go runner: how it attaches to the runner, its bridge and settings.` | Links the story-run engine doc ([HM-135]). |
| S88 | `go/internal/guard/hookmain.go` | `if code, msg := forkToolBlock(tool, data, role); code != 0 { // seam S88: the fork's Taskosaur-file and story-reviewer rule (fork_tsr_guard.go)` | dispatch, first statement, with its two-line body: no agent reads the Taskosaur token or address files, and a story-run reviewer edits nothing ([HM-136], TestForkWorkflowGuardTsrFilesRejected, TestForkWorkflowGuardReviewerRejects). |
| S89 | `roles/hivemill/boss.json.in` | `"Read(/@FACTORY_USER_CONFIG@/factory/tsr-*)",` | First deny entry. Every Go-runner role is denied reading the Taskosaur connection files (the guard's rule S88 is the other layer). |
| S90 | `roles/hivemill/planner.json.in` | `"Read(/@FACTORY_USER_CONFIG@/factory/tsr-*)",` | First deny entry. Every Go-runner role is denied reading the Taskosaur connection files (the guard's rule S88 is the other layer). |
| S91 | `roles/hivemill/task.json.in` | `"Read(/@FACTORY_USER_CONFIG@/factory/tsr-*)",` | First deny entry. Every Go-runner role is denied reading the Taskosaur connection files (the guard's rule S88 is the other layer). |
| S92 | `roles/hivemill/task-judge.json.in` | `"Read(/@FACTORY_USER_CONFIG@/factory/tsr-*)",` | First deny entry. Every Go-runner role is denied reading the Taskosaur connection files (the guard's rule S88 is the other layer). |
| S93 | `go/internal/hm/assets/boss.json.in` | `"Read(/@FACTORY_USER_CONFIG@/factory/tsr-*)",` | First deny entry. The embedded copy, made by `go generate ./internal/hm/`. |
| S94 | `go/internal/hm/assets/planner.json.in` | `"Read(/@FACTORY_USER_CONFIG@/factory/tsr-*)",` | First deny entry. The embedded copy, made by `go generate ./internal/hm/`. |
| S95 | `go/internal/hm/assets/task.json.in` | `"Read(/@FACTORY_USER_CONFIG@/factory/tsr-*)",` | First deny entry. The embedded copy, made by `go generate ./internal/hm/`. |
| S96 | `go/internal/hm/assets/task-judge.json.in` | `"Read(/@FACTORY_USER_CONFIG@/factory/tsr-*)",` | First deny entry. The embedded copy, made by `go generate ./internal/hm/`. |
| S97 | `systemd/install.sh` | `[[ ! -f "$src/fork-units.sh" ]] || source "$src/fork-units.sh"  # seam S97: the fork's units (fork-units.sh)` | After the unit lists: the fork adds the story-run engine's service and timer to the units linked and the timer to the units enabled ([HM-143]). |
| S98 | `go/internal/hm/boss.go` | `PromptFile: forkBossPrompt(filepath.Join(r.Env.Home, "roles", "hivemill", "boss.md")), Resume: resume, SessRole: BossName, Task: BossName}) // seam S98: story-run steps (fork_judge_prompt.go)` | BossStart: the boss (started or resumed) gets upstream's boss.md followed by the fork's story-run steps (`assets/fork/boss-story-runs.md`, [HM-143], TestForkBossPromptCarriesTheStoryRunSteps). |
| S99 | `go/internal/install/install.go` | `units = append(units, forkInstallUnits(c)...) // seam S99: the story-run engine's timer (fork_units.go)` | stepServices, after installUnits: the Go installer copies the story-run engine's service and timer and enables the timer ([HM-143], TestForkInstallAddsTheEngineTimer); a clone without them installs none. |
| S100 | `go/internal/hm/startable.go` | `if probs := r.forkDispatchProblems(t); !release && len(probs) > 0 { // seam S100: no work without an estimate (fork_estimate.go)` | Queue: upstream's spec gate, followed by the fork's estimate rule; a task with no estimated Taskosaur link is skipped as `lint: estimate: ...` and reported once as `task.unstartable` ([HM-148], TestForkEstimateRefusalIsReportedOnceByThePass). |
| S101 | `go/cmd/hivemill/admin.go` | `_ = s.ForkNoteGoalCreated(id, r.Env.Actor) // seam S101: who made the goal, for the boss's tsr link (fork_estimate.go)` | `goal new`: records who made the goal, so the boss may `tsr link` the goals the boss or the planner made and no other ([HM-148]). |
| S102 | `go/internal/hm/task_budget.go` | `limit, ok = r.forkTaskLimitBase(task) // seam S102: the price of the task's Taskosaur size (fork_price.go)` | taskLimit: the price of the linked Taskosaur size replaces task_budget_usd, so warnings, the kickoff note and the stop all see it; the owner's task budget still raises it ([HM-147]). |
| S103 | `go/internal/hm/caps.go` | `if sp, ok := r.forkStorySpend(task); ok { // seam S103: a story counts every session of its goal (fork_price.go)` | taskSpendOf: a task priced as a story counts every session of its goal, judges included ([HM-147]). |
| S104 | `go/internal/hm/caps.go` | `if r.forkPriceHold(run, sp.Coding, limit) { // seam S104: held and asked at the price of its size (fork_price.go)` | overBudget: a run priced by size is held with one owner question instead of failed ([HM-147]). |
| S105 | `go/internal/hm/task_budget.go` | `r.forkPriceResume(task) // seam S105: a run held at its price continues (fork_price.go)` | SetTaskBudget: the owner's raise retries a price-held run in place on its branch and PR ([HM-147]). |
| S106 | `go/internal/hm/run.go` | `if !v.Invalid && r.forkJudgeRejected(run, v) { // seam S106: held at the round limit or on a repeated reason (fork_rounds.go)` | judged: at `judge_rounds_max` (fork default 4) the run is held with a question to the owner instead of failed; a REJECT whose "Where" repeats the previous one holds it with a question to the boss. Either answer resumes the round through upstream's answerHeld ([HM-149]). |
| S107 | `go/internal/hm/sessionend.go` | `r.forkPriceWriteBack(run.Task) // seam S107: the real price written to the linked Taskosaur task (fork_price_writeback.go)` | endSessions: the USD (and, once Taskosaur has the field, token) total of the linked unit goes to its Taskosaur key; an error is an event and the next call writes again ([HM-150]). |
| S108 | `go/internal/hm/run.go` | `r.forkBossNoAnswer(run) // seam S108: an unanswered boss question goes to the owner` | Each tick for a held run: a same-reason hold whose boss question was closed with no answer reopens that question for the owner, with a note; only an answer resumes the run ([HM-149]). |
| S109 | `go/internal/hm/obs_console_auth.go` | `if raw == forkOpenSession { // seam S-HM165: the open console (fork_settings_set.go)` | validSession: the open console's session is valid while `console_sign_in` is off ([HM-165], TestForkSetAnyKeyWithoutSession). |
| S110 | `go/internal/hm/obs_console_auth.go` | `if tok == csrfToken(forkOpenSession) { // seam S-HM165` | validForm: the open console's form token is valid while `console_sign_in` is off ([HM-165]). |
| S111 | `go/internal/hm/obs_console.go` | `sess := forkSession(s.consoleDir(), req, s.now()) // seam S-HM165` | console(), POST and GET: the request's own session, else the open console's, else none ([HM-165], TestForkSignInOnNeedsSession). |
| S112 | `go/internal/hm/obs_home.go` | `if tok := forkFormToken(s.consoleDir(), req, s.now()); tok != "" { // seam S-HM165` | Home: the form token of the open console ([HM-165]). |
| S114 | `go/internal/hm/obs_task_actions.go` | `if tok := forkFormToken(s.consoleDir(), req, s.now()); tok != "" { // seam S-HM165` | Task decisions: the form token of the open console ([HM-165]). |
| S113 | `go/internal/hm/obs_http.go` | `forkRegisterOpen(s.consoleDir(), r.Store.Cfg) // seam S-HM165: the open console` | The server tells the auth helpers how to read `console_sign_in` ([HM-165]). |
| S115 | `go/internal/hm/obs_console.go` | `if !row.Secret { // seam S-HM167: the value for the row's own control; a secret's never leaves the server` | consoleGroups, Owner only: a row carries its value for the React control, and whether a value is stored (Reset to default) ([HM-166], [HM-167]). |
| S116 | `go/internal/hm/obs_console.go` | `shown := map[string]bool{} // seam S-HM167: the keys no page shows get a group (fork_settings_set.go)` | consoleGroups: a "More settings" group holds every default key no settings page shows ([HM-167], TestForkEverySettingHasARow). |
| S117 | `go/internal/hm/otel.go` | `hdr := ForkOTLPHeaders(os.Getenv("OTEL_EXPORTER_OTLP_HEADERS"), r.Env.UserHome) // seam S117 (HM-173)` | The OTLP headers saved on the Files tab apply when the variable is not set ([HM-173]). |
| S118 | `go/cmd/hivemill/obs_cmd.go` | `Headers: hm.ForkOTLPHeaders(os.Getenv("OTEL_EXPORTER_OTLP_HEADERS"), r.Env.UserHome)} // seam S118 (HM-173)` | The same for `hivemill otel export` ([HM-173]). |
| S119 | `go/internal/hm/obs_console.go` | `Files      *forkFilesPage     // /settings/files (fork_settings_files.go), seam S-HM173` | consoleView carries the Files tab ([HM-173]). |
| S120 | `go/internal/hm/obs_models.go` | `// seam S120 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S121 | `go/internal/hm/obs_models.go` | `// seam S121 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S122 | `go/internal/hm/obs_models.go` | `// seam S122 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S123 | `go/internal/hm/run.go` | `// seam S123 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S124 | `go/internal/hm/obs_http.go` | `// seam S124 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S125 | `go/internal/hm/merge.go` | `// seam S125 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S126 | `go/internal/hm/merge.go` | `// seam S126 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S127 | `go/internal/hm/worktime.go` | `// seam S127 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S128 | `go/internal/hm/worktime.go` | `// seam S128 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S129 | `go/internal/hm/boundedproof.go` | `// seam S129 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S130 | `go/internal/hm/gate.go` | `// seam S130 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S131 | `go/internal/hm/gate.go` | `// seam S131 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S132 | `go/internal/hm/gate.go` | `// seam S132 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S133 | `go/internal/hm/gate.go` | `// seam S133 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S134 | `go/internal/hm/gate.go` | `// seam S134 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S135 | `go/internal/hm/followhead.go` | `// seam S135 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S136 | `go/internal/hm/run.go` | `// seam S136 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S137 | `go/internal/hm/run.go` | `// seam S137 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S138 | `go/internal/hm/run.go` | `// seam S138 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S139 | `go/internal/hm/proofrun.go` | `// seam S139 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S140 | `go/internal/hm/proofrun.go` | `// seam S140 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S141 | `go/internal/hm/required_checks.go` | `// seam S141 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S142 | `go/internal/hm/required_checks.go` | `// seam S142 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S143 | `go/internal/hm/required_checks.go` | `// seam S143 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S144 | `go/internal/hm/boss_wake.go` | `// seam S144 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S145 | `go/internal/hm/boss_wake.go` | `// seam S145 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S146 | `go/internal/hm/boss_wake.go` | `// seam S146 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S147 | `go/internal/hm/channel.go` | `// seam S147 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S148 | `go/internal/hm/channel.go` | `// seam S148 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S149 | `go/internal/hm/prcontinue.go` | `// seam S149 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S150 | `go/internal/hm/prcontinue.go` | `// seam S150 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S151 | `go/internal/hm/clean.go` | `// seam S151 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S152 | `go/internal/hm/planner.go` | `// seam S152 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S153 | `go/internal/hm/planner.go` | `// seam S153 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S154 | `go/internal/hm/planner.go` | `// seam S154 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S155 | `go/internal/hm/boss.go` | `// seam S155 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S157 | `go/internal/hm/workflow.go` | `// seam S157 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S158 | `go/internal/hm/selfupdate.go` | `// seam S158 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S159 | `go/internal/hm/localjob.go` | `// seam S159 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S160 | `go/internal/hm/localjob.go` | `// seam S160 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S161 | `go/internal/hm/session.go` | `// seam S161 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S162 | `go/internal/hm/session.go` | `// seam S162 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S163 | `go/internal/hm/obs_settings_guard.go` | `/* seam S163 (HM-174) */` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S164 | `go/internal/hm/judge.go` | `// seam S164 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S165 | `go/internal/hm/resilience.go` | `// seam S165 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S166 | `go/internal/hm/ciwait.go` | `// seam S166 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S167 | `go/internal/hm/load.go` | `// seam S167 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S168 | `go/internal/hm/prcontinue.go` | `// seam S168 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S169 | `go/internal/hm/obs_summary.go` | `// seam S169 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S170 | `go/internal/hm/placement.go` | `// seam S170 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S171 | `go/internal/hm/placement.go` | `// seam S171 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S172 | `go/internal/hm/obs_machines_v2.go` | `// seam S172 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S173 | `go/internal/hm/session.go` | `// seam S173 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S174 | `go/internal/hm/session.go` | `// seam S174 (HM-174)` | A built-in value read from its config key instead of a literal ([HM-174], `fork_settings_builtin.go`). |
| S175 | `go/internal/hm/obs_console.go` | `/settings/builtin (fork_settings_builtin_page.go), seam S-HM174` | consoleView carries the Built-in tab ([HM-174]). |
| S176 | `go/internal/tokens/prices.go` | `// seam S176 (HM-174)` | Cost prices with the owner's table (`SetPrices`, set from `model_prices` each pass and request) ([HM-174]). |
| S178 | `go/internal/hm/ciwait.go` | `seam S178 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S179 | `go/internal/hm/ciwait.go` | `seam S179 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S180 | `go/internal/hm/projectpreflight.go` | `seam S180 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S184 | `go/internal/hm/clean.go` | `seam S184 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S185 | `go/internal/hm/clean.go` | `seam S185 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S186 | `go/internal/hm/clean.go` | `seam S186 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S187 | `go/internal/hm/clean.go` | `seam S187 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S188 | `go/internal/hm/clean.go` | `seam S188 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S189 | `go/internal/hm/clean.go` | `seam S189 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S190 | `go/internal/hm/clean.go` | `seam S190 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S191 | `go/internal/hm/clean.go` | `seam S191 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S192 | `go/internal/hm/obs_spend_tokens.go` | `seam S192 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S193 | `go/internal/hm/obs_spend_tokens.go` | `seam S193 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S194 | `go/internal/hm/obs_pages.go` | `seam S194 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S195 | `go/internal/hm/obs_tasks.go` | `seam S195 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S196 | `go/internal/hm/obs_tasks.go` | `seam S196 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S197 | `go/internal/hm/obs_changelog.go` | `seam S197 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S198 | `go/internal/hm/obs_changelog.go` | `seam S198 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S199 | `go/internal/hm/obs_changelog.go` | `seam S199 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S200 | `go/internal/hm/obs_changelog.go` | `seam S200 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S201 | `go/internal/hm/obs_board.go` | `seam S201 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S202 | `go/internal/hm/obs_board_page.go` | `seam S202 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S203 | `go/internal/hm/obs_http.go` | `seam S203 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S204 | `go/internal/hm/obs_http.go` | `seam S204 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S205 | `go/internal/hm/obs_flow_view.go` | `seam S205 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S206 | `go/internal/hm/obs_needs.go` | `seam S206 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S207 | `go/internal/hm/obs_now_top.go` | `seam S207 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S208 | `go/internal/hm/obs_now_top.go` | `seam S208 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S209 | `go/internal/hm/obs_summary.go` | `seam S209 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S210 | `go/internal/hm/obs_settings_search.go` | `seam S210 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S211 | `go/internal/hm/obs_chart.go` | `seam S211 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S212 | `go/internal/hm/obs_limits_page.go` | `seam S212 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S213 | `go/internal/hm/clean.go` | `seam S213 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S214 | `go/internal/hm/clean.go` | `seam S214 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S215 | `go/internal/hm/clean.go` | `seam S215 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S216 | `go/internal/hm/obs_settings_guard.go` | `seam S216 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S217 | `go/internal/hm/releasetask.go` | `seam S217 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S218 | `go/internal/hm/obs_summary.go` | `seam S218 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S219 | `go/internal/hm/obs_machines_v2.go` | `seam S219 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S220 | `go/internal/hm/obs_transcript.go` | `seam S220 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S221 | `go/internal/hm/guardexport.go` | `seam S221 (HM-175)` | The guard export carries `guard_export_max_age_s` from the console store ([HM-175]). |
| S222 | `go/internal/hm/obs_settings_guard.go` | `seam S222 (HM-175)` | Guardrails shows the export limit from `guard_export_max_age_s` ([HM-175]). |
| S223 | `go/internal/guard/guardexport.go` | `seam S223 (HM-175)` | The guard reads its export age limit from the export, bounded to 2m..1h ([HM-175]). |
| S224 | `go/internal/install/herdrapp.go` | `seam S224 (HM-175)` | The dashboard default factory follows obs_listen and obs_port ([HM-175] row 64). |
| S225 | `go/internal/hm/clean.go` | `seam S225 (HM-175)` | A built-in value read from its config key instead of a literal ([HM-175], `fork_settings_builtin.go`). |
| S226 | `go/internal/hm/clean.go` | `seam S226 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S227 | `go/internal/hm/clean.go` | `seam S227 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S228 | `go/internal/hm/clean.go` | `seam S228 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S229 | `go/internal/hm/clean.go` | `seam S229 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S230 | `go/internal/hm/clean.go` | `seam S230 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S231 | `go/internal/hm/clean.go` | `seam S231 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S232 | `go/internal/hm/clean.go` | `seam S232 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S233 | `go/internal/hm/clean_pressure.go` | `seam S233 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S234 | `go/internal/hm/clean_pressure.go` | `seam S234 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S235 | `go/internal/hm/clean.go` | `seam S235 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S236 | `go/internal/hm/clean_tmpsize.go` | `seam S236 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S237 | `go/internal/hm/clean_tmpsize.go` | `seam S237 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S238 | `go/internal/hm/prflow.go` | `seam S238 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S239 | `go/internal/hm/merge.go` | `seam S239 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S240 | `go/internal/hm/localjob.go` | `seam S240 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S241 | `go/internal/hm/localjob.go` | `seam S241 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S242 | `go/internal/hm/localjob.go` | `seam S242 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S243 | `go/internal/hm/selfupdate_machines.go` | `seam S243 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S244 | `go/internal/hm/selfupdate_machines.go` | `seam S244 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S245 | `go/internal/hm/daemonlock.go` | `seam S245 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S246 | `go/internal/hm/standby.go` | `seam S246 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S247 | `go/internal/hm/standby.go` | `seam S247 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S248 | `go/internal/hm/upstream.go` | `seam S248 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S249 | `go/internal/hm/startupbackup.go` | `seam S249 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S250 | `go/internal/hm/session_credentials.go` | `seam S250 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S251 | `go/internal/hm/session_credentials.go` | `seam S251 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S252 | `go/internal/hm/required_checks.go` | `seam S252 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S253 | `go/internal/hm/required_checks.go` | `seam S253 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S254 | `go/internal/hm/reap.go` | `seam S254 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S255 | `go/internal/hm/reap.go` | `seam S255 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S256 | `go/internal/hm/placement.go` | `seam S256 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S257 | `go/internal/hm/placement.go` | `seam S257 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S258 | `go/internal/hm/buildcop.go` | `seam S258 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S259 | `go/internal/hm/caps.go` | `seam S259 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S260 | `go/internal/hm/caps.go` | `seam S260 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S261 | `go/internal/hm/load.go` | `seam S261 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S262 | `go/internal/hm/obs_hub.go` | `seam S262 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S263 | `go/internal/hm/obs_hub.go` | `seam S263 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S264 | `go/internal/hm/obs_hub.go` | `seam S264 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S265 | `go/internal/hm/spendpolling.go` | `seam S265 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S266 | `go/internal/hm/planner.go` | `seam S266 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S267 | `go/internal/hm/boss.go` | `seam S267 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S268 | `go/internal/hm/tools.go` | `seam S268 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S269 | `go/internal/hm/tools.go` | `seam S269 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S270 | `go/internal/hm/tools.go` | `seam S270 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S271 | `go/internal/hm/tools.go` | `seam S271 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S272 | `go/internal/hm/tools.go` | `seam S272 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S273 | `go/internal/hm/boss.go` | `seam S273 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S274 | `go/internal/hm/tools.go` | `seam S274 (HM-176)` | git calls take `git_timeout_s` per call, not once at start ([HM-176]). |
| S275 | `go/internal/hm/clean.go` | `seam S275 (HM-176)` | A built-in value read from its config key instead of a literal ([HM-176], `fork_settings_builtin.go`). |
| S276 | `go/internal/hm/guardexport.go` | `seam S276 (HM-176)` | The guard export carries `boss_inbox_max` from the console store ([HM-176]). |
| S277 | `go/cmd/hivemill/admin.go` | `seam S277 (HM-176)` | `goal new --priority` defaults to `default_goal_priority` ([HM-176]). |
| S278 | `go/cmd/hivemill/admin.go` | `seam S278 (HM-176)` | `task new --priority` defaults to `default_task_priority` ([HM-176]). |
| S279 | `go/cmd/hivemill/main.go` | `seam S279 (HM-178)` | `console user ...` goes to the fork's user commands, with stdin for the password ([HM-178]). |
| S280 | `go/internal/hm/obs_console_auth.go` | `seam S280 (HM-179)` | The session cookie is scoped to `/`, so every page and data address receives it ([HM-179]). |
| S281 | `go/internal/hm/obs_console_auth.go` | `seam S281 (HM-179)` | A session records its user and "Keep me signed in" ([HM-179]). |
| S282 | `go/internal/hm/obs_http.go` | `seam S282 (HM-179)` | The sign-in gate (`forkAuthGate`, fork_auth.go) right after `obsGuard` ([HM-179]). |
| S283 | `go/internal/hm/obs_http.go` | `seam S283 (HM-179)` | `obsGuard` lets `POST /login` through ([HM-179]). |
| S284 | `go/internal/hm/obs_console.go` | `seam S284 (HM-179)` | Sign out lands on `/login` when users are on ([HM-179]). |
| S285 | `go/internal/hm/obs_console.go` | `seam S285 (HM-179)` | `console.change` names the signed-in user (`forkActor`) ([HM-179]). |
| S286 | `go/internal/hm/obs_console.go` | `seam S286 (HM-179)` | A one-time-link sign-in is logged as `owner` ([HM-179]). |
| S287 | `go/internal/hm/obs_settings_keys.go` | `seam S287 (HM-179)` | A secret's `console.change` names the signed-in user ([HM-179]). |
| S288 | `go/cmd/hivemill/standalone.go` | `seam S288 (HM-179)` | `hivemill config console_sign_in on` is refused without a super admin ([HM-179]). |
| S289 | `go/internal/hm/obs_console_test.go` | `seam S289 (HM-179)` | The link sign-in test expects the session cookie on `/` ([HM-179]). |
| S290 | `go/internal/hm/obs_hub.go` | `seam S290 (HM-180)` | A hub fetch sends the reader token (`obs_reader_token`) to its peer ([HM-180]). |
| S291 | `go/internal/hm/obs_hub.go` | `seam S291 (HM-180)` | The hub keeps the reader token ([HM-180]). |
| S292 | `go/internal/hm/obs_http.go` | `seam S292 (HM-180)` | The console's hub reads the reader token from the secrets ([HM-180]). |
| S293 | `go/internal/hm/obs_settings_keys.go` | `seam S293 (HM-180)` | The Keys page says what reads `obs_reader_token` ([HM-180]). |
| S294 | `go/internal/hm/obs_consistency_test.go` | `seam S294 (HM-180)` | The keys page test expects the reader line to name `obs_reader_token` ([HM-180]). |
| S295 | `go/internal/hm/obs_console.go` | `seam S295 (HM-181)` | `consoleView` carries the users page and the signed-in console user ([HM-181]). |
| S296 | `go/internal/hm/obs_console.go` | `seam S296 (HM-181)` | A settings GET knows its signed-in console user (`forkMeOf`) ([HM-181]). |
| S297 | `go/cmd/hivemill/main.go` | `seam S297 (HM-46)` | `flow-waits FILE` ranks a saved flow payload's waits, with no runner ([HM-46]). |
| S298 | `go/cmd/hivemill/main.go` | `seam S298 (HM-186)` | `devdigest-gate`, a project review command that asks DevDigest's gate, with no runner ([HM-186]). |
