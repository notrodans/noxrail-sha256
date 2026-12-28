# Contributing

Noxrail consists of independently versioned Go modules. Applications compose
native Telego handlers and own their business rules. Read the root [context](CONTEXT.md)
and the relevant module's `AGENTS.md`, `CONTEXT.md` and `VOCABULARY.md` before changing a contract.

## Develop

Go 1.26.12 or newer, Python 3.14.10 (see `.python-version`), Git with SHA-256 support,
GNU Make, Bash, jq, curl, tar, sha256sum, shellcheck and redis-server are required
for the Linux amd64 quality runner. Run `make tools` to install pinned and
checksum-verified engineering tools into `.tools`, outside product modules.
Go tests also run directly on supported Go platforms; the Redis integration
fixture uses an isolated Unix socket.

```sh
git switch -c feat/my-change
make fmt
make check
```

`make check` runs manifest verification, lint (including depguard), dependency
graph checks and negative policy fixtures, standalone and workspace tests/builds,
race detection, coverage, API and released-adapter compatibility, CI lint,
vulnerability scans, and agent/documentation checks. Checks do not
format or rewrite committed manifests; run `make fmt` explicitly. Run
`make fuzz` to exercise callback encoding with the native Go fuzzer.

Run `make coverage` for per-module production statement coverage and changed-line
coverage. Profiles and Cobertura/Markdown reports are written under `.tools/coverage`.
The committed `.coverage-floors.tsv` records a non-decreasing floor by module;
raise it as coverage improves, never lower it to pass a check. `diff-cover` requires
80% coverage of changed executable production lines against `origin/main` (CI uses
the PR's actual base revision). Examples and the shared test harness are excluded
from production totals, and tests still compile and run.

Use `make hooks` to opt in to repository-local Git hooks. Pre-commit scans only
staged file contents for formatting; pre-push runs the existing Make
checks. Hooks are convenience, not a bypass of protected CI. Keep the aggregate
check current instead of introducing a second toolchain configuration.

## Changes and review

- Use a focused branch and PR targeting `main`. Describe the contract affected,
  an observable scenario and its acceptance evidence. Prefer a regression test
  for a fix and a runnable example for a new public API.
- Keep unrelated packages independent. The bot module must not depend (even
  transitively) on bbolt, go-redis, MTProto or applications. Store adapters depend
  on the `dialogue.Store` contract; the shared `storetest` suite is test-only.
  Add a new module to `go.work` and specify its dependency policy explicitly.
- Preserve synchronous admission and successful-prefix acknowledgement; test
  durable application recovery separately from Telegram external effects.
  Use local fixtures rather than real Telegram credentials.
- A deliberately changed public API needs an agreed compatibility plan.
  `make compatibility` checks incompatible signatures against each module's
  latest stable tag and runs released store adapter tests against the candidate
  bot module. A temporary replacement is created only in the isolated test copy.
- Do not weaken a gate to pass it. Explain narrow `nolint` directives and update
  any relevant contract documentation with the code. Security exceptions require
  maintainer approval, a specific reason and a review date.
- Write concise Conventional Commit messages. Dependency updates are grouped by
  module in Dependabot and delayed by a seven-day cooldown for new releases.

## Release

Each published module has its own changelog and tag, for example
`telegram/bot/v0.1.1`. Changes in one module do not require a release of every module.
Maintainers choose the version, record it in the module changelog through a PR,
and run the [Release preflight](https://github.com/notrodans/noxrail/actions/workflows/release.yml)
workflow on `main` for the specific module/version. It validates the exact revision
and quality gates without writing a tag. After all checks pass, review the
changelog and create the annotated tag for that verified revision. Publish its
release notes, and verify `go mod download <module>@<version>` in a fresh consumer.
Never force-update or reuse a published tag. A breaking major version requires
its own Go module-path migration review.
