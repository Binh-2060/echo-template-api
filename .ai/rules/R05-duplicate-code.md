# R05: Duplicate code

Before writing a helper, search the project for one that already does the job. When code is really
the same, keep it in one place, chosen by what the code knows about.

## When to share

- Share it only if it is the same rule and must always change together.
- If two pieces only look alike today, keep them separate. "Cancel order" and "cancel booking" may
  need different rules later.
- Wait for the third copy. For business, money and security rules, share at the second.

If sharing needs many parameters or an `if` for each caller, the code is not the same. Keep the
copies.

## Where to put it

| Duplicate code                                | Where                                            |
| --------------------------------------------- | ------------------------------------------------ |
| Used only inside one feature                  | A private function in that feature               |
| Technical code without business rules         | `internal/platform/<name>`, such as `pagination` |
| Response format, HTTP errors, body validation | `internal/platform/httpx`                        |
| Same steps before or after many handlers      | `internal/platform/httpx/middleware`             |
| Business rule that one feature owns           | That feature                                     |
| Business rule that no feature owns            | Its own package, such as `internal/pricing`      |

To use a business rule from another package, declare a small interface in your feature and pass the
implementation in from `internal/app/router.go`. A feature never imports another feature, and
`platform` never imports a feature.

Do not create packages named `shared`, `common`, `utils` or `helpers`. Name a package after what it
does.

## Responses

- **Outer shape** (`respCode`, `respData`, `respDesc`, `respId`): always use `httpx.Success`, and
  return errors such as `httpx.NewError`. Never build it by hand.
- **Data inside `respData`:** each feature keeps its own types in `dto.go`, even if the fields are
  the same. Otherwise a change for one API also changes the other.
- **Generic parts**, such as `page`, `limit` and `total`: share them in `httpx`.

## When you move code

Replace every copy in the same change, move or add its tests, and run `make test`. If the copies
behave differently, ask which one is right (see R00).
