#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
expected=$(cat .python-version)
actual=$(python3 -c 'import platform; print(platform.python_version())')
[[ "$actual" == "$expected" ]] || { echo "Python $expected is required for pinned engineering tools; found $actual" >&2; exit 1; }
venv="$PWD/.tools/quality-venv"
lock=$(sha256sum scripts/quality-requirements.txt | cut -d' ' -f1)
if [[ -x "$venv/bin/python" && -r "$venv/.requirements-sha" && "$(cat "$venv/.requirements-sha")" == "$lock" ]]; then
    exit 0
fi
mkdir -p .tools
python3 -m venv "$venv"
"$venv/bin/python" -m pip --disable-pip-version-check install --only-binary=:all: --require-hashes --no-deps -r scripts/quality-requirements.txt
"$venv/bin/python" -m pip check
printf '%s\n' "$lock" > "$venv/.requirements-sha"
