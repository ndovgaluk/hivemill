# Console dev mode

Use it to work on the fork's React console without a build step after each change. You run one command, and then:

- **A React change** (`web/app/src`) shows in the browser at once, without a page reload. Component state is kept (Vite's hot module replacement with React Fast Refresh).
- **A Go change** (any `.go` file under `go/`) rebuilds and restarts the console server. The page fetches its data again by itself.

Go is compiled, so it cannot be swapped inside a running server. Rebuild and restart is the equivalent. All state lives in the SQLite DB, so a restart loses nothing.

## The one command

```
scripts/fork-dev.sh /path/to/trial-home [GO_PORT]
```

Then open `http://127.0.0.1:5173/tasks`. Stop it with Ctrl-C, which stops both servers.

- **The trial home** is a factory home made for this, never the live one. The script refuses the live home (`~/factory` and the home named in `~/.config/factory/live_home`, also through a link) before it writes anything. It uses the same rule as the state loader: `go/cmd/fork-dev-home`.
- **A missing or empty trial home** is created with `hivemill init` and filled with the made-up obs fixture (goals, tasks, a question), as the screenshot scripts do.
- **`GO_PORT`** is the Go console's loopback port; the default is 7461. Vite listens on 127.0.0.1:5173.
- **`FORK_DEV_HOST`** (off by default) opens the dev console to the network: `FORK_DEV_HOST=your-box-ip scripts/fork-dev.sh TRIAL_HOME` makes Vite listen on that address, and the script prints it. Other machines on the network then reach `http://your-box-ip:5173/`, the trial home behind it included; hot reload works there too. The Go console stays on loopback. Upstream's console accepts only a loopback Host and a same-origin Origin. So in this mode the proxy hands Go the loopback Host. It rewrites the Origin and Referer onto Vite's loopback origin only when they come from the dev server itself (`web/app/dev/origin.ts`). A foreign Origin or Referer passes unchanged, and upstream refuses it. A write still needs a console session (`hivemill console login`, then open its link with the loopback host replaced by `your-box-ip:5173`) and the form token. Use it on a trusted network only. Nothing opens the port beyond that network: no router or firewall change is made. Code: `web/app/dev/constants.ts` (`DEV_HOST_ENV`, default `DEFAULT_DEV_HOST` 127.0.0.1), `web/app/dev/origin.ts` and `web/app/vite.config.ts`.
- **Work files** go to `TRIAL_HOME/.fork-dev/`: the built binary, the server log `obs.log`, and the build stamps.

## How it fits together

- **Vite** (`npm run dev` in `web/app`, started by the script) serves the app's sources under `/assets/obs/fork/`. It proxies every other path to the Go console (`vite.config.ts`, `server.proxy`), so pages, JSON, cookies, forms and CSRF all share one origin.
- **The dev switch.** The script starts the console with `HIVEMILL_FORK_DEV=1` (`ForkDevEnv` in `go/internal/hm/fork_shell.go`). With it, the shell document loads three module scripts instead of the bundle:
  - `dev/refresh-preamble.js`: React's refresh preamble, kept as a file because the policy allows no inline script;
  - Vite's client;
  - `src/main.tsx`.
  
  It has no stylesheet link, because Vite injects the styles. The policy header is unchanged: everything comes from the same origin, which `script-src 'self'` and `connect-src 'self'` already allow, the HMR websocket included.
- **Switch off** (unset, or any value but `1`): the shell is byte-identical to the production one. `TestForkShellDevSwitch` pins both cases.
- **The watcher** is a poll: every 0.5 s, `find go -name '*.go' -newer STAMP`. No file watcher (`inotifywait`, `entr`, `watchexec`, `air`) is installed on the machine. A poll needs no new tool and no Go module dependency.
- **A Go change:**
  - The script builds `cmd/hivemill`. When the build fails, it says so and keeps the running server.
  - It stops the server and starts the new one, which must answer `/tasks`.
  - It touches a marker file that Vite watches. Vite sends the HMR event `fork:go-restart`, and the app's shell (`AppShell.tsx`) reads the current page's JSON again.
  - Production builds drop that code, because `import.meta.hot` is undefined there.

With the console's sign-in on ([HM-180]): the Vite proxy sets `xfwd: true`, so Go sees `X-Forwarded-For` and never takes a browser behind the dev server for a loopback program (a machine reader). The start probe in `scripts/fork-dev.sh` asks `/tasks` as a browser and accepts `200` or the `302` to `/login`.

## Measured

Measured on 2026-12-21, on the build machine, with a trial home made from the fixture:

| Change | What was seen | Time |
|---|---|---|
| Text in `src/screens/Fallback.tsx` | The text changed in the page; a marker set on `window` stayed (no reload) | not timed (well under 2 s) |
| Attribute in `src/layout/ThemeSwitch.tsx` | The edit showed; the theme chosen in the component stayed, while the stored value had been changed under it, so a remount would have shown the other one | not timed |
| Page title in `go/internal/hm/fork_page_json.go`, 3 edits | The heading changed to the new title by itself, no reload | rebuild plus restart: 1096 ms, 1188 ms, 1309 ms |

The Go times run from noticing the change to the new server answering. They include `go build` with a warm build cache. A cold cache (the first build after cleaning) takes longer; that was not measured.

## Limits

- A React edit that reaches a non-component module, such as `screens/registry.ts`, re-runs the shell's effects. In one Fallback edit that caused one extra page JSON fetch. Component state was kept.
- The poll notices a change up to 0.5 s late. New, deleted or renamed `.go` files are seen once a file is newer than the stamp; a deletion alone is not seen.
- A change to `shell.html` (embedded in the binary) needs a page reload after the restart.
- Production serving is unchanged. Role prompts are not reloaded.
