# WK03: Spec-driven development

For a large change, agree on what to build before writing code. Write three short files, in this
order:

```text
spec.md (what and why) -> plan.md (how) -> tasks.md (steps) -> code and tests
```

The maintainer approves the spec and the plan. A wrong sentence in a spec is cheaper to fix than
wrong code.

## When to use it

| Change                                                        | What to write               |
| ------------------------------------------------------------- | --------------------------- |
| New feature, new endpoint or database schema change           | Spec, plan and tasks        |
| Change to a business rule or to an API that clients use       | Spec, plan and tasks        |
| Bug fix, small refactor, dependency update or documents       | Nothing. Follow R00 and R01 |

If you are not sure, ask the maintainer.

## Where the files go

Copy the templates; do not fill them in inside `.specify/templates`. Name the folder after the
branch, without its type. For `feature/create-order`:

```sh
mkdir -p specs/create-order
cp .specify/templates/spec.md specs/create-order/
```

Copy `plan.md` and `tasks.md` the same way when you reach their step. Keep these files on the same
branch as the code.

## Steps

### 1. Spec

Write the goal, scope, business rules, API contract and acceptance criteria. Describe what the
client sees, not the code.

Put everything unclear under "Open questions", with options and a recommendation (see R00). AI
agents never answer these questions themselves.

**Continue when:** there are no open questions and the maintainer approved the spec.

### 2. Plan

Read `constitution.md`, `architecture.md` and the related code. Then write which files change, the
schema, the transactions, the errors and a test for each acceptance criterion. Complete the
constitution check.

**Continue when:** the maintainer approved the plan, with its new dependencies and schema changes.

### 3. Tasks

Split the plan into small steps. Each one contains its code and its tests, and leaves `make test`
passing.

**Continue when:** every file in the plan and every acceptance criterion belongs to a task.

### 4. Build

Do one task at a time, in order. Run its check, then tick it. Do not do work that is not in a task.

### 5. Finish

Complete the "Finish" list in `tasks.md`. AI agents commit and open a pull request only when the
maintainer asks (see WK01). Link the spec in the pull request.

## When something changes

Stop, and fix the documents before the code:

- **The behaviour must change:** update `spec.md`, then the plan and tasks. Ask for approval again.
- **Only the solution must change:** update `plan.md` and the tasks. Ask again if the schema, a
  dependency or the main approach changes.

After the merge, a spec is a record of what was decided. Write a new one for new behaviour.
`architecture.md` describes how the system works now.

## Good and bad

| Bad                              | Good                                                                    |
| -------------------------------- | ----------------------------------------------------------------------- |
| "Validate the name"              | "The name has 1 to 100 characters and is not only spaces"               |
| "Handle errors correctly"        | "Given an item with no stock, when it is ordered, then the API answers 409" |
| An `orders` table in the spec    | "A customer can see their past orders" in the spec, the table in the plan |
| A last task, "write all tests"   | Each task has its own tests                                             |

## Ask an AI agent

Ask for one step at a time, and check each result:

1. "Write the spec for `<feature>`, following WK03. Ask me what is not clear."
2. "The spec is approved. Write the plan."
3. "The plan is approved. Write the tasks."
4. "Do T1." Check it, then ask for the next one.
