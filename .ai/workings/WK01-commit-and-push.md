# WK01: Commit, push and open a pull request

Follow these steps when a change is ready. The pull request must explain the change well enough that
a reviewer knows what changed, how it works and where to look before opening the code.

AI agents commit, push or open a pull request only when the maintainer asks for it.

## 1. Commit

1. Check the branch and run `make test` (see R01). If you changed SQL, a repository or a
   transaction, also run `make test-integration`.
2. Add files by name and check them for sensitive data (see R03).
3. Put one logical change in each commit. Do not mix a refactor with new behaviour.

Write the message like this:

```text
Reject orders for items that are out of stock

The order was saved before the stock was checked, so customers could pay
for items we did not have. Check the stock in the same transaction.
```

- **First line:** what the commit does, starting with a verb such as Add, Fix or Remove. Aim for 50
  characters, at most 72, with no full stop.
- **Body:** why the change is needed, and anything the code does not show. Leave it out if the first
  line says enough.
- **No AI credit:** do not add `Co-Authored-By` lines for an AI, or lines such as "Generated with
  Claude Code", from any AI provider. This replaces the AI tool's default. Keep `Co-Authored-By` for
  people who worked on the change.

## 2. Review your own change

Read everything the pull request will contain, not only the last commit. If `develop` does not
exist, use `origin/main` here and `main` as the base in step 3:

```sh
git fetch origin
git log --oneline origin/develop..HEAD
git diff origin/develop...HEAD
```

Look for:

- **Bugs:** wrong conditions, ignored errors, `nil` values, empty lists and limits
- **Security:** missing authentication or permission checks, SQL built from user input, secrets or
  customer data in logs
- **Database:** missing transactions, slow queries, changes that break existing data
- **API:** changed routes, fields or status codes that break existing clients
- **Tests:** new behaviour or a fixed bug without a test
- **Scope:** debug code, unrelated files, copied code (see R05)

In Claude Code, `/code-review` can do a second review. Check each finding in the code before you
change anything.

Fix the problems you find, then test and commit again. Write anything you leave open in the pull
request.

## 3. Push and open the pull request

Write the description in a file outside the repository, then:

```sh
git push -u origin <branch>
gh pr create --base develop --title "<title>" --body-file <file>
```

Write the title like the first line of a commit. Add `--draft` if the work is not finished.

### Description

```markdown
## Summary

What changes for the user or the system, and why. One to three sentences.

## What changed

- `path/to/file.go`: what it does now, and how that differs from before

## How it works

The flow or the main decision, and why you chose it. Leave out for a small change.

## Review carefully

- `path/to/file.go`, `FunctionName`: what could go wrong here

## Impact

API, database, settings and deployment steps. Write "None" if there are none.

## Testing

- Each command you ran and its result
- What you did not test, and why
```

### Example

```markdown
## Summary

Orders for items that are out of stock are now rejected. Before, customers could pay for items we
did not have.

## What changed

- `internal/order/service.go`: `Create` checks the stock before it saves the order. Before, it saved
  the order first.
- `internal/order/repository.go`: new `LockStock` reads the stock with `SELECT ... FOR UPDATE`.
- `internal/order/service_test.go`: tests for enough stock, no stock and two orders at once.

## How it works

The stock check and the insert run in one transaction. The row lock makes a second order for the
same item wait, so two customers cannot buy the last one.

## Review carefully

- `internal/order/repository.go`, `LockStock`: items are locked in ID order to avoid a deadlock.

## Impact

- API: `POST /orders` can now return `409`. Clients must handle it.
- Database, settings and deployment: none.

## Testing

- `make test`: passed
- `make test-integration`: passed
- Not tested: many orders at the same time under real load
```

### Writing rules

- Describe the final code, not the steps you took to get there.
- Explain behaviour. "Updated `service.go`" tells the reviewer nothing.
- Group small related files in one line. Do not list every line that changed.
- Name every breaking change, assumption and known problem.
- Write only results you saw. Never say that a test passed if you did not run it (see R00).
- Do not add "Generated with" or "Reviewed by" lines that name an AI tool or provider.
- Never include sensitive data (see R03).

## 4. After opening

1. Run `gh pr checks` and fix what fails. It reports no checks if the repository has no CI.
2. Answer every review comment: say what you changed, or why you did not change it.
3. Push fixes as new commits. Never force push (see R01).
4. Update the description if the change is now different: `gh pr edit --body-file <file>`.

The maintainer decides when to merge. AI agents never merge a pull request or approve their own.
