# R04: Database transactions

Every create, update and delete must run inside `WithinTx`, even when there is only one query. If
any step fails, everything is rolled back, so the database never keeps half of the work.

## Who does what

| Layer      | Responsibility                                                            |
| ---------- | ------------------------------------------------------------------------- |
| Handler    | Calls the service. Never starts a transaction                             |
| Service    | Starts the transaction with `s.tx.WithinTx` and decides what goes into it |
| Repository | Runs the SQL with the `ctx` it receives. Never starts a transaction       |

Do not call `Begin`, `Commit` or `Rollback` yourself. `WithinTx` does it:

- `fn` returns `nil`: commit
- `fn` returns an error or panics: rollback

Reads do not need a transaction, except when a write depends on what was read. Then put both in the
same one.

## Service

Take a `database.Transactor` in the constructor, as `internal/example/service.go` does. One business
action is one transaction:

```go
func (s *Service) Cancel(ctx context.Context, id string) error {
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.store.UpdateStatus(ctx, id, StatusCancelled); err != nil {
			return err // rollback
		}
		if err := s.store.DeleteReservation(ctx, id); err != nil {
			return err // rollback: the status goes back too
		}
		return nil // commit
	})
	if err != nil {
		return err
	}

	// Committed. Cache deletes, emails and calls to other services go here.
	return nil
}
```

**Name the inner parameter `ctx` too, and use only that one inside.** The transaction travels in it.
A query with the outer `ctx` runs outside the transaction and is not rolled back:

```go
// Bad: UpdateStatus gets the outer ctx, so it is saved even if the transaction fails
s.tx.WithinTx(ctx, func(txCtx context.Context) error {
	return s.store.UpdateStatus(ctx, id, StatusCancelled)
})
```

To return a value, declare it before `WithinTx` and set it inside. Use it only when the error is
`nil`.

## Repository

Build queries with `database.Builder` and run them with `r.db.Exec`, `r.db.Query` or
`r.db.QueryRow`. For raw SQL, use `r.db.Conn(ctx)`. All of them join the transaction in `ctx`. Never
use the pool directly.

### Create

Use `RETURNING` to get the new ID, as `internal/example/repository.go` does.

### Update and delete

An update or delete that matches no row is **not** an error in PostgreSQL. Check `RowsAffected` and
return an error, so that the transaction rolls back:

```go
func (r *Repository) UpdateStatus(ctx context.Context, id, status string) error {
	query := database.Builder.
		Update("orders").
		Set("status", status).
		Where(sq.Eq{"id": id})

	tag, err := r.db.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("update order status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrOrderNotFound
	}
	return nil
}
```

Delete works the same way, with `database.Builder.Delete("orders").Where(...)`. If matching no row
is normal for a query, say so in a comment instead of returning an error.

**Never run an update or delete without a `Where`: it changes every row.** An empty `sq.Eq{}` is the
same as no condition, so do not build it from optional filters without checking that it has one.

## When two requests change the same row

A transaction alone does not stop two requests from reading the same old value and overwriting each
other. Choose one:

1. **One query that checks and changes (first choice).** If `RowsAffected` is 0, there was not
   enough stock or no such product:

   ```go
   database.Builder.Update("products").
   	Set("stock", sq.Expr("stock - ?", qty)).
   	Where(sq.Eq{"id": id}).
   	Where(sq.GtOrEq{"stock": qty})
   ```

2. **Lock the row**, when Go code must decide between the read and the write. Add
   `Suffix("FOR UPDATE")` to the select, and do the select and the update in the same `WithinTx`.
   When you lock several rows, always lock them in the same order, such as by ID, to avoid
   deadlocks.

## Inside the transaction

Keep it short: it holds a database connection and can block other requests.

- Validate the input and do slow calculations before it starts.
- No HTTP calls, emails or messages. They are slow and a rollback cannot undo them.
- No cache deletes. Another request could put the old value back before the commit. Delete after
  the commit.
- No goroutines that use its `ctx`. A transaction is one connection and runs one query at a time.
- Close the rows of a query before the next one. `pgx.CollectRows` does it.

## Errors

- Return every error. If you only log it and return `nil`, `WithinTx` tries to commit.
- After a query fails, PostgreSQL refuses every other query in that transaction. Return; do not
  continue or retry inside it.
- Always check the error of `WithinTx` itself: the commit can fail too.

A `WithinTx` inside another is a savepoint: if the inner one fails, its work is undone and the outer
one can continue. Use it only when a step is allowed to fail. Otherwise return the error, so that
everything rolls back.

## Tests

- Service tests without a database use a fake `Transactor`, like `fakeTx` in
  `internal/example/handler_test.go`. It does not roll back, so it cannot prove a rollback.
- When an action has more than one write, test on a real database that a failure in the last one
  leaves nothing saved. Copy `TestCreateInDatabase` in `internal/example/repository_test.go` and run
  `make test-integration`.

## Before you finish

- [ ] Every create, update and delete is called inside `WithinTx`, in the service
- [ ] Every query inside uses the inner `ctx`
- [ ] Every update and delete has a `Where` and checks `RowsAffected`
- [ ] Every error is returned
- [ ] Cache deletes and calls to other services come after the commit
