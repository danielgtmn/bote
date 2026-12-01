# Concepts

* [At-least-once delivery](at-least-once.md) - The outbox may send a message twice but never loses one; the stable message id lets receivers recognize duplicates.
* [Hooks](hooks.md) - BeforeSend and AfterSend callbacks around every send through a Gateway.
* [Lease](lease.md) - How the outbox reserves a message for one worker: next_attempt moves Lease ahead, guarded by the row version.
* [Message](message.md) - What the app wants delivered: recipients, subject, text and HTML, attachments, headers, tags, an optional channel and id.
* [Permanent errors](permanent-error.md) - Errors marked with bote.Permanent mean retrying will not help; everything else is worth another try.
* [Secret](secret.md) - A credential a channel reveals when it connects: plain, sealed with panzerschrank, or computed by a function.
* [Sender and Channel](sender.md) - The one interface everything that sends implements; a Channel is a Sender with a name.
