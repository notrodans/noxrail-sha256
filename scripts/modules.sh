#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

# A module missing from go.work would silently escape workspace tests.
workspace=$(go work edit -json ./go.work | jq -er 'if ((.Replace // []) | length) != 0 then error("workspace replace is forbidden") else .Use[].DiskPath end' | sed 's#^\./##' | sort)
actual=$(find . \( -name .git -o -name .tools -o -name .noxrail -o -name vendor \) -prune -o -name go.mod -type f -print | sed 's#^\./##;s#/go.mod$##' | sort)
if [[ -z "$workspace" || "$workspace" != "$actual" ]]; then
    echo 'Go module inventory does not match go.work:' >&2
    diff -u <(printf '%s\n' "$workspace") <(printf '%s\n' "$actual") >&2 || true
    exit 1
fi
printf '%s\n' "$workspace"
