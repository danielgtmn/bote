# Components

* [Capture channel (channels/capture)](capture-channel.md) - Keeps messages in memory for tests and development; can be told to fail and waited on.
* [Core package (bote)](core.md) - The root package: Message, Sender, Channel, Validator, Gateway with hooks, Permanent errors and Secrets.
* [examples/basic](example-basic.md) - Runnable program: one mail through the sealed outbox on SQLite to an SMTP server such as Mailpit.
* [internal/smtptest](smtptest.md) - A small SMTP server for tests: STARTTLS or implicit TLS with a generated certificate, AUTH PLAIN/LOGIN, configurable replies.
* [internal/testdb](testdb.md) - The stores the tests run on: memory, SQLite, SQLite with one connection, Postgres; the only package importing database drivers.
* [Mail channel (channels/mail)](mail-channel.md) - SMTP delivery on top of go-mail: builds the mail, reveals the password per send, sorts errors into permanent and temporary.
* [Outbox (outbox)](outbox.md) - A queue of messages in the table bote_outbox on an ablage store, sent in the background with retries, leases and optional sealing.
