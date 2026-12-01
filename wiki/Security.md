# Security

What bote protects, and what it leaves to you.

## Header injection

Every field that becomes a header (recipients, sender, reply-to, subject, message id, extra headers, attachment names) is refused if it contains a line break or NUL. Extra headers cannot override headers bote sets itself, and `Bcc` never appears in the message. These checks run before anything is stored or sent.

## Transport

The mail channel requires TLS by default: `StartTLS` fails if the server does not offer it (no silent fallback), `ImplicitTLS` speaks TLS from the start. Certificates are verified against the system roots (or `TLSConfig.RootCAs`), TLS 1.2 or newer. `NoTLS` exists for a server on the same machine or a test catcher and cannot be combined with a username, so a password is never sent unencrypted.

## Credentials

Passwords and tokens are `bote.Secret`s, revealed per connection, printed as `[secret]`, never part of errors. With `bote.Sealed` they are only ever stored sealed (AES-256-GCM through panzerschrank, bound to their name).

## Stored messages

Without `outbox.Config.Box`, the outbox table holds messages in the clear: whoever reads the database reads the queued and recently sent mail, including links in it. Set `Box` when messages carry anything sensitive, and shorten `KeepSent`. The last error of a message is stored in the clear; channels must keep secrets out of errors.

## What bote does not do

- Protect against an attacker in the app's process or with the key file.
- Check what you send: rate limits per recipient, abuse prevention and consent are up to the app (a `BeforeSend` hook is a good place).
- Sign mail (DKIM) or set up SPF/DMARC; that is the mail server's or provider's job today.
