# Bot module

Read [CONTEXT.md](CONTEXT.md) and [VOCABULARY.md](VOCABULARY.md). Use native Telego
HandlerGroup and Context. Ingress must propagate errors; callback payloads must be at most
64 bytes including their prefix. Update tests when changing these contracts.

The shared dialogue/storetest contract is used by optional adapter modules. Keep
the core independent of concrete bbolt/Redis implementations.
