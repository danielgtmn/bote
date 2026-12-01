# Writing channels

A channel is a type with a name and a `Send`:

```go
type Channel interface {
    Name() string
    Send(ctx context.Context, m bote.Message) error
}
```

Put it under `channels/<name>` (in this repository) or in your app.

## Rules

1. **Validate first.** Implement `bote.Validator` and call your `Validate` at the start of `Send`, before any I/O. Start with `m.Validate()` (recipients, content, no line breaks in header fields) and add your own rules; return `bote.Invalid("…")` for a message you can never send. The outbox calls `Validate` on `Enqueue`, so such messages are refused before they are stored.
2. **Say whether to try again.** Wrap errors that retrying will not fix in `bote.Permanent` (the service says the recipient does not exist, the request is malformed). Leave everything else as is: timeouts, 5xx of an HTTP API, rate limits, a refused token an admin may fix.
3. **Reveal secrets late.** Take credentials as `bote.Secret` and call `Reveal` per send (or per connection). Never put them into errors; redact them in your config's `String()`/`GoString()`.
4. **Respect the context.** Stop when `ctx` ends; return `ctx.Err()` (wrapped is fine), never a permanent error for it.
5. **Use what fits your channel**, ignore the rest: a chat channel may use `To` and `Text` only. Document which fields you use.
6. **Use `m.ID`** where the service supports idempotency keys or message ids, so a retry is recognized as the same message.

## Example: a webhook

```go
type Webhook struct {
    URL   string
    Token bote.Secret
    HTTP  *http.Client
}

func (w *Webhook) Name() string { return "webhook" }

func (w *Webhook) Validate(m bote.Message) error {
    if err := m.Validate(); err != nil {
        return err
    }
    if m.Text == "" {
        return bote.Invalid("the webhook needs Text")
    }
    return nil
}

func (w *Webhook) Send(ctx context.Context, m bote.Message) error {
    if err := w.Validate(m); err != nil {
        return err
    }
    token, err := bote.Reveal(ctx, w.Token)
    if err != nil {
        return fmt.Errorf("webhook: token: %w", err)
    }
    body, _ := json.Marshal(map[string]any{"id": m.ID, "to": m.To, "text": m.Text})
    req, _ := http.NewRequestWithContext(ctx, "POST", w.URL, bytes.NewReader(body))
    req.Header.Set("Authorization", "Bearer "+token)
    req.Header.Set("Idempotency-Key", m.ID)
    res, err := w.HTTP.Do(req)
    if err != nil {
        return fmt.Errorf("webhook: %w", err)
    }
    defer res.Body.Close()
    switch {
    case res.StatusCode < 300:
        return nil
    case res.StatusCode == 400 || res.StatusCode == 404 || res.StatusCode == 422:
        return bote.Permanent(fmt.Errorf("webhook: %s", res.Status))
    default:
        return fmt.Errorf("webhook: %s", res.Status) // 401, 429, 5xx: try again
    }
}
```

## Testing

Test against a fake of the service (see `internal/smtptest` for SMTP) and check, for each kind of reply, that `bote.IsPermanent` says what you mean. Then run your channel behind the outbox with `capture`-style assertions on every store in `internal/testdb`.
