#!/usr/bin/env bash
# Console dev mode (docs/fork-dev-mode.md): Vite with React hot reload in front of the Go console, which is rebuilt and
# restarted by itself when a .go file under go/ changes. Runs on a trial home only, never the live factory.
#   scripts/fork-dev.sh TRIAL_HOME [GO_PORT]
# An empty or missing TRIAL_HOME is made a factory home with the made-up obs fixture (goals, tasks, a question).
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
[ $# -ge 1 ] || { echo "usage: scripts/fork-dev.sh TRIAL_HOME [GO_PORT]" >&2; exit 2; }
mkdir -p "$1"
home=$(cd "$root/go" && GOTOOLCHAIN=local go run ./cmd/fork-dev-home "$1") # refuses a live factory home
dev=$home/.fork-dev; mkdir -p "$dev/bin" "$dev/user"
go_port=${2:-7461}
marker=$dev/go-restarted
stamp=$dev/go-built
poll=0.5 # seconds between scans; no file watcher is installed on the machine, find -newer needs none

# exec: the background job's pid is the server itself, so stop() reaches it
hm() { exec env -i PATH="$dev/bin:$PATH" HOME="$dev/user" FACTORY_HOME="$home" HIVEMILL_FORK_DEV=1 hivemill "$@"; }
build() { (cd "$root/go" && GOTOOLCHAIN=local go build -o "$dev/bin/hivemill" ./cmd/hivemill); }
now_ms() { date +%s%3N; }

touch "$stamp"
build
if [ ! -s "$home/db/factory.db" ]; then
  (cd "$root/go" && GOTOOLCHAIN=local go build -o "$dev/bin/obs-fixture" ./cmd/obs-fixture)
  mkdir -p "$home/db"; : >"$home/db/factory.db"
  (hm init) >"$dev/init.log" 2>&1 || cat "$dev/init.log"
  "$dev/bin/obs-fixture" seed --work --src "$root/go/internal/hm/testdata/obs_fixture" --home "$home"
fi

pid=
start() {
  (hm obs --port "$go_port") >>"$dev/obs.log" 2>&1 &
  pid=$!
  for _ in $(seq 200); do
    kill -0 "$pid" 2>/dev/null || break # exited, e.g. the port is taken
    # 200, or 302 to /login when the console's sign-in is on (HM-180)
    code=$(curl -sS -o /dev/null -w '%{http_code}' -H 'Accept: text/html' "http://127.0.0.1:$go_port/tasks" 2>/dev/null) || true # not listening yet: curl exits 7, which set -e would make fatal
    [ "$code" = 200 ] || [ "$code" = 302 ] && return 0
    sleep 0.05
  done
  echo "fork-dev: the Go console did not start; see $dev/obs.log" >&2
  return 1
}
stop() { [ -n "$pid" ] && kill "$pid" 2>/dev/null && wait "$pid" 2>/dev/null || true; }
vite=
trap 'stop; [ -z "$vite" ] || kill "$vite" 2>/dev/null || true' EXIT
trap 'exit 130' INT TERM

start
touch "$marker"
(cd "$root/web/app" && FORK_DEV_GO="http://127.0.0.1:$go_port" FORK_DEV_MARKER="$marker" exec node_modules/.bin/vite) &
vite=$!
# FORK_DEV_HOST (optional) reaches Vite through the environment; the Go console stays on loopback
echo "fork-dev: open http://${FORK_DEV_HOST:-127.0.0.1}:5173/ (Go console on 127.0.0.1:$go_port, trial home $home)"

while kill -0 "$vite" 2>/dev/null; do
  sleep "$poll"
  [ -n "$(find "$root/go" -name '*.go' -newer "$stamp" -print -quit)" ] || continue
  t0=$(now_ms); touch "$stamp"
  if ! build; then echo "fork-dev: build failed, the running server is kept" >&2; continue; fi
  stop; start && touch "$marker"
  echo "fork-dev: Go rebuilt and restarted in $(( $(now_ms) - t0 )) ms"
done
