# Telegram bot module

## Ingress

Both transports dispatch through the synchronous native Telego HandlerGroup.HandleUpdate
entry point (pinned Telego version; upstream marks this method experimental).
Webhook authenticates the secret header and enforces a configurable body limit.
Successful dispatch yields HTTP 200; failure yields 500. Invalid requests receive 4xx.
The polling loop advances its local offset only after successful dispatch and retries
a failure with bounded backoff, without skipping later updates. Each getUpdates
request has a deadline exceeding the long-poll timeout by 10 seconds. Prefer Telego
WithHTTPClient (standard net/http) for prompt in-flight cancellation; the default
fasthttp caller honors deadlines, not cancellation of an outstanding call.
Applications that own maintenance between polling pages can use polling.DispatchBatch
for ordered dispatch and the same successful-prefix offset contract.
A persistent failure can block polling until resolved. Telegram retains updates for
a limited time; this contract is not an unlimited delivery guarantee.

Ingress may dispatch an update again; it does not retry individual outgoing calls.
A handler should acknowledge a
deliberately handled business rejection by returning nil. Unexpected error details
are exposed to an application OnError observer; default logging includes update ID
and error type only. Replayed updates require application-level idempotency; external
side effects cannot be made exactly-once by HTTP acknowledgement.

## Callbacks and UI

A codec explicitly encodes/decodes typed Go data in a prefix namespace. The complete
wire payload must fit 64 bytes of valid UTF-8; decoding validates the exact prefix
and byte limit.
Callback payloads are untrusted; recheck authorization and state revisions.
UI components return native markup and do not own or mutate application state.

## Dialogue

A dialogue key includes bot, chat, user, optional topic and flow. An Engine manages a
typed Session[Step, Data]; a Flow invokes the registered handler for an active step.
The session includes a unique generation, monotonically increasing version and
inactivity expiry. Start succeeds only if no live session exists. Transition and
Finish compare the complete revision atomically. False means no change was made.
The application chooses what to do on conflict; the engine does not blindly retry.

State expires logically even if an adapter retains stale records until housekeeping.
The in-memory and bbolt adapters offer PurgeExpired; Redis also uses key TTL.
The revision protects state writes only. Application operations requiring atomic
business-state changes must use a store implementation that shares that transaction,
and must not send an external effect before an uncommitted transition.

## Runtime

The runtime starts one ingress explicitly; webhook configuration at Telegram belongs
to the application operator. Use distinct bot deployments for independent applications.
