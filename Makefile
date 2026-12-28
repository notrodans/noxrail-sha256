SHELL := /bin/bash
.DEFAULT_GOAL := check
.NOTPARALLEL:

.PHONY: check verify lint fmt architecture gate-test test race build compatibility workflows vuln fuzz docs
check: verify lint architecture gate-test test race build compatibility workflows vuln docs

verify:
	@scripts/check-modules.sh verify

lint:
	@scripts/check-modules.sh lint

fmt:
	@set -e; modules=$$(scripts/modules.sh); while IFS= read -r dir; do (cd "$$dir" && GOWORK=off golangci-lint fmt --config "$(CURDIR)/.golangci.yml" ./...); done <<< "$$modules"

architecture:
	@scripts/check-architecture.sh

gate-test:
	@scripts/test-architecture.sh

test:
	@scripts/check-modules.sh test

race:
	@scripts/check-modules.sh race

build:
	@scripts/check-modules.sh build

compatibility:
	@scripts/check-compatibility.sh

workflows:
	@arbitre --profile correctness
	@zizmor --offline .github/workflows
	@shellcheck scripts/*.sh

vuln:
	@scripts/check-modules.sh vuln

fuzz:
	@cd telegram/bot && GOWORK=off go test -mod=readonly -run='^$$' -fuzz=FuzzCodecRoundtrip -fuzztime=15s ./callback

docs:
	@agnix --strict --ignore-inline-suppressions .
	@typos .
	@rumdl check . --no-cache
	@lychee --offline --no-progress '**/*.md'
