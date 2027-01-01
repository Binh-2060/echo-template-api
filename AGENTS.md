# Instructions for AI agents

A Go HTTP API template: Echo v5, PostgreSQL, Redis and JWT, split by feature.

## Before you change code

Read these two files completely, every session, before the first change:

1. [`.specify/memory/constitution.md`](.specify/memory/constitution.md): the principles every change
   must follow
2. [`.specify/memory/architecture.md`](.specify/memory/architecture.md): the folders, the layers, how
   a request flows and how to add a feature

## Stay in scope

- Put code where `architecture.md` says. Do not create a new top-level folder or layer. If nothing
  there fits, ask first.
- Change only what the task needs. Do not rename, reformat or refactor other code on the way.
- If you find another problem, report it and leave it as it is.
- Choose the smallest change that solves the task. Do not add options, layers or features for later.
- Ask before you add a dependency, change an API that clients already use, change the database schema
  or delete files.

## How to work

1. Say the goal in one or two sentences, and which files you expect to change. Ask if anything is not
   clear.
2. Check that you are not on `main` or `develop`.
3. Write the code and its tests together. Tests follow Arrange, Act, Assert.
4. Run the checks below and read your whole change with `git diff`.
5. Update `architecture.md` if the structure changed.
6. Report what changed, what you tested, and anything you did not test or are not sure about.

Commit, push or open a pull request only when the maintainer asks.

## Commands

```sh
make setup              # first time: creates .env and the JWT key, starts PostgreSQL and Redis
make run                # starts the API
make test               # run after every change; no Docker needed
make test-integration   # also run if SQL, a repository or a transaction changed; needs Docker
gofmt -l cmd internal   # lists files that are not formatted; should print nothing
go vet ./...            # finds common mistakes
```

Run `make setup` only in the main checkout, not in a git worktree (see R01).
