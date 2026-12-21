# Console pages and their React screens

One row per page route of upstream's console (`obsRoutes()` without JSON, assets, `/act` and the sign-in link: `forkPageRoutes()` in `go/internal/hm/fork_page_json.go`).

- **Template files:** the files under `go/internal/hm/assets/obs` that draw the page, in a fixed order.
- **Template hash:** the first 12 hex digits of the SHA-256 over those files' bytes, in that order.
- **State:** `todo` until a React screen exists, then `done`.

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
| `/` | now | page.html, now.html, home.html | - | ff35d36dd56f | todo |
| `/now` | now | page.html, now.html, home.html | - | ff35d36dd56f | todo |
| `/all` | hub | page.html, hub.html | - | 28842b4d2e68 | todo |
| `/board` | board | page.html, board.html | - | a28235254ee6 | todo |
| `/tasks` | tasks | page.html, work.html | `screens/work/Tasks.tsx` | 3b820c40f6f6 | done |
| `/goals` | goals | page.html, work.html | `screens/work/Goals.tsx` | 3b820c40f6f6 | done |
| `/goal` | goals | page.html, work.html | `screens/work/Goal.tsx` | 3b820c40f6f6 | done |
| `/project` | project | page.html, drill.html | `screens/work/Project.tsx` | ea12e727147a | done |
| `/task` | task | page.html, drill.html, investigate.html | `screens/task/Task.tsx` | 7890714c67a7 | done |
| `/session` | session | page.html, drill.html | `screens/task/Session.tsx` | ea12e727147a | done |
| `/spend` | spend | page.html, spend.html | - | d35679d7833b | todo |
| `/flow` | flow | page.html, flow.html | - | 6b5292675a67 | todo |
| `/quality` | quality | page.html, quality.html | - | bb69552d625a | todo |
| `/changelog` | changelog | page.html, changelog.html | - | 1f00e0f283d6 | todo |
| `/limits` | limits | page.html, limits.html | - | 6b3b1899cdf5 | todo |
| `/machines` | machines | page.html, machines.html | - | 9b6d5af31859 | todo |
| `/settings/limits` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | - | e0254dfd31d9 | todo |
| `/settings/projects` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | - | e0254dfd31d9 | todo |
| `/settings/agents` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | - | e0254dfd31d9 | todo |
| `/settings/review` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | - | e0254dfd31d9 | todo |
| `/settings/models` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | - | e0254dfd31d9 | todo |
| `/settings/machines` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | - | e0254dfd31d9 | todo |
| `/settings/skills` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | - | e0254dfd31d9 | todo |
| `/settings/mcp` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | - | e0254dfd31d9 | todo |
| `/settings/search` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | - | e0254dfd31d9 | todo |
| `/settings/audit` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | - | e0254dfd31d9 | todo |
| `/settings/guardrails` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | - | e0254dfd31d9 | todo |
| `/settings/keys` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | - | e0254dfd31d9 | todo |
| `/settings/notifications` | settings | page.html, settings.html, settings_agents.html, settings_more.html, settings_sys.html, models.html | - | e0254dfd31d9 | todo |
