# CLAUDE.md

Guidance for Claude Code when working in this repository.

## What this is

Hivemill, a self-hosted software factory, on upstream's Go runner plus this fork's own features. The fork's Python line is branch `main`; this branch (`port/go-runner`) starts from upstream's Go tree and the fork's features are being ported onto it area by area. The port is tracked in Taskosaur task HM-85 (`.tsr` names the organization, project and epic).

Go only: no new Python (`docs/adr/0001-language-policy.md`). The Go module is `go/` (`module factory/go`).

## Commands

Run from `go/`:

```
cd go
gofmt -l .                              # must print nothing
go vet ./...
go build ./...
go test ./internal/hm -run {Name}       # one package, one test (preferred locally)
```

Public-text scan and repo hygiene (both from `.github/workflows/tests.yml`):

```
(cd go && go run ./cmd/ci-scrub-scan --tree .. --allowlist ../ci/scrub_allowlist.txt)
(cd go && go run ./cmd/ci-hygiene ..)
```

Fork UI (React, `web/app`, `docs/fork-ui.md`): `npm run typecheck`, `npm test`, `npm run build`; commit the rebuilt bundle in `go/internal/hm/assets/obs/fork` with every source change (`TestForkBundleFresh`).

Embedded copies of role files: after changing a file under `roles/hivemill/` that `go/internal/hm/assets.go` copies, run `go generate ./internal/hm/` (`TestAssetsMatchTheRepo` fails on a stale copy).

## Architecture pointers

- `go/cmd/hivemill`: the `hivemill` binary (runner, daemon, console).
- `go/internal/hm`: the runner and the web console (`assets/obs` templates and styles, `obs_http.go` routes and headers).
- `go/internal/guard`: the worker guard and the role-settings contracts.
- `roles/hivemill`: the runner's session prompts and permission templates.
- `docs/option-b-runner.md`: how the runner works.
- `docs/hivemill-observability.md`: the console.
- `docs/fork-seams.md`: every line the fork changes in an upstream file.
- `docs/knowledgebase`: the fork's session notes (not indexed in `docs/README.md`).

## Fork rules

- Fork Go code goes in files named `fork_*.go` or in its own packages, so upstream merges apply cleanly.
- Every change to an upstream file is a seam: as small as possible, listed in `docs/fork-seams.md`, pinned by `TestForkSeamsPresent` (`go/internal/hm/fork_seams_test.go`). Add the row in the same change.
- Go only, no new Python. Each ported feature brings its tests, written in Go, in the same change.
- Public text: tracked files are scanned for real home paths, LAN addresses, non-example emails and tokens. Use placeholders such as `/home/user`, `example.com`, `your-box`.
- Guard changes (a hook rule, a settings deny rule, a CLI refusal, a CI check) need a test it must reject and a test it must accept, both through the real entry point. Never loosen a guard silently.
- New top-level entries need deny rules in the role settings: `go test ./internal/guard -run TestLiveCheckout` names the missing ones.
