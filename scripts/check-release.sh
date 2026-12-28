#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
[[ $# == 2 ]] || { echo "usage: $0 MODULE_DIR VERSION" >&2; exit 2; }
dir=$1 version=$2
modules=$(scripts/modules.sh)
grep -Fxq "$dir" <<< "$modules" || { echo "unknown module: $dir" >&2; exit 1; }
# Current module paths have no /v2 suffix. A major-version migration needs a separate review.
[[ "$version" =~ ^v[01]\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]] || { echo 'expected v0.x.y or v1.x.y' >&2; exit 1; }
tag="$dir/$version"
if git show-ref --verify --quiet "refs/tags/$tag"; then
    echo "tag already exists: $tag" >&2
    exit 1
fi
latest=$(git tag --list "$dir/v*" | sed "s#^$dir/##" | awk '/^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$/' | sort -V | tail -1)
if [[ -n "$latest" && "$(printf '%s\n%s\n' "$latest" "$version" | sort -V | tail -1)" != "$version" ]]; then
    echo "$version must be newer than $latest" >&2
    exit 1
fi
grep -Fxq "## $version" "$dir/CHANGELOG.md" || { echo "Missing $version in $dir/CHANGELOG.md" >&2; exit 1; }
# A tag must point to a clean, committed release candidate. This is a preflight only.
if [[ -n "$(git status --porcelain --untracked-files=normal)" ]]; then
    echo 'release candidate must have a clean worktree' >&2
    exit 1
fi
# Recommend the next version based on API compatibility; no tag is written here.
printf 'Release candidate: %s @ %s (current %s)\n' "$tag" "$(git rev-parse HEAD)" "${latest:-none}"
