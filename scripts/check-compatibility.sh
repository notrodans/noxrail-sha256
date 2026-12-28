#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
root=$PWD
modules=$(scripts/modules.sh)
command -v redis-server >/dev/null || { echo 'redis-server is required for reverse compatibility tests' >&2; exit 1; }
api=${APIDIFF:-$root/.tools/bin/apidiff-v0.0.0-20261210151726-b1bff2ab1152}
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
export GOWORK=off GOFLAGS=-mod=readonly

# Compare against the highest published stable tag for each independently versioned module.
# Full checkout history/tags are required in CI; a new module has no API baseline yet.
while IFS= read -r dir; do
    version=$(git tag --list "$dir/v*" | sed "s#^$dir/##" | awk '/^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$/' | sort -V | tail -1)
    if [[ -z "$version" ]]; then
        echo "$dir: first release, no API baseline"
        continue
    fi
    module=$(cd "$dir" && go list -m -f '{{.Path}}')
    published=$(cd "$tmp" && go mod download -json "$module@$version" | jq -er '.Dir')
    printf '\n== %s: API against %s ==\n' "$dir" "$version"
    (cd "$published" && "$api" -m -w "$tmp/old.api" "$module")
    (cd "$dir" && "$api" -m -w "$tmp/new.api" "$module")
    # apidiff prints incompatibilities but returns success for a valid comparison;
    # its output must be empty, not merely exit status zero.
    incompatible=$("$api" -m -incompatible "$tmp/old.api" "$tmp/new.api")
    if [[ -n "$incompatible" ]]; then
        printf '%s: incompatible API changes:\n%s\n' "$dir" "$incompatible" >&2
        exit 1
    fi
    printf '%s: API compatible\n' "$dir"

    case "$dir" in
        telegram/store/*)
            # Run the actual released adapter with the candidate bot module.
            # A local replace is permitted only inside this disposable consumer copy.
            consumer="$tmp/$(basename "$dir")"
            cp -R "$published" "$consumer"
            chmod -R u+w "$consumer"
            (
                cd "$consumer"
                go mod edit -replace "github.com/notrodans/noxrail/telegram/bot=$root/telegram/bot"
                GOFLAGS='' go mod tidy
                go test -mod=readonly -race -count=1 ./...
            )
            ;;
    esac
done <<< "$modules"
