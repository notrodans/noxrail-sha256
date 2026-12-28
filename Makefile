SHELL := /bin/bash
.DEFAULT_GOAL := check
.NOTPARALLEL:

.PHONY: check verify lint fmt architecture gate-test test race build compatibility workflows vuln fuzz tools
check: verify lint architecture gate-test test race build compatibility workflows vuln

verify:
	@scripts/check-modules.sh verify

lint:
	@scripts/install-tools.sh lint
	@scripts/check-modules.sh lint

fmt:
	@scripts/install-tools.sh lint
	@set -e; modules=$$(scripts/modules.sh); while IFS= read -r dir; do (cd "$$dir" && GOWORK=off "$(CURDIR)/.tools/bin/golangci-lint-2.16.0" fmt --config "$(CURDIR)/.golangci.yml" ./...); done <<< "$$modules"

architecture:
	@scripts/check-architecture.sh

gate-test:
	@scripts/install-tools.sh lint
	@scripts/test-architecture.sh

test:
	@scripts/check-modules.sh test

race:
	@scripts/check-modules.sh race

build:
	@scripts/check-modules.sh build

compatibility:
	@scripts/install-tools.sh api
	@scripts/check-compatibility.sh

workflows:
	@scripts/install-tools.sh actionlint
	@scripts/install-tools.sh zizmor
	@.tools/bin/actionlint-1.7.12
	@.tools/bin/zizmor-1.33.1 --offline .github/workflows
	@shellcheck scripts/*.sh

vuln:
	@scripts/install-tools.sh vuln
	@scripts/check-modules.sh vuln

fuzz:
	@cd telegram/bot && GOWORK=off go test -mod=readonly -run='^$$' -fuzz=FuzzCodecRoundtrip -fuzztime=15s ./callback

tools:
	@for tool in lint actionlint zizmor api vuln; do scripts/install-tools.sh "$$tool" || exit; done
