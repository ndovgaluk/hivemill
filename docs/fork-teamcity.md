# TeamCity: building the Go factory

TeamCity's `Hivemill` project builds and checks the fork's Go line (branch `port/go-runner`) on the build machine. This page is for a reader who has only TeamCity open.

## Configurations

| Id | Name | What it does | State |
|---|---|---|---|
| `Hivemill_GoCheck` | Go check | Runs gofmt, `go vet ./...`, `go build ./...` and the Go tests (`./internal/hm/...`) in the port worktree, then `npm run typecheck` and `npm test` in `web/app` (skipped when there is no `node_modules`). It reads the worktree as it is, uncommitted edits included, and writes nothing there. | manual |
| `Hivemill_GoBuild` | Go build | Builds `hivemill` from the **committed** `port/go-runner` of the local clone (through `git archive`, so uncommitted edits are left out) and keeps the binary as an artifact. | manual |
| `Hivemill_GoDeployTrial` | Go deploy to trial home | Builds the same commit into the trial home's `bin`. On first use it runs `hivemill init`. It starts only the console, as the transient user unit `hivemill-trial-obs`. | manual |
| `Hivemill_GoDeployLive` | Go deploy live | A placeholder that fails by design and states why: the live home stays on the Python line until the port is accepted. | paused |
| `Hivemill_DeployFromGithub`, `Hivemill_DeployLocal`, `Hivemill_ServeRestart` | (Python line) | Deploy and restart the live Python home. Left as they were. They are removed once the Go port is accepted. | as before |

None of them has a trigger: each run is started by hand.

## Trial home parameters

"Go deploy to trial home" takes three parameters:

- `trial.home`: the factory home to deploy into, e.g. `/home/user/hivemill-trial/home`.
- `trial.bind`: the address the console listens on.
- `trial.port`: the console's port, by default `18626`; open `http://your-box:18626/`.

It builds the **committed** branch. The trial console therefore shows the last commit of `port/go-runner`, not the work in progress in the worktree.

## The live home is refused

When `trial.home` names the live factory home (under either of its paths, e.g. `/home/user/factory` and the folder it links to), the run fails before writing anything, with `refusing: ... is the live factory home`. This was checked on both paths. The live home's listing, its modification times and its git HEAD were identical before and after the runs.

## Known limits

- The built binary reports `hivemill dev (git unknown)`, because the source comes from a git archive without the commit stamp. The build log names the commit on the line above the build (`building port/go-runner at ...`).
- The trial home starts no daemon, so it runs no agent sessions and shows an empty factory.
- TeamCity's REST create call ignored steps, parameters, artifact rules and the pause. Each was set with its own call afterwards and read back. Keep this in mind when you change a configuration through the API.

## Related

- [fork-dev-mode.md](fork-dev-mode.md): the local dev mode with hot reload; no TeamCity needed.
- [fork-ui.md](fork-ui.md): the React console, its build and the committed bundle.
