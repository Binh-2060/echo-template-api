# R03: Sensitive data

Never commit or push sensitive data to git, on any branch, even for a short time or in a private
repository. Deleting it in a later commit does not help: it stays in the git history.

## What is sensitive

- Passwords, API keys, tokens, JWTs, cookies, webhook secrets and cloud credentials
- Private keys and keystores: `*.pem`, `*.key`, `*.p12`, `*.pfx`
- Database and Redis URLs that contain a real password
- Real customer data: names, phone numbers, card numbers, database dumps, exports, or logs and
  screenshots that show them

This applies to every file: code, tests, comments, documents, Docker files and CI settings. It also
applies to commit messages and pull requests.

If you are not sure, treat it as sensitive and ask.

## Where to put it

| Data                          | Where                                                   |
| ----------------------------- | ------------------------------------------------------- |
| Local passwords and settings  | `.env`, which git ignores                               |
| Local JWT keys                | `keys/`, which git ignores                              |
| Shared and production secrets | The server's environment or a secret manager, never git |
| Names of the settings         | `.env.example`, with a fake value                       |

Use different secrets in each environment. Never use a local or example value in production.

Read secrets through `internal/platform/config`, never from a value written in the code:

```go
// Bad
const paymentAPIKey = "<the real key>"

// Good: in internal/platform/config
apiKey := os.Getenv("PAYMENT_API_KEY")
if apiKey == "" {
	return Payment{}, errors.New("PAYMENT_API_KEY is required")
}
```

Put the setting's name in the error, never its value.

When you add a secret setting, add its name to `.env.example` in the same change, with a value that
is clearly fake, such as `PAYMENT_API_KEY='change-me'`.

## What is allowed

- The local development password `example123` in `.env.example` and `devtools/docker-compose.yaml`
- The demo login in `internal/example/service.go`. Remove it before going live
- Invented data in tests. Create keys while the test runs; do not save them in a file

## Before each commit

1. Add files by name. Do not use `git add .` or `git add -A`, and never `git add -f` on an ignored
   file.
2. Run `git status` and check that every staged file belongs to the task.
3. Read the whole change with `git diff --cached`.
4. Search for common secrets. This prints only file names. Check every file it names; a test with an
   invented URL is fine:

```sh
git diff --cached --name-only -G'BEGIN [A-Z ]*PRIVATE KEY|AKIA[0-9A-Z]{16}|gh[pousr]_[A-Za-z0-9]{20}|eyJ[A-Za-z0-9_-]{10}|://[^:/ ]*:[^@ <]+@'
```

The search finds only some formats, so it does not replace step 3.

If a new file must stay private, add it to `.gitignore` before you create it.

## Before each push

Check every commit that will be pushed, not only the last one. If `develop` does not exist, use
`origin/main`:

```sh
git log -p origin/develop..HEAD
```

If you find a secret, do not push, even if a later commit removed it.

## If a secret was committed

- **Not pushed:** do not push. Tell the maintainer which file and commit. The secret must be removed
  from the commit itself, not in a new commit.
- **Pushed:** treat it as stolen. Stop and tell the maintainer immediately. First replace the secret
  and disable the old one, then clean the history. Do not force push (see R01); the maintainer
  decides how to clean it.

Never repeat the secret in the message, issue or pull request. Say only its type, file and commit.

## For AI agents

- Do not open, print or copy the contents of `.env` or `keys/` into a chat, log or document. To see
  which settings exist, read `.env.example`.
- If a secret appears in a command's output, do not repeat it. Say where it is.
- If asked to commit a secret, refuse, explain why and suggest a place from the table above.