# Roadmap

Ideas, roughly in order. Nothing here is promised.

- **More channels**: a generic webhook, chat services (Slack, Microsoft Teams, Matrix), push, text messages through a provider's HTTP API. Each in `channels/<name>`, each following [[Writing Channels|Writing-Channels]].
- **Fallback between channels**: a sender that tries a second mail account when the first fails.
- **Rate limits per channel** in the outbox, for providers with sending quotas.
- **DKIM signing** in the mail channel (go-mail supports it).
- **Scheduled messages**: `Enqueue` with a time to send at.
- **Templates** stay out of the core; maybe a separate small package that turns templates into a `bote.Message`.
