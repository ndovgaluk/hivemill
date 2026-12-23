# Fork UI: the React part of the console

The fork draws its own parts of the `hivemill obs` console with React and TypeScript, as allowed by the owner's decision of 2026-12-21 (see "Fork: script" in [design/obs-ui.md](design/obs-ui.md)). The project is `web/app`. Its build writes one script and one stylesheet into the console's embedded folder `go/internal/hm/assets/obs/fork/`. A browser that opens a console page gets the app shell (`assets/obs/fork/shell.html`), which loads both from the console's own origin; upstream's pages load neither. The built files are committed, so the server and CI need no Node.

## Build and test

```
cd web/app
npm install           # once, or after package.json changes
npm run typecheck     # tsc --noEmit
npm test              # vitest, src/__tests__/**/*.test.{ts,tsx}
npm run build         # tsc, vite build, then go run ./cmd/fork-ui-manifest
```

The build writes `app.js`, `app.css` and `manifest.json`. It does not empty the folder: `shell.html` there belongs to the Go side (`go/internal/hm/fork_shell.go`). The manifest holds `source_sha256`, a SHA-256 over every file of `web/app/src` except tests, plus `package.json`, `package-lock.json`, `vite.config.ts` and `tsconfig.json`. `go/internal/forkui` computes the hash, and `TestForkBundleFresh` compares it with the committed manifest.

While you work, `scripts/fork-dev.sh TRIAL_HOME` gives hot reload for React and a restart on save for Go, without a build per change ([fork-dev-mode.md](fork-dev-mode.md)). `npm run dev` alone starts only Vite.

**Rule: rebuild and commit the bundle with every source change.** A change in `web/app` without `npm run build` fails `TestForkBundleFresh`, whose message names the command.

## App shell and routing

1. **Which requests get the shell** (`go/internal/hm/fork_shell.go`, `forkShell`): a `GET` whose `Accept` header contains `text/html`, to a page route (as in [fork-console-api.md](fork-console-api.md): not `/api/`, `/assets/`, `/act/`, not `/settings/login`, so the one-time sign-in link still works), not a twin request, without `classic=1`, while config `fork_console` is not `classic`. Every other request gets upstream's answer as before, so upstream's page tests (no `Accept` header) are untouched.
2. **The shell document** loads only the fork's stylesheet and module script, and has one empty element `fork-app`. Upstream's `app.css` and the kit's `theme.css` share variable names with different meanings, so the two never load in one document.
3. **The app** (`src/main.tsx` → `src/layout/AppShell.tsx`): reads the current address (`src/router.ts`, no router library), loads its envelope (`src/api.ts`: settings pages at their own address with `Accept: application/json`, every other page under `/api/fork/v1/page`), and renders the screen registered for the envelope's `kind` (`src/screens/registry.ts`). A kind without a screen gets `src/screens/Fallback.tsx`: a sentence and a link to the classic page.
4. **Links**: a click on a same-origin link navigates inside the app with `history.pushState` (not with a modifier key, a `target`, `download`, or a `classic=1` link); back and forward work through `popstate`. A redirect answered by the server (for example `/goal` without `g`) replaces the address with the target's.
5. **Frame**: sidebar (`src/layout/Sidebar.tsx`: scope, primary navigation in the server's order with the current item marked, machine status) and top bar (`src/layout/TopBar.tsx`: breadcrumb, title, what waits for you, theme switch, section navigation, "As of" with Reload, which refetches with `refresh=1`). The top bar is two rows: the breadcrumb with "As of" and Reload, then the title with what waits and the section links. The shell's computed values come from `derived.shell` of the envelope. Banners: the usage read note and a date-range error.
6. **Accessibility**: skip link to `main`, landmarks `nav`, `header`, `main`; after a navigation the new page's heading gets focus.
7. **Gallery**: `?forkkit=1` on any console address shows the kit gallery below the screen.
8. **Fork pages**: pages with no upstream twin, listed in `forkPages` (`src/screens/registry.ts`): `/fork/flow`, which since HM-162 only opens the task or goal page where the flow sits (`docs/fork-flow.md`). They borrow the frame of the page they belong to ([fork-console-api.md](fork-console-api.md), "Addresses").
9. **Sign-in** ([HM-182]): `/login` renders the login screen (`src/screens/login/Login.tsx`) with no frame and no page JSON; a page JSON answer of 401 replaces the address with `/login?next={where it was}`, and after sign-in the browser loads that address. With `user` in the envelope the top bar shows the name, the role and Sign out.
10. `src/islands.tsx` still mounts React into an element with `data-fork-island` on a server-drawn page; no upstream page has one now.

## One UI: no classic pages for a browser

- Since HM-168 every browser navigation to a console page gets the React app. The `classic=1` query and the `fork_console` setting are gone; `hivemill config fork_console` is an unknown key.
- Upstream's pages still answer every request that does not ask for HTML (tests, curl), as before.
- Settings: every row has its own control and Reset to default, through `POST /settings/set` and `POST /settings/reset` ([HM-165] to [HM-167], ADR 0010 fork amendment). `console_sign_in` (default off) decides whether the console needs a sign-in; off, the page JSON says `"open": true` and the app shows no sign-in bar.
- `page.html` is upstream's file unchanged: it loads no fork asset (`TestForkScriptPolicy`).

## Settings tab "Files"

`/settings/files` (`go/internal/hm/fork_settings_files.go`, `web/app/src/screens/settings/Files.tsx`) shows every owner setting that does not live in `hm_config`, each with its own Save and Reset to default. Saving writes the setting's own file atomically (a temporary file renamed over it; mode 0600 for a secret). Reset removes the file or the config row, so the reading code falls back to its default. Secrets are write-only: a row shows only "set" or "not set". Every change is audited as `console.change`, and a secret by name only.

| Row | Kept in |
|---|---|
| Taskosaur API address, token | `~/.config/factory/tsr-url`, `tsr-token` |
| ntfy topic | `~/.config/factory/ntfy-topic` |
| GitHub tokens, read-only and read-write | `~/.config/factory/gh-worker-ro-token`, `gh-worker-rw-token` |
| Extra live home | `~/.config/factory/live_home` |
| Coordinator | `~/.config/hivemill/coordinator` (the first line; a clone's extra lines are set by `hivemill machine add`) |
| Temporary halt percent and until | `~/.config/hivemill/halt-override.json` |
| Dashboard fields | `~/.config/hivemill/dashboard.json`, one row per field (only when the file exists) |
| Morning digest time | the installed systemd timer or launchd agent; saving rewrites the time and reloads the unit |
| Skill pins | `FACTORY_HOME/kit/skills.json`, one row per skill |
| `noreply_email`, `scrub_terms_file`, `public_text_repos`, `frozen_repos`, `required_checks`, `judge_ci_gate`, `red_main_freeze`, `stale_policy` | the factory `config` table |
| OTLP export headers | `~/.config/hivemill/otel-headers`; `OTEL_EXPORTER_OTLP_HEADERS` wins when set |
| `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`, `SCRUB_TERMS_FILE`, console secrets | links to the row that sets them (`otel_endpoint`, `scrub_terms_file`, API keys & secrets): one place per setting |

## Settings tab "Built-in"

`/settings/builtin` (`go/internal/hm/fork_settings_builtin.go`, `fork_settings_builtin_page.go`, `web/app/src/screens/settings/Builtin.tsx`) shows the values that used to be literals in the program, as config keys grouped by limits, timing, capacity, money and other. Each default is the old literal, so nothing changes until the owner edits a value. Save and Reset to default go through `/settings/set` and `/settings/reset`, and `SetCfg` refuses a value outside the key's range. The code reads a key through `BuiltinInt`, `BuiltinDur`, `BuiltinFloat` or `BuiltinStr`. A stored value that does not parse falls back to the default with one log line.

- `model_prices` is edited as a table (model by the five prices). `tokens.SetPrices` applies it on each pass and each page request; `tokens.Cost` has no store.
- `gate_hook_timeout_s` is also written into the Stop-hook timeout of the rendered session settings, so the two cannot drift.
- The workflow engine reads its limits through its factory's `Cfg` (`Engine.lim`); `internal/workflow` opens no store of its own.

Left out on purpose (HM-174 inventory rows 1 to 46):

- `MaxMechTier`: the approval flow exists only for T3, so a lower tier would block T2 PRs with no way through.
- The console session and sign-in link lifetimes: the sign-in rework replaces them ([HM-177]).
- `StaleMergingAfter`: no code reads it.
- The worktrees folder: a fixed root in about 20 places (the guard's trust roots in `trust.go` and `trust_write.go`, cleanup, remote clones). A key would loosen the guard and could let cleanup sweep the wrong folder. To put worktrees on another disk, make `FACTORY_HOME/worktrees` a symlink; cleanup resolves it.

Rows 47 to 90 (HM-175): CI log sizes, preflight cache times, cleanup ages, disk and temp warnings, the usage halt line, flow thresholds, the release limit, the Taskosaur cache, the guard export age, and the console's lists and pages (group "Console lists and pages").

- Page code has no store, so the display values come from a snapshot of every built-in value. The snapshot is taken with the price table on each pass and each page request (`forkSnapBuiltins`, read with `biUI`).
- `usage_halt_pct` moves the line on the Spend and Guardrails pages only. The halt itself runs outside hivemill.
- `guard_export_max_age_s` travels in the guard export (`guard-export.json`), because the guard reads no DB. The guard accepts it only from 2 minutes to 1 hour; any other value keeps 15 minutes, so the guard still fails closed.
- Row 64 was a bug, not a setting: the dashboard's default factory now follows `obs_listen` and `obs_port`.

Left out (rows 47 to 90):

- `pr_view_ttl_s` and the judge CI cache time (`ghx.PRViewTTLDefault`, `ghx.JudgeCITTL`): no Go code reads these caches (`LoadPRView` and `LoadJudgeCI` have no caller), so a key would change nothing.

Rows 91 to 131 (HM-176): cleanup ages, CI rerun tries, machine and update retries, gh, git, hc and Taskosaur limits, the peer-factory hub timing, boss and planner message sizes, default goal and task priorities, the spend finding thresholds, and the Cursor org's models.

- Packages that open no store (`tsr`, `tokens`, `kit/spend`) get their values through setters (`tsr.SetTuning`, `tokens.SetCursorModels`, `spend.SetThresholds`), called with the price table on each pass and request. `hm-spend` run alone keeps the constants.
- `boss_inbox_max` travels in the guard export, like `guard_export_max_age_s`. The guard accepts 500 to 100000; without an export the constant holds.
- `cursor_models` is a list key (kind `list`, one entry per line): the tab edits it as a list (remove, reorder, add) with one Save.
- The pinned tool versions (herdr, gh, hc, the browser) are shown as a read-only "Pinned tool versions" block: they are the versions the code and its tests are built against, so they change with an update.

Left out (rows 91 to 131):

- `tmp_min_free_mb` (`gate.TmpMinFreeMB`): nothing calls `gate.Decide` or `gate.ApplyHostFacts`, so a key would change nothing.

**Rule: a new owner-tunable value is a config key on the Built-in tab, never a constant.** `TestBuiltinNoHiddenTunables` (`go/internal/hm/fork_settings_builtin_scan_test.go`) fails on a package-level constant or variable named like a tunable (ending in TTL, Timeout, Max, Min, Limit, Grace, Idle, Keep, Every, After, Tries, Retries or Cap) and set from a number. A value that rightly stays a constant (a safety bound, a key's range, a CI tool's limit) goes on its allowlist with the reason.

## Writing a screen

1. **Data.** Read the envelope of the page's JSON twin (`docs/fork-console-api.md`).
   - The model is in `page`.
   - A link the server builds (a sort head, "show more", a chip) is used as given. A struct upstream tagged with `json:"-"` (such as `TaskRow.Href`) reaches React through `derived`: add the key in `forkDerived` (`go/internal/hm/fork_derived.go`), computed with upstream's template methods.
2. **Shared parts** (`web/app/src`):
   - `lib/format.ts`: upstream's template helpers, which write the same text for the same input. Times are shown in the server's zone (`tz_offset_min`), and `ago` counts from the envelope's `now`.
   - `lib/query.ts`: links for controls React owns, keeping what `Q`, `ResetQ`, `ThemeQ` and `PresetQ` keep, in Go's encoding.
   - `components/DataTable.tsx`: heads with the server's sort links, group headers, "show more", an empty state.
   - `components/pieces.tsx`: `PageHeader`, `InfoPanel`, `StatusBadge`, `KeyChip`, `Meter`, `Chips`.
   - The kit's `EmptyState` and `Pagination`.
   - The shell already draws the filter bar (`components/Filters.tsx`, from `derived.filters`).
3. **Register.** Add the screen to `screens/registry.ts` under the page's `kind`.
4. **Track.** In `docs/fork-console-pages.md`, name the screen in its route's row and set the state to `done`.

The format helpers are pinned against Go:

- `go/internal/hm/fork_format_cases_test.go` writes upstream's output for a list of inputs into `src/__tests__/format-cases.json`, and `format.test.ts` runs the TS helpers on it.
- When a Go helper changes, the Go test fails. Rewrite the file with `FORK_FORMAT_CASES_UPDATE=1 go test ./internal/hm -run TestForkFormatCases`, then fix `format.ts` until `npm test` passes.

## After an upstream merge

1. From `go/`, run `go test ./internal/hm -run 'TestForkConsolePagesTracked|TestForkFormatCases|TestForkFiltersMatchPage'`.
   - Each route the tracking test names had a template change. Open that screen next to upstream's changed template (`?classic=1`) and bring the screen level.
   - Then rewrite the hashes: `FORK_PAGES_UPDATE=1 go test ./internal/hm -run TestForkConsolePagesTracked`.
2. Visit each screen the test named in the running console. Comparing it with its classic page is a manual check.

## The console's policy

The console answers with `forkCSP` (`go/internal/hm/fork_assets.go`): `script-src 'self'; connect-src 'self'; style-src 'self' 'unsafe-inline'`. Script stays strict: no inline script, no other origin, so a library that injects a `script` tag or needs `eval` does not work here. Inline styles are allowed because the kit's Radix parts, `sonner` and `chart.tsx` insert style elements at run time (owner decision I1 of 2026-12-21; tightening it means replacing those parts first). `TestForkBundleHasNoInlineRequirements` checks the bundle for `eval(` and `new Function(`. Upstream lines changed for this are listed in [fork-seams.md](fork-seams.md).

## UI kit

The look comes from Taskosaur, copied (owner decision of 2026-12-21; licence in `THIRD_PARTY.md`). Gallery: any console page with `?forkkit=1` shows every copied primitive once, with a Light, Dark and Gray switch.

- **Copied, as they were:** `src/ui/` holds Taskosaur's portable primitives (alert, avatar, badge, breadcrumb, button, calendar, card, chart, checkbox, collapsible, command, dialog, dropdown-menu, EmptyState, form, IconButton, input, label, LoadingSkeleton, Modal, pagination, popover, RemovableBadge, scroll-area, select, separator, sheet, skeleton, sonner, switch, table, tabs, textarea, tooltip). `src/lib/utils.ts` holds `cn`. `src/styles/common/` and `src/styles/components/` hold the style files they need: theme, shapes, typography, utilities, animations, components, forms, states, indicators; ui, buttons, badges, modals, tables, plus `layout.css`, which holds the `breadcrumb-*` classes `breadcrumb.tsx` uses.
- **Changed while copying:** `card.tsx` takes its radius class from `src/ui/constants.ts`; `sonner.tsx` follows the fork's theme class instead of `next-themes` and lost the chat-panel and mobile parts; `calendar.tsx` lost an unused import and rest prop (strict TypeScript); imports `@/components/ui/x` became `@/ui/x`. `src/ui/index.ts` is a new barrel of only these files.
- **Not copied:** the second `DropdownMenu.tsx` (a near-duplicate with a dead class), the avatar files (Next.js image and app utilities), `tabs/ViewTabs.tsx`, `WorkspaceCardSkeleton.tsx`, the old barrel, the app-specific folders (members, mobile, tables, ProjectsWithPagination), and `resizable-dialog-content.tsx`, whose hook reads Taskosaur's signed-in user (`useAuth`). Shape themes stay at the static default: Taskosaur switches them with an injected style element and an inline script.
- **Repaired:** Taskosaur has no Tailwind v4 theme mapping, so its token classes (`bg-card`, `text-muted-foreground`, `border-input`, `ring-ring` ...) produced no CSS. `src/styles/index.css` maps every colour variable of `theme.css` in an `@theme inline` block, binds `dark:` to the `dark` and `gray` classes on the root element (not to the operating system), and imports `tw-animate-css`, so the open and close animations work.
- **Theme:** `src/theme.ts`: `Theme` (light, dark, gray), a class on the root element, stored in `localStorage`, default from `prefers-color-scheme`.
- **Add a component:** copy the file from Taskosaur's `frontend/src/components/ui` into `src/ui/`, change `@/components/ui/` imports to `@/ui/`, cut any import from `next`, `@/contexts`, `@/hooks`, `@/utils`, `@/types` or `react-i18next`, add it to `src/ui/index.ts`, copy any style file whose classes it uses, add it to the gallery (`src/Kit.tsx`), then `npm run build`.

Known side effect until the app shell (Taskosaur HM-96): the kit's stylesheet is loaded on upstream's server-drawn pages too. It shares variable names with upstream's `app.css` (`--muted`, `--border`, `--card`, `--primary`, `--accent`), and Tailwind's base reset applies there, so those pages look partly different in a browser. HM-96 takes the fork stylesheet out of upstream's `page.html`.
