# Contributing

Noxrail consists of independently versioned Go modules. Applications compose
native Telego handlers and own their business rules. Read the root [context](CONTEXT.md)
and the relevant module's `AGENTS.md`, `CONTEXT.md` and `VOCABULARY.md` before changing a contract.

## Develop

Go 1.26.12 or newer, [mise](https://mise.jdx.dev/), Git with SHA-256 support, GNU Make,
Bash, jq and redis-server are required. The pinned development tools live in `mise.toml`;
GitHub Actions use their official pinned actions. Product Go modules have no tooling dependencies.

```sh
mise install
mise run hooks
mise run check
```

The `hk.pkl` hooks run fast staged-file checks before commit and whole-project Go checks
before push. Hooks are optional; protected GitHub checks enforce the same contracts.
Use `mise run fix` for explicit formatting. `make check` can also run with the pinned tools
on PATH.

Native Go coverage profiles are uploaded to [Codecov](https://app.codecov.io/gh/notrodans/noxrail)
using the official action and OIDC. `codecov.yml` specifies project coverage targets for
modules and 80% patch coverage; examples and the test harness are excluded from production
totals. Local `make test` produces the raw profiles under `.tools/coverage`.

## Changes and review

- Use a focused branch and PR targeting `main`. Describe the contract affected,
  an observable scenario and its acceptance evidence. Prefer a regression test
  for a fix and a runnable example for a new public API.
- Keep unrelated packages independent. The bot module must not depend (even
  transitively) on bbolt, go-redis, MTProto or applications. Store adapters depend
  on the `dialogue.Store` contract; the shared `storetest` suite is test-only.
  Add a new module to `go.work`, specify its dependency policy, and include it
  in the lint, vulnerability and coverage Actions.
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
