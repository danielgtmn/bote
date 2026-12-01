# Decisions

* [A refused sign-in is retried](auth-failure-retried.md) - Authentication failures at the SMTP server are temporary, not permanent.
* [A short list of allowed dependencies](dependency-policy.md) - Direct dependencies: ablage, panzerschrank, go-mail, golang.org/x; pgx and modernc sqlite for tests and the example. CI enforces it.
* [Credentials are revealed per send](secrets-revealed-late.md) - Channels take a bote.Secret and call Reveal when connecting, never keeping the plain value.
* [Dependencies point inward](dependencies-inward.md) - Channels and the outbox import the core; the core imports neither, and channels never import each other.
* [Every sender says whether to try again](senders-classify-errors.md) - Senders mark errors that retrying cannot fix with bote.Permanent; the outbox relies on it.
* [No database drivers outside tests and the example](no-drivers.md) - Apps bring their driver and pass an ablage.Store; only internal/testdb and examples import drivers, and CI checks it.
* [One Sender interface for channels, gateway and outbox](one-sender-interface.md) - Everything that sends implements bote.Sender, so callers never depend on how a message goes out.
* [Outcomes are written with a version check](version-checked-outcomes.md) - Claiming and recording an outcome both update the row only if its version is unchanged.
* [Releases by hand from main](release-from-main.md) - A manual workflow tags the next version computed from Conventional Commits; no release branch.
* [SMTP through go-mail, not our own](go-mail-for-smtp.md) - The mail channel uses github.com/wneessen/go-mail for the SMTP conversation and MIME; bote adds the interface, outbox and secrets.
* [The outbox can seal stored messages](sealed-outbox.md) - With Config.Box every payload is sealed with panzerschrank under bote-outbox:<id>.
* [The outbox table only grows](outbox-table-only-grows.md) - Columns of bote_outbox are never renamed or dropped; stored payloads of older versions keep opening.
* [TLS by default, never a silent fallback](starttls-required.md) - The mail channel defaults to mandatory STARTTLS; NoTLS cannot be combined with a username.
