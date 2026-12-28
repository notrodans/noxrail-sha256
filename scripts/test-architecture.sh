#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
root=$PWD
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
cp -R telegram go.work go.work.sum .golangci.yml scripts "$tmp/"

rejects() {
    local description=$1 expected=$2
    shift 2
    if "$@" >"$tmp/probe.log" 2>&1; then
        echo "Gate accepted: $description" >&2
        exit 1
    fi
    grep -Fq "$expected" "$tmp/probe.log" || { cat "$tmp/probe.log" >&2; exit 1; }
    printf 'Rejected as expected: %s\n' "$description"
}

depguard() (
    cd "$tmp/telegram/bot"
    GOWORK="$tmp/go.work" "$root/.tools/bin/golangci-lint-2.16.0" run --enable-only=depguard --config "$tmp/.golangci.yml" ./...
)

printf 'package dialogue\nimport _ "github.com/notrodans/noxrail/telegram/bot/ui"\n' > "$tmp/telegram/bot/dialogue/violation.go"
rejects 'dialogue imports UI' "from list 'dialogue-core'" depguard
rm "$tmp/telegram/bot/dialogue/violation.go"

printf 'package callback\nimport _ "github.com/notrodans/noxrail/telegram/bot/dialogue/storetest"\n' > "$tmp/telegram/bot/callback/violation.go"
rejects 'production imports storetest' "from list 'production-no-test-support'" depguard
rm "$tmp/telegram/bot/callback/violation.go"

# A transitive optional dependency must fail the graph check independently.
mkdir -p "$tmp/telegram/bot/internal/probe"
printf 'package probe\nimport _ "go.etcd.io/bbolt"\n' > "$tmp/telegram/bot/internal/probe/probe.go"
printf 'package callback\nimport _ "github.com/notrodans/noxrail/telegram/bot/internal/probe"\n' > "$tmp/telegram/bot/callback/violation.go"
(cd "$tmp/telegram/bot" && GOWORK=off go mod edit -require go.etcd.io/bbolt@v1.4.3 && GOWORK=off go mod tidy)
rejects 'bot pulls bbolt through a helper' 'telegram/bot: forbidden resolved dependencies' "$tmp/scripts/check-architecture.sh"
grep -Fxq 'go.etcd.io/bbolt' "$tmp/probe.log"

mkdir "$tmp/telegram/unlisted"
printf 'module example.com/unlisted\n\ngo 1.26.12\n' > "$tmp/telegram/unlisted/go.mod"
rejects 'unlisted workspace module' 'Go module inventory does not match go.work' "$tmp/scripts/modules.sh"
