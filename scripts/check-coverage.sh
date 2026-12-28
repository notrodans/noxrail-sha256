#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
root=$PWD
modules=$(scripts/modules.sh)
base=$(git rev-parse --verify "${COVERAGE_BASE:-origin/main}^{commit}")
floors=.coverage-floors.tsv
# Require one integer floor per module; no omissions, duplicates, or silent exclusions.
awk 'NF && $0 !~ /^#/ { if (NF!=2 || $2 !~ /^[0-9]+$/ || $2<0 || $2>100 || seen[$1]++) exit 1; print $1 }' "$floors" | sort > .tools/coverage/floor-modules.txt
if [[ "$modules" != "$(cat .tools/coverage/floor-modules.txt)" ]]; then
    echo 'Coverage floors must match all workspace modules' >&2; exit 1
fi
if git cat-file -e "$base:$floors" 2>/dev/null; then
    old=$(git show "$base:$floors")
    while read -r dir floor; do
        [[ "$dir" == \#* || -z "$dir" ]] && continue
        current=$(awk -v d="$dir" '$1==d {print $2}' "$floors")
        [[ -n "$current" && "$current" -ge "$floor" ]] || { echo "$dir: coverage floor cannot be lowered or removed" >&2; exit 1; }
    done <<< "$old"
fi
summary=.tools/coverage/summary.md
printf '## Go statement coverage\n\n| Module | Measured | Required |\n|---|---:|---:|\n' > "$summary"
reports=()
failed=0
while IFS= read -r dir; do
    profile="$root/.tools/coverage/${dir//\//-}.cover.out"
    [[ -s "$profile" ]] || { echo "Missing coverage profile: $dir" >&2; exit 1; }
    measured=$(cd "$dir" && GOWORK="$root/go.work" go tool cover -func "$profile" | awk '$1=="total:"{sub(/%$/, "", $NF); print $NF}')
    [[ "$measured" =~ ^[0-9]+([.][0-9]+)?$ ]] || { echo "Invalid measured coverage: $dir" >&2; exit 1; }
    floor=$(awk -v d="$dir" '$1==d {print $2}' "$floors")
    printf '| %s | %s%% | %s%% |\n' "$dir" "$measured" "$floor" >> "$summary"
    if ! awk -v actual="$measured" -v minimum="$floor" 'BEGIN {exit !(actual>=minimum)}'; then
        echo "$dir: coverage $measured% is below $floor%" >&2; failed=1
    fi
    # The converter runs from the module root, then the XML is normalized to
    # repository paths so a nested module cannot silently evade diff-cover.
    raw="$profile.raw.xml"
    (cd "$dir" && GOWORK="$root/go.work" "$root/.tools/bin/gocover-cobertura" -strict -ignore-non-code-lines < "$profile" > "$raw")
    python3 scripts/normalize-coverage.py "$dir" < "$raw" > "$profile.xml"
    rm "$raw"
    reports+=("$profile.xml")
done <<< "$modules"
cat "$summary"
if [[ -n "${GITHUB_STEP_SUMMARY:-}" ]]; then cat "$summary" >> "$GITHUB_STEP_SUMMARY"; fi
# Measure changed executable lines, excluding tests, examples and the test harness.
if ! .tools/quality-venv/bin/diff-cover "${reports[@]}" --compare-branch "$base" --fail-under 80 --show-uncovered --include-untracked --include 'telegram/**/*.go' --exclude '**/*_test.go' '**/examples/**' '**/dialogue/storetest/**' --format "markdown:.tools/coverage/diff.md"; then failed=1; fi
if [[ -s .tools/coverage/diff.md ]]; then
    cat .tools/coverage/diff.md
    if [[ -n "${GITHUB_STEP_SUMMARY:-}" ]]; then cat .tools/coverage/diff.md >> "$GITHUB_STEP_SUMMARY"; fi
fi
exit "$failed"
