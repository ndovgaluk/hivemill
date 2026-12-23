#!/usr/bin/env bash
# Build hivemill-workflow at the commit of the installed runner (build.json "installed"), only when the binary there
# was built from another commit. Usage: hivemill-workflow-build.sh. Env: FACTORY_HOME (default ~/factory),
# HIVEMILL_WORKFLOW_BIN (default ~/.local/bin/hivemill-workflow), GO (default go).
set -euo pipefail
home=${FACTORY_HOME:-$HOME/factory}
bin=${HIVEMILL_WORKFLOW_BIN:-$HOME/.local/bin/hivemill-workflow}
gobin=${GO:-go}
rec=$home/state/hivemill/build.json
commit=$( (sed -n 's/.*"installed": *"\([0-9a-f]\{7,40\}\)".*/\1/p' "$rec" 2>/dev/null || true) | head -n1)
if [[ -z "$commit" ]]; then
  echo "no installed runner build in $rec: nothing built" >&2
  exit 0
fi
if [[ -x "$bin" ]]; then
  have=$("$gobin" version -m "$bin" 2>/dev/null | awk -F'\t' '$2 == "build" && $3 ~ /^vcs.revision=/ {sub(/^vcs.revision=/, "", $3); print $3}')
  if [[ -n "$have" && ( "$have" == "$commit"* || "$commit" == "$have"* ) ]]; then
    exit 0
  fi
fi
wt=$(mktemp -d)
trap 'git -C "$home" worktree remove --force "$wt" >/dev/null 2>&1 || true; rm -rf "$wt"' EXIT
git -C "$home" worktree add --detach "$wt" "$commit" >/dev/null 2>&1
mkdir -p "$(dirname "$bin")"
(cd "$wt/go" && "$gobin" build -trimpath -o "$bin.new" ./cmd/hivemill-workflow)
mv -f "$bin.new" "$bin"
echo "built $bin at $commit"
