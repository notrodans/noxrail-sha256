# Noxrail

Go libraries for building Telegram-first applications. Noxrail uses Telego for HTTP Bot API
and provides synchronous update ingress, typed interaction helpers and optional dialogue stores.

## Install

Use Go 1.26.12 or newer:

```sh
go get github.com/notrodans/noxrail/telegram/bot@v0.1.0
```

Optional persistence adapters are independent modules:

```sh
go get github.com/notrodans/noxrail/telegram/store/bbolt@v0.1.0
go get github.com/notrodans/noxrail/telegram/store/redis@v0.1.0
```

## Develop

Run the repository quality gates from its root:

```sh
mise run check
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for tooling, isolated fixtures, compatibility
checks and the release process.

## Run an example

Set TELEGRAM_TOKEN using a secret source rather than committing it to the repository.
The examples make real Telegram requests when run with a real token.

```sh
go run ./telegram/bot/examples/echo -mode polling
go run ./telegram/bot/examples/dialogue -mode polling
```

The examples use the native Telego HTTP caller with a standard context-aware HTTP client.
Start only one ingress per bot. For webhook mode, configure a publicly accessible HTTPS
endpoint and matching setWebhook secret. Run the application behind the HTTPS reverse proxy:

```sh
go run ./telegram/bot/examples/echo -mode webhook -listen 127.0.0.1:8080 -path /telegram
```

Set TELEGRAM_WEBHOOK_SECRET first. The runtime binds the HTTP listener; the application
operator registers the external HTTPS webhook and secret in Bot API. Polling requires that
the bot has no outgoing webhook configured.

## Modules

- [telegram/bot](telegram/bot/CONTEXT.md): native routing, polling/webhook,
  typed callbacks, dialogue engine, middleware, UI and examples.
- [telegram/store/bbolt](telegram/store/bbolt/CONTEXT.md): persistent local dialogue state.
- [telegram/store/redis](telegram/store/redis/CONTEXT.md): optional Redis dialogue state.

The repository's `go.work` resolves the local modules together. Each module has
its own `go.mod` and independently versioned Git tags. Test a module outside the
workspace with `GOWORK=off go test -mod=readonly ./...` from its directory.
Release tags follow the module directory, for example `telegram/bot/v0.1.0`.

The dialogue example uses in-memory presentation state and does not create a durable
commercial record. Choose a persistent store for state that must survive restart.

## License

[Apache License 2.0](LICENSE).
