# R01: Branches

Never change code directly on `main` or `develop`, and never force push to any branch. Do every
change on its own branch, and merge it with a pull request. Use a normal checkout or a git
worktree; both are allowed.

## Never

- Commit or push to `main` or `develop`.
- Run `git push --force`, `-f`, `--force-with-lease` or `git push origin +<branch>`, on any branch,
  including your own.
- Rewrite commits that are already pushed (`rebase`, `commit --amend`, `reset`). They could then
  be pushed only with force.

## Branch names

Use `<type>/<short-name>`, in lowercase with hyphens:

| Type        | Use for                                       | Example                   |
| ----------- | --------------------------------------------- | ------------------------- |
| `feature/`  | New behaviour                                 | `feature/create-order`    |
| `fix/`      | A bug                                         | `fix/gzip-request-log`    |
| `refactor/` | Better structure, same behaviour              | `refactor/cache-breaker`  |
| `migrate/`  | Database schema or data changes               | `migrate/create-examples` |
| `chore/`    | Dependencies, tooling, settings and documents | `chore/update-echo`       |

One branch does one job. If you find another problem, give it its own branch.

## Start work

Start from `develop`. If it does not exist, use `origin/main` in the commands below.

### Option 1: checkout

The simple choice for one task at a time. Run `git status` first: commit or stash unfinished work
so that it does not move to the new branch.

```sh
git fetch origin
git switch --no-track -c feature/create-order origin/develop
```

### Option 2: worktree

A second folder with its own branch. Use it to work on several branches at once, or to leave
unfinished work untouched. From the main checkout:

```sh
git fetch origin
git worktree add --no-track -b feature/create-order ../echo-template-api-worktrees/create-order origin/develop
cd ../echo-template-api-worktrees/create-order
```

`.env` and `keys/` are not in git, so a new worktree does not have them. To run the API, copy them
from the main checkout, and never commit them:

```sh
cp ../../echo-template-api/.env .
cp -R ../../echo-template-api/keys .
```

Run `make setup` only in the main checkout. All worktrees share its PostgreSQL and Redis, and
running it elsewhere can replace those containers with an empty database.

## Before each commit and push

1. Run `git branch --show-current`. If it shows `main` or `develop`, stop and create a branch.
2. Run `make test`.
3. Push with `git push -u origin <branch>` and open a pull request.

If the base branch has moved, merge it into yours with `git merge origin/develop`. Do not rebase a
pushed branch. If a push is rejected, run `git pull --no-rebase`, resolve conflicts and push again.

To undo a pushed commit, use `git revert`.

## If you changed `main` or `develop` by mistake

- **Not committed:** run `git switch -c <type>/<short-name>`. The changes move with you.
- **Committed or pushed:** stop and ask the maintainer.

## After the merge

From the main checkout, on another branch:

```sh
git worktree remove ../echo-template-api-worktrees/create-order   # only if you used a worktree
git branch -d feature/create-order
```

If git refuses, there may be unsaved or unmerged work. Check it first; do not add `--force` or `-D`.