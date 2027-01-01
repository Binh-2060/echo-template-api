# Plan: <feature name>

<!--
How to build the approved spec. Do not add behaviour that is not in the spec: change the spec first.
Replace every <...>, delete these comments, and write "None" in a section that does not apply.
-->

- **Spec:** [spec.md](spec.md)
- **Status:** Draft <!-- Draft -> Approved -> Done. Only the maintainer approves. -->

## Approach

<The solution in a few sentences. If there was a real choice, say what you chose, what you rejected
and why.>

## Files

<!-- Follow the folders and layers in .specify/memory/architecture.md. -->

| File                            | New or changed | What it does              |
| ------------------------------- | -------------- | ------------------------- |
| `internal/<feature>/service.go` | <new>          | <business rules BR1, BR2> |
| `internal/app/router.go`        | <changed>      | <wires the feature>       |

**Existing code to reuse:** <what you found when you searched (R05)>

## Database

- **Schema:** <tables, columns, constraints and indexes, and what happens to existing data>
- **Transactions:** <for each business action, the writes that succeed or fail together (R04)>
- **Two requests, same row:** <one checking query, `FOR UPDATE`, or why it cannot happen (R04)>

## Errors

| Case           | Service error     | HTTP status | `respCode` |
| -------------- | ----------------- | ----------- | ---------- |
| <out of stock> | <`ErrOutOfStock`> | <409>       | <`01`>     |

## Cache, settings and dependencies

- **Cache:** <key, ttl, and when it is deleted after the commit>
- **Settings:** <new names for `.env.example`, with fake values only>
- **Go dependencies:** <name, and why the current ones are not enough>

## Tests

<!-- Every acceptance criterion in the spec must appear here (WK02). -->

| Criterion | Layer     | Test                            |
| --------- | --------- | ------------------------------- |
| AC1       | <service> | `<TestCreateRejectsOutOfStock>` |

## Constitution check

<!-- Tick what the plan follows. If one cannot be ticked, explain it under "Risks and exceptions". -->

- [ ] 1. Nothing is guessed: the spec is approved and has no open questions
- [ ] 2. The work is on its own branch
- [ ] 3. No sensitive data in code, logs, errors or git
- [ ] 4. Errors are returned or logged, not both
- [ ] 5. Every write is inside `WithinTx`, started by the service
- [ ] 6. Layers stay apart, and no feature imports another
- [ ] 7. Existing code was searched before planning new helpers
- [ ] 8. Every acceptance criterion has a test
- [ ] 9. Breaking changes and assumptions are written below

## Needs the maintainer's approval

<!-- Approving this plan approves what is listed here (see "Stay in scope" in AGENTS.md). -->

- <new dependency, schema change, change to an API that clients use, or deleted file>

## Risks and exceptions

- <what could go wrong, what existing clients will notice, and how to undo it>
