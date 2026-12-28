SHELL := /bin/bash
.DEFAULT_GOAL := check
.NOTPARALLEL:

.PHONY: check verify lint fmt architecture gate-test test race build compatibility workflows vuln fuzz tools coverage docs schema hooks
check: verify lint architecture gate-test coverage race build compatibility workflows vuln docs

verify:
	@scripts/check-modules.sh verify

lint:
	@scripts/install-tools.sh lint
	@scripts/check-modules.sh lint

fmt:
	@scripts/install-tools.sh lint
	@set -e; modules=$$(scripts/modules.sh); while IFS= read -r dir; do (cd "$$dir" && GOWORK=off "$(CURDIR)/.tools/bin/golangci-lint" fmt --config "$(CURDIR)/.golangci.yml" ./...); done <<< "$$modules"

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

workflows: schema
	@scripts/install-tools.sh actionlint
	@scripts/install-tools.sh zizmor
	@.tools/bin/actionlint
	@.tools/bin/zizmor --offline .github/workflows
	@shellcheck scripts/*.sh .githooks/*

vuln:
	@scripts/install-tools.sh vuln
	@scripts/check-modules.sh vuln

fuzz:
	@cd telegram/bot && GOWORK=off go test -mod=readonly -run='^$$' -fuzz=FuzzCodecRoundtrip -fuzztime=15s ./callback

coverage: test
	@scripts/install-tools.sh cobertura
	@scripts/install-python-tools.sh
	@scripts/check-coverage.sh

schema:
	@scripts/install-python-tools.sh
	@.tools/quality-venv/bin/check-jsonschema --builtin-schema vendor.dependabot .github/dependabot.yml

docs:
	@for tool in agnix typos rumdl lychee; do scripts/install-tools.sh "$$tool" || exit; done
	@.tools/bin/agnix --strict --ignore-inline-suppressions .
	@.tools/bin/typos .
	@.tools/bin/rumdl check . --no-cache
	@.tools/bin/lychee --offline --no-progress '**/*.md'

tools:
	@for tool in lint actionlint zizmor api vuln agnix typos rumdl lychee cobertura; do scripts/install-tools.sh "$$tool" || exit; done
	@scripts/install-python-tools.sh

hooks:
	@current=$$(git config --local --get core.hooksPath || true); [[ -z "$$current" || "$$current" == .githooks ]] || { echo "Existing core.hooksPath: $$current (not overwritten)" >&2; exit 1; }; git config --local core.hooksPath .githooks
