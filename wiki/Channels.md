# Channels

A channel delivers a `bote.Message` one way. Each has a name (unique in a gateway) and decides which fields it uses.

## mail

SMTP through [go-mail](https://github.com/wneessen/go-mail).

| Config | Default | |
|---|---|---|
| `Name` | `"mail"` | name in a gateway |
| `Host` | required | |
| `Port` | 587, or 465 with `ImplicitTLS` | |
| `Security` | `StartTLS` | `StartTLS` (required, never falls back), `ImplicitTLS`, `NoTLS` (local servers only; refused together with a `Username`) |
| `TLSConfig` | system roots | e.g. `RootCAs` for a private CA |
| `Username`, `Password` | none | `Password` is a `bote.Secret`, see [[Credentials]]; the mechanism (PLAIN, LOGIN, CRAM-MD5, SCRAM) is picked from what the server offers |
| `From` | none | default sender; a message without `From` and a channel without it is invalid |
| `HELO` | `"localhost"` | |
| `Timeout` | 30 s | per connection and step; the context's deadline applies too |

What a message becomes:

- `Text` and `HTML` → `multipart/alternative`; only one of them → a single part.
- `Attachments` with `ContentID` → inline parts (`<img src="cid:logo">`), others → attachments.
- `ID` → `Message-ID: <id@sender-domain>`, so a message sent again after a retry has the same Message-ID. The outbox sets `ID` to its own id.
- `Headers` → extra headers. Headers bote sets itself (From, To, Subject, Message-ID, Date, Content-Type, …) cannot be set there.
- `Bcc` → envelope recipients only, never a header.

Each `Send` opens a connection and closes it again. That keeps a changed password effective at once and nothing idle; for an app's own mail (sign-ups, resets, notifications) it is plenty.

Errors:

| Situation | Permanent? |
|---|---|
| invalid message (address, line break in a header field, …) | yes |
| 5xx reply (unknown mailbox, rejected content) | yes |
| 4xx reply (greylisting, mailbox full, rate limit) | no |
| server unreachable, connection dropped, timeout | no |
| sign-in refused | no: an admin may fix the password while the message waits |
| password cannot be opened (wrong key or name) | no, same reason |

## capture

Keeps messages in memory. For tests and development.

```go
c := capture.New("mail")
// … the code under test sends …
last, _ := c.Last()
c.Fail(errors.New("busy"), bote.Permanent(errors.New("refused"))) // the next two sends fail
c.Wait(ctx, 3)                                                      // until 3 are recorded
```

It validates messages like every channel (`Message.Validate`), but not the mail-specific rules; test those against `channels/mail`.

## Your own

See [[Writing Channels|Writing-Channels]].
