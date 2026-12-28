# Agent instructions

Noxrail is a multi-module Go monorepo. Read [CONTEXT.md](CONTEXT.md) and
[VOCABULARY.md](VOCABULARY.md), then the corresponding module's AGENTS.md.

- Preserve native Telego types and routing; changes to ingress must preserve acknowledgement
  semantics and error propagation.
- Keep optional storage dependencies outside telegram/bot. Do not copy application-specific
  business rules into the framework.
- Register handlers during startup, not concurrently with processing.
- Update local contracts and tests when public behavior changes. Prefer focused changes.

Follow [CONTRIBUTING.md](CONTRIBUTING.md) for local quality checks and delivery.
Keep coverage floors monotonic and test changed executable lines.
Use a focused PR; do not bypass CI or release immutable module tags without
maintainer authorization. Run `make check` before proposing a change; use
`make fmt` for explicit formatting. Record which relevant checks were not run.

Test against explicit local fixtures; do not contact Telegram using real bot credentials.
