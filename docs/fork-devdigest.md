# DevDigest gate on the Go runner

`hivemill devdigest-gate` asks DevDigest whether a pull request the factory built may merge (HM-186). It is
a **project review command**: the review stage (`go/internal/hm/review.go`) runs it after the gate passed and
before the judge, on the gated head. Hivemill triggers the review, so nothing has to be set up on GitHub: no
Action and no webhook. Code: `go/internal/hm/fork_devdigest.go` and `go/cmd/hivemill/fork_devdigest_cmd.go`.
Tests: `fork_devdigest_test.go` and `fork_devdigest_cmd_test.go`, run against a fake DevDigest.

## What it does

1. Reads `HIVEMILL_PR_URL` (a `https://github.com/{owner}/{name}/pull/{n}` address) and `HIVEMILL_HEAD`
   from the review stage's environment.
2. `POST /gate` with `{"repo", "number", "head_sha"}`. A second call for the same head starts no new review.
3. While the gate is `pending`, polls `GET /gate/{id}`: it waits 15 seconds first, doubles the wait up to
   60 seconds, and stops after `--timeout` (default `20m`). The stage's `review_timeout_s` also ends the job.
4. Prints the outcome and exits with the code the review stage reads.

| Outcome | Output | Exit |
|---|---|---|
| `pass` | the reason and the DevDigest page | 0: the judge may start |
| `fail` | each blocker, most severe first: `[severity] agent: title`, `file:line`, its body on one line; then the count and the page | 10: changes requested |
| `error`, still pending at the timeout, an unreachable DevDigest, any error answer (`head_moved`, `repo_not_imported`, `pull_not_found`, `github_error`, `unauthorized`, ...) | DevDigest's code and message | 1: infrastructure failure |

The review stage hands the builder only the last 60 lines (at most 6,000 characters) of a fail. So the output
cuts each body short, shows as many blockers as fit, and the last line says how many it left out. On exit 10
the round counts against `judge_rounds_max`. On exit 1 the stage retries once with a new job, then holds the
run. `head_moved` counts as a failure for this head: the stage starts a new review when it sees the new head.

## Switching it on

The gate is off until a project's review command is set (empty by default):

```sh
hivemill project review PROJECT 'hivemill devdigest-gate'
```

Before the first run:

- add the repository to DevDigest once. Until you do, the gate answers `repo_not_imported`.
- on the console's **Settings → Files**, set **DevDigest API address** (`devdigest-url`; `http://127.0.0.1:3101`
  when not set) and **DevDigest API token** (`devdigest-token`, write-only). The two files are in the same
  folder as `tsr-url` and `tsr-token`. A token is sent as `Authorization: Bearer {token}` and never printed.
  Without a token file, no token is sent.

A project has one review command, so DevDigest and another outside reviewer can't both be set on it.
