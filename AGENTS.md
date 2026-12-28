# Agent instructions

Noxrail is a multi-module Go monorepo. Read [CONTEXT.md](CONTEXT.md) and
[VOCABULARY.md](VOCABULARY.md), then the corresponding module's AGENTS.md.

- Preserve native Telego types and routing; changes to ingress must preserve acknowledgement
  semantics and error propagation.
- Keep optional storage dependencies outside telegram/bot. Do not copy application-specific
  business rules into the framework.
- Register handlers during startup, not concurrently with processing.
- Update local contracts and tests when public behavior changes. Prefer focused changes.

Validate from the repository root:

```sh
go test ./telegram/bot/... ./telegram/store/bbolt/... ./telegram/store/redis/...
go test -race ./telegram/bot/... ./telegram/store/bbolt/... ./telegram/store/redis/...
```

Test against explicit local fixtures; do not contact Telegram using real bot credentials.
