#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
root=$PWD
modules=$(scripts/modules.sh)

# depguard owns direct import rules. This independently checks the resolved graph,
# including modules which are declared but unused and indirect package imports.
while IFS= read -r dir; do
    case "$dir" in
        telegram/bot)
            forbidden='^(github[.]com/notrodans/noxrail/telegram/store/|github[.]com/redis/go-redis(/|$)|go[.]etcd[.]io/bbolt(/|$))' ;;
        telegram/store/bbolt)
            forbidden='^(github[.]com/notrodans/noxrail/telegram/store/redis(/|$)|github[.]com/redis/go-redis(/|$))' ;;
        telegram/store/redis)
            forbidden='^(github[.]com/notrodans/noxrail/telegram/store/bbolt(/|$)|go[.]etcd[.]io/bbolt(/|$))' ;;
        *) echo "No dependency policy for module $dir" >&2; exit 1 ;;
    esac
    forbidden="$forbidden|^github[.]com/gotd/"
    (
        cd "$dir"
        declared=$(GOWORK=off go list -mod=readonly -m -f '{{.Path}}' all)
        standalone=$(GOWORK=off go list -mod=readonly -deps -f '{{.ImportPath}}' ./...)
        workspace=$(GOWORK="$root/go.work" go list -mod=readonly -deps -f '{{.ImportPath}}' ./...)
        matches=$(printf '%s\n%s\n%s\n' "$declared" "$standalone" "$workspace" | awk -v forbidden="$forbidden" '$0 ~ forbidden || ($0 ~ /^github[.]com\/notrodans\// && $0 !~ /^github[.]com\/notrodans\/noxrail(\/|$)/)' | sort -u)
        if [[ -n "$matches" ]]; then
            printf '%s: forbidden resolved dependencies:\n%s\n' "$dir" "$matches" >&2
            exit 1
        fi
        printf '%s: dependency graph OK\n' "$dir"
    )
done <<< "$modules"
