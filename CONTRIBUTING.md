# Contributing

Noxrail consists of independently versioned Go modules. Applications compose
native Telego handlers and own their business rules. Read the root [context](CONTEXT.md)
and the relevant module's `AGENTS.md`, `CONTEXT.md` and `VOCABULARY.md` before changing a contract.

## Develop

Go 1.26.12 or newer, Git with SHA-256 support, GNU Make, Bash, jq, curl, tar,
sha256sum, shellcheck and redis-server are required for the Linux amd64 quality
runner. The Go tests also run directly on supported Go platforms; the Redis
integration fixture uses an isolated Unix socket. `make tools` installs pinned
engineering tools into `.tools/bin`, outside the product modules.

```sh
git switch -c feat/my-change
make fmt
make check
```

`make check` runs manifest verification, lint (including depguard), dependency
graph checks (including negative policy fixtures), standalone and workspace tests/builds, race detection, API and
released-adapter compatibility, CI lint and vulnerability scanning. Checks do
not format or rewrite committed manifests; use `make fmt` to format explicitly.
Run `make fuzz` to exercise callback encoding with the native Go fuzzer.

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
  any relevant contract documentation with the code.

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
