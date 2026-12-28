# Bot vocabulary

- **Update**: Telegram Bot API event, identified by update_id scoped to its bot.
- **Acknowledgement**: HTTP success or next polling request with offset beyond the event.
- **Callback codec**: typed serializer/deserializer for namespaced inline button payloads.
- **Session**: typed step, draft data, revision and expiry for one dialogue.
- **Revision**: session generation and monotonically increasing version; used in CAS.
- **Transition**: atomic successful replacement of the currently observed revision.
- **Flow**: explicit step-to-handler mapping over an Engine.
