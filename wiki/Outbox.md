# Outbox

The outbox stores messages in the table `bote_outbox` of an ablage store and sends them in the background through any `bote.Sender` (a channel or a gateway).

```go
ob, err := outbox.New(outbox.Config{Store: store, Sender: gw})
err = store.Migrate(ctx)
go ob.Run(ctx)
```

## Queueing

- `Send(ctx, m)` / `Enqueue(ctx, m) (id, error)`: store and wake `Run`. The message is checked first with the sender's `Validate`; one that can never go out is refused with a permanent error and not stored.
- `EnqueueTx(ctx, tx, m)`: inside `store.Tx`, so the message exists only if your transaction commits. Call `ob.Notify()` after the commit to send at once; otherwise `Run` finds it within `PollInterval`.

```go
err := store.Tx(ctx, func(tx ablage.Store) error {
    if err := orders.With(tx).Create(ctx, &o); err != nil {
        return err
    }
    _, err := ob.EnqueueTx(ctx, tx, confirmation(o))
    return err
})
if err == nil {
    ob.Notify()
}
```

`Message.ID` is set to the outbox id if empty, so retries carry the same id (and, for mail, the same Message-ID).

## Sending

`Run(ctx)` loops until `ctx` ends: it claims up to `BatchSize` due messages, sends them one after the other, and sleeps until `Send`/`Notify` wakes it or `PollInterval` passes. Instead of `Run`, call `Process(ctx)` from your own scheduler.

Each attempt:

1. **Claim**: the attempt is counted and `next_attempt` moved `Lease` ahead, only if nobody else changed the row since it was read. Of several workers exactly one wins.
2. **Send** with `SendTimeout`.
3. **Record**, again only if the row is unchanged since the claim:
   - accepted → `sent`;
   - permanent error, or `MaxAttempts` reached → `failed`, and `OnFailed` is called;
   - otherwise → stays `pending`, `next_attempt = now + Backoff(attempt)`, `last_error` set.

If a worker dies after claiming, the message is due again after `Lease`, and another worker takes it. If `Run` is stopped while a send is running, the attempt is not counted.

**At least once.** If the process stops after the server accepted a message but before the outbox wrote it down, the message is sent again. The same Message-ID lets mail clients and servers recognize the duplicate.

## Settings

| Config | Default | |
|---|---|---|
| `MaxAttempts` | 10 | |
| `Backoff` | 30 s, doubled, at most 6 h, ±20 % jitter | ten attempts span about a day |
| `SendTimeout` | 1 min | |
| `Lease` | 5 min | must be longer than `SendTimeout` |
| `BatchSize` | 20 | |
| `PollInterval` | 5 s | |
| `KeepSent`, `KeepFailed` | 7 days, 30 days | negative keeps them for good; `Run` calls `Cleanup` every 10 minutes |
| `Box` | none | seal stored messages, see [[Credentials]] |
| `OnFailed` | none | called when a message is given up |

## Looking and acting

- `Get(ctx, id)` → `Entry` (state, attempts, last error, times; no contents).
- `Message(ctx, id)` → the stored `bote.Message`, opened if sealed.
- `List(ctx, ListOptions{State: outbox.Failed})` → newest first.
- `Retry(ctx, id)` → a failed message back to pending, attempts reset.
- `Cancel(ctx, id)` → remove a pending message.
- `Cleanup(ctx)` → delete old sent and failed messages.

## Several processes

Any number of `Run` loops on the same database share the work. On SQLite use the settings from Getting Started (WAL, busy timeout, `_txlock=immediate`).
