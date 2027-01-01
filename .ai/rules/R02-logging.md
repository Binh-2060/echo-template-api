# R02: Logging

Write logs as JSON, with Zap first and `slog` second, at the right level, and never with sensitive data.

## Which logger

1. **Zap is the first option.** Pass the `*zap.Logger` from `main.go` through the constructor, like
   any other dependency. Do not create another logger, and do not use `zap.L()` or `zap.S()`: they
   are not set up here and write nothing.
2. **`slog` is the second option.** Use it where no Zap logger is passed in, or where the line needs
   the `request_id`. It writes through Zap, so the output is the same JSON.

```go
// First option: Zap, with typed fields
s.log.Warn("payment provider is slow, retrying", zap.String("order_id", order.ID), zap.Int("attempt", attempt))

// Second option: slog, which adds the request_id found in ctx
slog.WarnContext(ctx, "payment provider is slow, retrying", "order_id", order.ID, "attempt", attempt)
```

Zap does not read `ctx`, so its lines have no `request_id` unless you add that field yourself. With
`slog`, always use the `Context` functions when there is a `ctx`.

Do not use:

- `fmt.Print*` or `println`: the output is plain text, not JSON.
- `log.Print*`: plain text before the logger is set up; after that it is always `info`, with no
  fields and no `request_id`.
- `log.Fatal*` or `log.Panic*`: they also stop the program. Return the error instead; only `main`
  may exit.

## Which level

Check from the top and take the first that fits. `info` is the last option.

| Level   | Use when                                             | Example                       |
| ------- | ---------------------------------------------------- | ----------------------------- |
| `error` | Something failed and someone must look at it         | Cannot connect to PostgreSQL  |
| `warn`  | Something is wrong, but the system continues         | Redis is down, cache is off   |
| `debug` | Details that help only while finding a problem       | Which branch a rule took      |
| `info`  | A rare, important event that is always worth keeping | Redis is back, cache is on    |

Do not use `info` for "start", "end" or "got here" messages. If it runs on every request, it is
`debug` or not needed.

The level is fixed to `info` in `internal/platform/config/log.go`, so `debug` lines are not shown
unless you change it there.

## Do not log twice

The request logger already writes one line per request, with the status, latency, user, bodies and
the returned error. So:

- Do not log the request, the response or their bodies again.
- Either return an error or log it, not both. In handlers, services and repositories, return it
  with context: `fmt.Errorf("insert order: %w", err)`.
- Log an error yourself only when you do not return it, such as a failed cache write.

## Sensitive data

**Only the request logger hides sensitive values, and only in JSON bodies, query parameters and the
`Authorization` header. Your own Zap and `slog` lines are written as they are.**

Never log:

- Passwords, PINs, OTPs, tokens, JWTs, API keys, private keys, cookies or session IDs
- Phone numbers, card numbers, CVV or other personal data
- `Authorization` headers, or database and Redis URLs, which contain the password
- Whole structs, requests or configs, such as `zap.Any("user", user)`. They can contain any of these

Log an ID instead: `zap.String("user_id", user.ID)`.

Error messages are not hidden either, so never put these values in an error. Do not put them in a
URL path: the request log shows it.

When you add a sensitive field to a request or response, check that `isSensitive` in
`internal/platform/httpx/middleware/request_logger.go` matches its name. If not, add it there with
a test.

## Message style

- A short, fixed message. Put values in fields, not in the text, so logs can be searched.
- Field names in `snake_case`. Use `zap.Error(err)` for errors, or `"error", err` in `slog`.

```go
// Bad
log.Info(fmt.Sprintf("order %s failed: %v", id, err))

// Good
log.Error("send order email failed", zap.String("order_id", id), zap.Error(err))
```
