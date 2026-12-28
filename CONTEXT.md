# Repository context

Noxrail is a collection of reusable libraries; an application composes them explicitly
and owns its data, deployment, authorization, idempotency and business decisions.

The bot module owns HTTP Bot API ingress and presentation-state contracts. Its store
interface has separate memory, bbolt and Redis implementations. The bot module does not
import the bbolt or Redis adapter modules. Applications can use other storage
implementations through the public dialogue.Store contract.

Contracts and invariants live beside each module. This root describes only common
composition and dependency boundaries.
