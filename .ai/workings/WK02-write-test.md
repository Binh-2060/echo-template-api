# WK02: Write tests

Every new behaviour needs a test. Every bug fix needs a test that fails without the fix. Write each
test in three parts: Arrange, Act, Assert (AAA).

Use Go's `testing` package and compare values with `if`. Do not add an assertion or mock library.

## The AAA pattern

| Part        | What it does                                         | Keep in mind                           |
| ----------- | ---------------------------------------------------- | -------------------------------------- |
| **Arrange** | Prepares the input, fakes and expected values        | Stop with `t.Fatal` if the setup fails |
| **Act**     | Runs the one behaviour being tested                  | Usually one call, with no checks       |
| **Assert**  | Checks the result and side effects                   | Do not run the tested behaviour again  |

Mark each part with a comment and put an empty line between them:

```go
// failingStore fails every write with err.
type failingStore struct{ err error }

func (f failingStore) Create(context.Context, example.Example) (example.Example, error) {
	return example.Example{}, f.err
}

func TestCreateReturnsStoreError(t *testing.T) {
	// Arrange
	errStore := errors.New("store failed")
	svc := example.NewService(fakeTx{}, failingStore{errStore}, nil, zap.NewNop())

	// Act
	_, err := svc.Create(t.Context(), example.CreateInput{Name: "First", Tel: "02012345678"})

	// Assert
	if !errors.Is(err, errStore) {
		t.Errorf("err = %v, want %v", err, errStore)
	}
}
```

- If there is nothing to prepare, leave out Arrange.
- If a test needs a second Act, split it into two tests. The exception is behaviour that needs several
  calls, such as a cache that loads only once. Make all the calls in Act, save their results, then
  check them in Assert.

## Many cases: table tests

When only the input and the expected result change, use a table. Put setup shared by all cases above
it, and keep the three parts inside `t.Run`:

```go
func TestCreateValidation(t *testing.T) {
	// Arrange: one router shared by all cases.
	e := echo.New()
	e.HTTPErrorHandler = httpx.ErrorHandler
	h := example.NewHandler(example.NewService(fakeTx{}, fakeStore{}, nil, zap.NewNop()))
	e.POST("/examples/new", h.Create)

	tests := []struct {
		name, body string
		wantStatus int
	}{
		{"valid", `{"name":"First","tel":"02012345678"}`, http.StatusCreated},
		{"missing name", `{"tel":"02012345678"}`, http.StatusBadRequest},
		{"blank name", `{"name":"   ","tel":"02012345678"}`, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			req := httptest.NewRequest(http.MethodPost, "/examples/new", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			// Act
			e.ServeHTTP(rec, req)

			// Assert
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d; body = %s", rec.Code, tt.wantStatus, rec.Body)
			}
		})
	}
}
```

If a case needs its own setup or an `if` in the loop, write a separate test.

## What to test

| Layer      | Test                                                             | Use                                        |
| ---------- | ---------------------------------------------------------------- | ------------------------------------------ |
| Service    | Business rules, and errors from the store                        | A fake store and `fakeTx`, no database     |
| Handler    | Status code, response body, validation and authentication        | `httptest` with the real routes            |
| Repository | SQL, constraints, and rows that are not found                    | Real PostgreSQL from `dbtest.NewPool`      |
| Rollback   | A failure in the last write leaves nothing saved (see R04)       | Real PostgreSQL; `fakeTx` cannot roll back |
| Platform   | Settings, middleware, cache and other shared code                | The smallest setup that runs it            |

For each behaviour, cover:

1. The normal case
2. Invalid input and values at the limit, such as empty, zero and the maximum
3. Each error the code handles in its own way
4. Missing or wrong permission, if the route needs a signed-in user

Do not test Go, Echo or other libraries, or code that only copies fields.

## Names and files

- Put the test next to the code: `service.go` and `service_test.go`.
- Use the package `<feature>_test`, so the test uses only what other packages can use. Use the
  feature's own package only to test something private.
- Name the test after the behaviour: `TestCreateReturnsStoreError`, not `TestCreate2`.
- Give each case a short name: `"missing name"`, not `"case 1"`.

## Good tests

- **Independent:** each test passes alone and in any order. Do not use rows or variables that another
  test left behind.
- **Same result every time:** do not use `time.Sleep` to wait, real external services or the real
  time. For timers, use `synctest`, as in `internal/platform/cache/breaker_test.go`.
- **Cleaned up:** use `t.Context()`, `t.Setenv()`, `t.TempDir()` and `t.Cleanup()`.
- **Clear when they fail:** print what you got and what you wanted, such as `status = 500, want 400`.
- **Right way to stop:** use `t.Fatal` when the rest of the test cannot continue, otherwise `t.Error`.
- **Errors:** compare with `errors.Is`, not with the message text.
- **Helpers:** call `t.Helper()` first, so a failure shows the line in the test.
- **Invented data only:** no real customer data, passwords or keys (see R03).

## Run the tests

```sh
make test                                                     # no Docker needed
make test-integration                                         # also PostgreSQL; needs Docker
go test -run TestCreateReturnsStoreError -v ./internal/example   # one test
go test -race ./...                                           # code that uses goroutines
```

- `make test` skips the PostgreSQL tests. If you changed SQL, a repository or a transaction, run
  `make test-integration`.
- Some cache tests need a real Redis and are skipped unless `TEST_REDIS_URL` is set. Use a local
  Redis only.
- A skipped test is not a passed test. Use `-v` to see which tests were skipped, and say so in the
  pull request.

## Before you finish

1. Check that the test can fail: break the code for a moment, see the test fail, then restore the
   code. For a bug fix, run the new test before the fix.
2. Run all the tests, not only the new one.
3. If an old test fails, find out why. Do not delete it, skip it or change the expected value only to
   make it pass. If the expected behaviour really changed, say so in the pull request.

## Examples to copy

| For                            | See                                                                 |
| ------------------------------ | ------------------------------------------------------------------- |
| Table test through HTTP        | `TestResponseFormat` in `internal/app/app_test.go`                  |
| Real database and rollback     | `TestCreateInDatabase` in `internal/example/repository_test.go`     |
| Settings from the environment  | `TestRedisErrors` in `internal/platform/config/redis_test.go`       |
| Time without waiting           | `TestBreakerOpensAndRecovers` in `internal/platform/cache/breaker_test.go` |
