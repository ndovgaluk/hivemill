# Console pages and their React screens

One row per page route of upstream's console (`obsRoutes()` without JSON, assets, `/act` and the sign-in link: `forkPageRoutes()` in `go/internal/hm/fork_page_json.go`).

- **Template files:** the files under `go/internal/hm/assets/obs` that draw the page, in a fixed order.
- **Template hash:** the first 12 hex digits of the SHA-256 over those files' bytes, in that order.
- **State:** `todo` until a React screen exists, then `done`. A page only the fork has (`/settings/fork`) is `fork`: no upstream template stands behind it, so its files and hash read `-`.

`TestForkConsolePagesTracked` (`go/internal/hm/fork_console_pages_test.go`) fails when:

- a page route has no row;
- a listed file does not exist;
- a row's kind is not the kind the page answers;
- a hash differs from the files.

When upstream changes a template behind a screen, the test names the route. Check that screen against the changed template, then rewrite the hashes with `FORK_PAGES_UPDATE=1 go test ./internal/hm -run TestForkConsolePagesTracked` (from `go/`). The update rewrites only the hash column.

The goal page answers upstream's kind `goals`, the same as the index; the Goals screen draws the goal page when the envelope's page has `GoalPg`. A route whose bare address redirects (such as `/goal` without `g=`) is not kind-checked by the test.

Every settings route lists all six settings templates: a change in any of them flags all settings screens. That is more often than needed, never less.

| Route | Kind | Template files | React screen | Template hash | State |
|---|---|---|---|---|---|
| `/` | now | page.html, now.html, home.html | `screens/overview/Home.tsx` | ff35d36dd56f | done |
| `/now` | now | page.html, now.html, home.html | `screens/overview/Home.tsx` | ff35d36dd56f | done |
| `/all` | hub | page.html, hub.html | `screens/overview/Hub.tsx` | 28842b4d2e68 | done |
| `/board` | board | page.html, board.html | `screens/overview/Board.tsx` | a28235254ee6 | done |
| `/tasks` | tasks | page.html, work.html | `screens/work/Tasks.tsx` | 3b820c40f6f6 | done |
| `/goals` | goals | page.html, work.html | `screens/work/Goals.tsx` | 3b820c40f6f6 | done |
| `/goal` | goals | page.html, work.html | `screens/work/Goal.tsx` | 3b820c40f6f6 | done |
| `/project` | project | page.html, drill.html | `screens/work/Project.tsx` | ea12e727147a | done |
| `/task` | task | page.html, drill.html, investigate.html | `screens/task/Task.tsx` | 7890714c67a7 | done |
| `/session` | session | page.html, drill.html | `screens/task/Session.tsx` | ea12e727147a | done |
| `/spend` | spend | page.html, spend.html | `screens/insights/Spend.tsx` | d35679d7833b | done |
| `/flow` | flow | page.html, flow.html | `screens/insights/Flow.tsx` | 6b5292675a67 | done |
| `/quality` | quality | page.html, quality.html | `screens/insights/Quality.tsx` | bb69552d625a | done |
| `/changelog` | changelog | page.html, changelog.html | `screens/insights/Changelog.tsx` | 1f00e0f283d6 | done |
| `/limits` | limits | page.html, limits.html | `screens/overview/Limits.tsx` | 6b3b1899cdf5 | done |
| `/machines` | machines | page.html, machines.html | `screens/overview/Machines.tsx` | 9b6d5af31859 | done |
| `/settings/limits` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | `screens/settings/Settings.tsx` | e0254dfd31d9 | done |
| `/settings/projects` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | `screens/settings/Settings.tsx` | e0254dfd31d9 | done |
| `/settings/agents` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | `screens/settings/Settings.tsx` | e0254dfd31d9 | done |
| `/settings/review` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | `screens/settings/Settings.tsx` | e0254dfd31d9 | done |
| `/settings/models` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | `screens/settings/Settings.tsx` | e0254dfd31d9 | done |
| `/settings/machines` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | `screens/settings/Settings.tsx` | e0254dfd31d9 | done |
| `/settings/skills` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | `screens/settings/Settings.tsx` | e0254dfd31d9 | done |
| `/settings/mcp` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | `screens/settings/Settings.tsx` | e0254dfd31d9 | done |
| `/settings/search` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | `screens/settings/Settings.tsx` | e0254dfd31d9 | done |
| `/settings/audit` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | `screens/settings/Settings.tsx` | e0254dfd31d9 | done |
| `/settings/guardrails` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | `screens/settings/Settings.tsx` | e0254dfd31d9 | done |
| `/settings/keys` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | `screens/settings/Settings.tsx` | e0254dfd31d9 | done |
| `/settings/notifications` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | `screens/settings/Settings.tsx` | e0254dfd31d9 | done |
| `/settings/fork` | settings | - | `screens/settings/Fork.tsx` | - | fork |
| `/settings/users` | settings | - | `screens/settings/Users.tsx` | - | fork |
