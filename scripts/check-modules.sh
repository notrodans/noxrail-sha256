#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
root=$PWD
modules=$(scripts/modules.sh)
mode=${1:?verify, lint, test, race, build or vuln expected}
case "$mode" in test|race) command -v redis-server >/dev/null || { echo 'redis-server is required for the Redis contract tests' >&2; exit 1; } ;; esac
while IFS= read -r dir; do
    (
        cd "$dir"
        export GOWORK=off
        printf '\n== %s: %s ==\n' "$dir" "$mode"
        case "$mode" in
            verify)
                go mod edit -json | jq -e '((.Replace // []) | length) == 0' >/dev/null || { echo 'Released modules must not contain replace directives' >&2; exit 1; }
                go mod tidy -diff
                go mod verify
                ;;
            lint) GOWORK="$root/go.work" "${GOLANGCI_LINT:-$root/.tools/bin/golangci-lint}" run --config "$root/.golangci.yml" ./... ;;
            test)
                go test -mod=readonly -count=1 ./...
                mkdir -p "$root/.tools/coverage"
                # Instrument production packages across package-level tests; neither
                # example executables nor the test-only contract harness inflate totals.
                coverpkg=$(GOWORK="$root/go.work" go list -mod=readonly -f '{{if ne .Name "main"}}{{.ImportPath}}{{end}}' ./... | awk 'NF && !/\/dialogue\/storetest(\/|$)/' | paste -sd, -)
                [[ -n "$coverpkg" ]] || { echo "No production packages in $dir" >&2; exit 1; }
                GOWORK="$root/go.work" go test -mod=readonly -count=1 -covermode=atomic -coverpkg="$coverpkg" -coverprofile="$root/.tools/coverage/${dir//\//-}.cover.out" ./...
                ;;
            race)
                go test -mod=readonly -race -count=1 ./...
                GOWORK="$root/go.work" go test -mod=readonly -race -count=1 ./...
                ;;
            build)
                go build -mod=readonly ./...
                GOWORK="$root/go.work" go build -mod=readonly ./...
                ;;
            vuln)
                # Invoke the selected compiler directly rather than a wrapper whose
                # exec may otherwise report a different toolchain to go/packages.
                goroot=$(go env GOROOT)
                PATH="$goroot/bin:$PATH" GOTOOLCHAIN=local "${GOVULNCHECK:-$root/.tools/bin/govulncheck}" ./...
                ;;
            *) echo "unknown module check: $mode" >&2; exit 2 ;;
        esac
    )
done <<< "$modules"
