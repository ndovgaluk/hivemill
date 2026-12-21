# Fork seams

This fork keeps its own code in its own files (`fork_*.go` or its own packages), so a weekly merge of upstream applies cleanly. Where the fork must change a file that upstream owns, the change is a seam: as small as it can be, listed in the table below, and pinned by `TestForkSeamsPresent` (`go/internal/hm/fork_seams_test.go`), which fails when a listed line is missing from its file. A merge that drops a seam therefore fails the tests instead of silently losing the fork's change. Add a row with every new seam; remove a row only together with its seam.

| Id | File | Line | Why |
|---|---|---|---|
| S1 | `go/internal/citools/tier/doc_contracts_test.go` | `if rel == "demo" \|\| rel == "knowledgebase" {` | The fork's session notes in `docs/knowledgebase` are not feature docs and are not linked from the docs index. |
| S2 | `roles/settings/coder.json.in` | `"Edit(/@FACTORY_LIVE_HOME@/.tsr)",` | The coder may not edit the fork's top-level entries (`.tsr`, `.pi`, `CLAUDE.md`, `workflows`, `worktree-postinit-rules.md`) in the live checkout. |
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
| S39 | `go/internal/hm/obs_http.go` | `if forkShell(w, req, s.r.Store.Cfg(forkConsoleKey)) {` | ServeHTTP: a browser navigation to a console page gets the React shell (fork_shell.go) unless `fork_console` is `classic` or the query has `classic=1`. |
| S40 | `go/internal/hm/obs_hub.go` | `if forkShell(w, req, "") {` | hubServer.ServeHTTP: the same for the hub-only server. |
