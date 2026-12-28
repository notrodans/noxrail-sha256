# Noxrail

Go libraries for building Telegram-first applications. Noxrail uses Telego for HTTP Bot API
and provides synchronous update ingress, typed interaction helpers and optional dialogue stores.

## Develop

Use Go 1.26.11 or newer. From the repository root:

```sh
go test ./telegram/bot/... ./telegram/store/bbolt/... ./telegram/store/redis/...
go test -race ./telegram/bot/... ./telegram/store/bbolt/... ./telegram/store/redis/...
```

The Redis adapter integration tests spawn an isolated redis-server/Valkey on a temporary
Unix socket. Install redis-server/Valkey to run them; without it those tests skip.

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

The modules resolve each other locally using go.work and the adapter modules'
pre-release local replacements. The Go import prefix is
github.com/notrodans/noxrail. Each module has its own go.mod.

The dialogue example uses in-memory presentation state and does not create a durable
commercial record. Choose a persistent store for state that must survive restart.
