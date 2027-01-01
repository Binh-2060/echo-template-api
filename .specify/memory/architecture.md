# Architecture

How this API is built, and the rules new code must follow. It describes the code as it is;
anything not built yet is under [Known gaps](#known-gaps). Update it in the same change that
alters the structure.

## Overview

A Go HTTP API template: one binary, split by feature. Each feature is one package with its own
handler, service and repository. Shared technical code lives in `internal/platform`.

| Concern    | Choice                                                  |
| ---------- | ------------------------------------------------------- |
| HTTP       | Echo v5                                                 |
| Database   | PostgreSQL with pgx (pool) and squirrel (query builder) |
| Cache      | Redis with go-redis, behind a gobreaker circuit breaker |
| Auth       | JWT access tokens, signed with RS256                    |
| Validation | go-playground/validator                                 |
| Logging    | Zap, JSON to stdout; `slog` writes through it           |
| Tests      | `testing`, with testcontainers for PostgreSQL           |

## Layout

```text
cmd/api/              entry point: load config, connect, start, shut down
internal/
  app/
    app.go            builds Echo: logger, error handler, middleware
    router.go         wires every feature and mounts its routes
  example/            sample feature, copy it to add a new one
  platform/
    config/           reads and checks environment variables
    database/         pool, transactions, query helpers; dbtest/ for tests
    cache/            Redis client, circuit breaker, Remember
    httpx/            response format, errors, body validation
      middleware/     auth, request log, request ID, recover, ...
    logger/           Zap logger and its slog bridge
    token/            creates and verifies JWTs
deploy/               Dockerfile that builds the API image
devtools/             PostgreSQL and Redis for local development
scripts/              developer scripts, such as new_feature.sh
specs/                one folder per large change: spec, plan and tasks (see WK03)
```

## Dependency rules

```text
cmd/api  ->  internal/app  ->  internal/<feature>  ->  internal/platform
```

Imports go left to right only (`cmd/api` and `app` may also import `platform` directly).

1. `platform` never imports a feature or `app`.
2. A feature does not import another feature. If it needs one, it declares a small interface and
   `router.go` passes in the implementation.
3. Dependencies are passed through constructors. `main.go` creates the shared ones (pool, Redis
   client, token manager, logger); `router.go` creates the feature ones. No DI framework.
4. Application code reads environment variables only in `config`.

## Inside a feature

```text
routes.go -> handler.go -> service.go -> Store interface <- repository.go
```

| File            | Responsibility                                           | Must not contain      |
| --------------- | -------------------------------------------------------- | --------------------- |
| `routes.go`     | Paths, and which routes need auth                        | Logic                 |
| `handler.go`    | Parse and validate, call the service, write the response | Business rules, SQL   |
| `dto.go`        | JSON request and response types, and their conversion    | Logic                 |
| `input.go`      | Plain service inputs, without JSON or validation tags    | HTTP types            |
| `service.go`    | Business rules, transactions, the `Store` interface      | Echo types, SQL       |
| `repository.go` | SQL; implements `Store`                                  | Business rules, HTTP  |
| `<feature>.go`  | Domain model                                             | HTTP or database code |

Interfaces are declared by the code that uses them, so a service can be tested with a fake store
and a fake `database.Transactor`.

### Adding a feature

1. Run `scripts/new_feature.sh <name>`, such as `order_item`. It creates `internal/<feature>` with the
   files of `internal/example`, each with only its package line.
2. Write the model, `Store`, service, repository, handler and routes, as `internal/example` does.
   Do not copy its demo login code.
3. Wire it in `registerRoutes`: repository -> service -> handler -> routes.
4. Add tests for the service, handler and repository.

## Request flow

Middleware runs in the order `app.go` registers it:

```text
Request ID -> Request log -> Recover -> Secure headers -> Gzip -> [RequireAuth] -> Handler
```

- The request log must come after Request ID, which it prints, and before Recover, so a panic is
  logged as a normal 500.
- `RequireAuth` is set per route or group, not globally.
- `SetCors`, `SetBodyLimit` and `SetLimiter` exist but are not enabled.
- `GET /health` is outside the version prefix. Features are under `/api/v1`.

## Responses and errors

Every response has the same shape, success or error:

```json
{ "respCode": "00", "respData": {}, "respDesc": "Success", "respId": "<X-Request-Id>" }
```

| `respCode` | Meaning         | HTTP status    |
| ---------- | --------------- | -------------- |
| `00`       | Success         | 2xx            |
| `01`       | Invalid request | 400, other 4xx |
| `02`       | Unauthorized    | 401            |
| `04`       | Not found       | 404            |
| `99`       | Internal error  | 5xx            |

- Handlers answer with `httpx.Success` and return errors. `httpx.ErrorHandler` is the one place
  that writes error responses, always with `respData: null`.
- Services return Go errors such as `ErrWrongLogin`. The handler maps the expected ones to
  `httpx.NewError`.
- Any other error becomes a 500 with a generic message. Its details go to the log only.

## Database

- Transactions belong to the service: `tx.WithinTx(ctx, func(ctx) error { ... })`. It commits on
  `nil` and rolls back on an error or panic.
- The transaction travels in `ctx`. **Inside the function, use the `ctx` it receives**; a query
  with the outer one runs outside the transaction.
- A nested `WithinTx` is a savepoint.
- Repositories build queries with `database.Builder` and run them with `db.Exec`, `db.Query` or
  `db.QueryRow`, which join the current transaction. Use `db.Conn(ctx)` for raw SQL.
- The pool is per instance: instances x `DB_MAX_CONNS` must stay below PostgreSQL's
  `max_connections`.

## Cache

The cache is optional at runtime; PostgreSQL is the source of truth. No feature uses it yet.

- Read with `cache.Remember`. If Redis is down, it loads from the source instead.
- Start keys with the feature name, such as `order:123`, and always set a ttl.
- Call `Delete` after the transaction commits, never inside it. If it fails, the old value stays
  until its ttl ends.
- One cache call takes at most 500 ms. After 3 failures in a row the breaker skips Redis for
  10 seconds, then lets one request try again.

## Authentication

- `token.Manager` signs with the RSA private key (2048 bits or more). Other services need only the
  public key to verify.
- `RequireAuth` checks `Authorization: Bearer <token>`. Handlers read the user with
  `middleware.CurrentUser`.
- Tokens carry the user ID, username and role. Clients can read them, so they hold no secrets.
- There are no refresh tokens, revocation or role checks. A token works until it expires.

## Logging

- One JSON line per request, `receive_requested`, with status, latency, client and bodies.
- Passwords, tokens, phone numbers and similar fields are hidden. Add new names to `isSensitive`
  in `request_logger.go`.
- Services receive the `*zap.Logger` through their constructor and log with
  `logger.WithContext(ctx, s.log)`, which adds `request_id`. Where no Zap logger is passed in, use
  `slog`.
- The level is fixed to `info` in `config/log.go`, on purpose; there is no setting for it. See
  `.ai/rules/R02-logging.md`.

## Startup and shutdown

Config -> logger -> PostgreSQL -> Redis -> HTTP server.

| Problem at startup          | Result               |
| --------------------------- | -------------------- |
| Missing or invalid setting  | Exits                |
| PostgreSQL unreachable      | Exits                |
| Redis unreachable           | Starts without cache |
| Wrong Redis URL or password | Exits                |

SIGINT or SIGTERM stops new requests, gives running ones 5 seconds, then closes Redis and the pool.

## Testing

- Tests follow Arrange, Act, Assert.
- `make test` needs no Docker. `make test-integration` also runs the tests that use
  `dbtest.NewPool`, which starts PostgreSQL in a container.

## Known gaps

- **Schema:** no migrations. Nothing creates the `examples` table, so a valid
  `POST /api/v1/examples/new` fails with a 500 on a new database.
- **Request log:** when the client accepts gzip, the response body is logged as
  `[omitted: not JSON]`, because the log sees it after compression.
- **Health check:** `/health` does not check PostgreSQL or Redis.
- **Demo login:** hardcoded in `example/service.go`, with its routes commented out. Never enable it
  in production.
- **Empty placeholders:** `cmd/worker`, `cmd/gorm`, `deploy/docker-compose.yaml`.
