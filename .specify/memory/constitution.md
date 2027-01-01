# Constitution

The principles that every spec, plan, task and code change in this project must follow, whether a
person or an AI agent writes it.

This file says what must always be true. The linked files say how to do it, with examples. Read the
linked file before you work on its subject.

## Principles

| # | Principle | What must be true | Details |
| --- | --- | --- | --- |
| 1 | **Do not guess** | Ask the maintainer when the goal, a business rule, an API contract or a security decision is not clear. Never invent requirements, and never say that something works without testing it. | [R00](../../.ai/rules/R00-not-guessing.md), [WK03](../../.ai/workings/WK03-write-spec-driven-development.md) |
| 2 | **Work on a branch** | Never change `main` or `develop` directly, and never force push to any branch. One branch does one job and is merged with a pull request. | [R01](../../.ai/rules/R01-branch-develop.md) |
| 3 | **Keep sensitive data out** | Passwords, tokens, keys and real customer data never go into git, logs, error messages or pull requests. Secrets come from the environment, through `internal/platform/config`. AI agents never open or print `.env` or `keys/`. | [R03](../../.ai/rules/R03-store-sensitive-data.md), [R02](../../.ai/rules/R02-logging.md) |
| 4 | **Log with a purpose** | Write JSON logs with Zap first and `slog` second, at the right level. Return an error or log it, not both. | [R02](../../.ai/rules/R02-logging.md) |
| 5 | **Save everything or nothing** | Every create, update and delete runs inside `WithinTx`, started by the service. If one step fails, everything is rolled back. | [R04](../../.ai/rules/R04-dealing-database-transaction.md) |
| 6 | **Keep the layers apart** | Handlers deal with HTTP, services with business rules and repositories with SQL. A feature never imports another feature, and `internal/platform` never imports a feature. Every response uses the format from `httpx`. | [Architecture](architecture.md) |
| 7 | **Share only what is really the same** | Search for existing code before writing a helper. Share code when it is the same rule and must always change together, not because it looks alike. | [R05](../../.ai/rules/R05-duplicate-code.md) |
| 8 | **Test every behaviour** | New behaviour needs a test, and a bug fix needs a test that fails without the fix. Tests follow Arrange, Act, Assert. SQL and rollbacks are tested on a real PostgreSQL. | [WK02](../../.ai/workings/WK02-write-test.md) |
| 9 | **Explain every change** | A pull request says what changed, why, what it affects and how it was tested. Commits and pull requests do not credit an AI tool or provider. | [WK01](../../.ai/workings/WK01-commit-and-push.md) |

## How work is done

| Step         | What to do                                                             | Follow                 |
| ------------ | ---------------------------------------------------------------------- | ---------------------- |
| 1. Clarify   | Agree on the goal and how to check that it is done                     | R00                    |
| 2. Branch    | Create a branch from `develop`, or `main` if `develop` does not exist  | R01                    |
| 3. Plan      | For a large change, write a spec, a plan and tasks, and check the plan against the principles above | WK03, this file |
| 4. Build     | Write the code and its tests together                                  | R02–R05, WK02          |
| 5. Check     | Run the tests and review the whole change                              | WK01, WK02             |
| 6. Deliver   | Commit, push and open a pull request. The maintainer decides the merge | WK01                   |

AI agents commit, push or open a pull request only when the maintainer asks for it.

## Ready to merge

- [ ] The change does what was agreed, and nothing else
- [ ] `make test` passes, and `make test-integration` too if SQL, a repository or a transaction
      changed
- [ ] No sensitive data in the code, logs, commits or pull request
- [ ] Every database write is in a transaction
- [ ] The documents match the new code, including `architecture.md` if the structure changed
- [ ] The pull request names every breaking change, assumption and test that was not run

## Exceptions

Only the maintainer can allow an exception. Write it in the pull request with the principle, the
reason and when it will be removed. An exception covers that one change only.

## When documents disagree

Stop and ask the maintainer. Until they answer, follow this constitution first, then the rules in
`.ai/rules`, then the guides in `.ai/workings`, then a spec or plan. Existing code that breaks a
principle is not a reason to break it again.

## Changing this file

1. Change it in a pull request that explains why. The maintainer must approve it.
2. Update the linked rule or guide in the same pull request, so that they never disagree.
3. When you add a file to `.ai/rules` or `.ai/workings`, link it from the matching principle.
4. Raise the version below:
   - **Major:** a principle is removed or its meaning changes
   - **Minor:** a principle or section is added
   - **Patch:** clearer wording, same meaning

**Version:** 1.1.0 | **Last changed:** 2027-01-02
