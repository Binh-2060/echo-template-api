# echo-template-api

## Start

Needs Go, Docker and OpenSSL.

```sh
make setup   # creates .env and the JWT key if missing, starts PostgreSQL and Redis
make run     # http://localhost:8080/health
```

## Add a feature

```sh
scripts/new_feature.sh order   # creates internal/order with empty dto.go, handler.go, ...
```

Write the code as in `internal/example`, then add the feature to `internal/app/router.go`.

## Cache

Redis is already connected. Pass `appCache` to your service in `internal/app/router.go`, then:

```go
order, err := cache.Remember(ctx, s.cache, "order:"+id, 5*time.Minute,
	func(ctx context.Context) (Order, error) { return s.store.FindByID(ctx, id) })
```

It reads from Redis first and calls the function only when the key is missing.
After changing the data, call `s.cache.Delete(ctx, "order:"+id)`.

If Redis is down, `Remember` calls the function directly. After 3 failures in a row a circuit
breaker skips Redis completely, and every 10 seconds one request checks whether it is back.
The limits are in `internal/platform/cache/breaker.go`. The API also starts without Redis, but
not with a wrong Redis password or URL.

A `Delete` that fails during an outage leaves the old value in Redis, so keep the ttl short
for data that must be fresh.
