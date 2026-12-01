# Development

```sh
make test            # go vet + go test -race on memory and SQLite
make test-services   # the same with Postgres and Mailpit in Docker
make lint            # shellcheck, script tests, actionlint
```

`scripts/test-services.sh start` starts Postgres 18 and Mailpit and prints `BOTE_TEST_POSTGRES` and `BOTE_TEST_MAILPIT`; with those set, `go test` runs the outbox on Postgres too and sends a real mail through the outbox to Mailpit, then reads it back from Mailpit's API. Ports and container names can be changed, see the script. CI fails if those tests skip.

Tests:

- `bote_test.go`: messages, the gateway and hooks, permanent errors, secrets.
- `channels/mail/mail_test.go`: against `internal/smtptest` (STARTTLS, implicit TLS, AUTH, 4xx/5xx replies).
- `channels/mail/mailpit_test.go`: outbox → gateway → mail → Mailpit.
- `outbox/outbox_test.go`: every store in `internal/testdb` (memory, SQLite, SQLite with one connection, Postgres): retries, failures, transactions, sealing, cleanup, concurrent workers, expired leases.

Releases: see AGENTS.md.
