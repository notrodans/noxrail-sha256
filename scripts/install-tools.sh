#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
root=$PWD
bin="$root/.tools/bin"
mkdir -p "$bin"

# Release archives are fixed to Linux amd64, the supported CI/development runner.
# Go-built tools use the caller's Go installation and the public Go checksum database.
archive_tool() {
    local name=$1 version=$2 url=$3 sum=$4 member=$5
    local target="$bin/$name-$version" tmp
    if [[ -x "$target" ]]; then
        ln -sfn "$(basename "$target")" "$bin/$name"
        return
    fi
    [[ "$(uname -s)/$(uname -m)" == Linux/x86_64 ]] || {
        echo "Install $name $version for your platform" >&2
        return 1
    }
    tmp=$(mktemp -d)
    (
        trap 'rm -rf -- "$tmp"' EXIT
        curl --fail --silent --show-error --location --proto '=https' --proto-redir '=https' --retry 2 -o "$tmp/tool.tar.gz" "$url"
        printf '%s  %s\n' "$sum" "$tmp/tool.tar.gz" | sha256sum --check
        tar -xzf "$tmp/tool.tar.gz" -C "$tmp" "$member"
        install -m 0755 "$tmp/$member" "$target"
    )
    ln -sfn "$(basename "$target")" "$bin/$name"
}

go_tool() {
    local name=$1 version=$2 pkg=$3 target="$bin/$1-$2" tmp built current
    current=$(go env GOVERSION)
    if [[ -x "$target" ]]; then
        built=$(go version -m "$target" | sed -n "1s/.*[[:space:]]//p")
        if [[ "$built" == "$current" ]]; then
            ln -sfn "$(basename "$target")" "$bin/$name"
            return
        fi
    fi
    tmp=$(mktemp -d)
    (
        trap 'rm -rf -- "$tmp"' EXIT
        GOWORK=off GOBIN="$tmp" go install "$pkg@$version"
        install -m 0755 "$tmp/$name" "$target"
    )
    ln -sfn "$(basename "$target")" "$bin/$name"
}

case "${1:-}" in
    lint)
        archive_tool golangci-lint 2.16.0 \
            https://github.com/golangci/golangci-lint/releases/download/v2.16.0/golangci-lint-2.16.0-linux-amd64.tar.gz \
            9bb2f6f4a1d527a30f4dbf185efcb6435e86578f3bef62eb0a476467ca15e758 \
            golangci-lint-2.16.0-linux-amd64/golangci-lint
        ;;
    actionlint)
        archive_tool actionlint 1.7.12 \
            https://github.com/rhysd/actionlint/releases/download/v1.7.12/actionlint_1.7.12_linux_amd64.tar.gz \
            8aca8db96f1b94770f1b0d72b6dddcb1ebb8123cb3712530b08cc387b349a3d8 actionlint
        ;;
    zizmor)
        archive_tool zizmor 1.33.1 \
            https://github.com/zizmorcore/zizmor/releases/download/v1.33.1/zizmor-x86_64-unknown-linux-gnu.tar.gz \
            3e6a301c7a820a2501915f5a9de8c0486da82bdec7965f068477538a98743d43 zizmor
        ;;
    agnix)
        archive_tool agnix 0.68.0 \
            https://github.com/agent-sh/agnix/releases/download/v0.68.0/agnix-x86_64-unknown-linux-gnu.tar.gz \
            2845274d9550ccff6d47a2d6c94b68997465bcfd2efd72feb2ccd18dba8571d0 agnix
        ;;
    typos)
        archive_tool typos 1.53.0 \
            https://github.com/crate-ci/typos/releases/download/v1.53.0/typos-v1.53.0-x86_64-unknown-linux-musl.tar.gz \
            e9f7ad767336661a22b4977e929bdb8fef3d3d1ddb630e0cace651058e762681 ./typos
        ;;
    rumdl)
        archive_tool rumdl 0.4.4 \
            https://github.com/rvben/rumdl/releases/download/v0.4.4/rumdl-v0.4.4-x86_64-unknown-linux-gnu.tar.gz \
            ca0b6e1508e57ff0dfb370ac6567e08a969a8e89354b31ab41bbf3554e68388e rumdl
        ;;
    lychee)
        archive_tool lychee 0.25.0 \
            https://github.com/lycheeverse/lychee/releases/download/lychee-v0.25.0/lychee-x86_64-unknown-linux-gnu.tar.gz \
            740b9737c542a8fb3f78e1c56542b72963b510c7183c2af15730d6f050d6481f lychee-x86_64-unknown-linux-gnu/lychee
        ;;
    cobertura)
        go_tool gocover-cobertura v1.6.0 github.com/boumenot/gocover-cobertura
        ;;
    api)
        go_tool apidiff v0.0.0-20261210151726-b1bff2ab1152 golang.org/x/exp/cmd/apidiff
        ;;
    vuln)
        go_tool govulncheck v1.11.0 golang.org/x/vuln/cmd/govulncheck
        ;;
    *) echo "usage: $0 lint|actionlint|zizmor|api|vuln|agnix|typos|rumdl|lychee|cobertura" >&2; exit 2 ;;
esac
