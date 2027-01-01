# Tasks: <feature name>

<!--
The approved plan as small steps, in order. Replace every <...> and delete these comments.

- One task is one logical change that leaves `make test` passing.
- Write the code and its tests in the same task, never "add tests" at the end.
- Name the files, and the acceptance criteria that the task covers.
- Tick a task only after its check has passed.

The tasks below are an example for a new feature. Keep, change or remove them to match the plan.
-->

- **Spec:** [spec.md](spec.md)
- **Plan:** [plan.md](plan.md)

## Build

- [ ] **T1: <Database schema>**
  - Files: <from the plan>
  - Check: <how you know it works>
- [ ] **T2: <Model, `Store`, service and their tests>** (<AC1, AC2>)
  - Files: `internal/<feature>/`: `<feature>.go`, `input.go`, `service.go`, `service_test.go`
  - Check: `make test`
- [ ] **T3: <Repository and its tests>** (<AC1>)
  - Files: `internal/<feature>/`: `repository.go`, `repository_test.go`
  - Check: `make test-integration`
- [ ] **T4: <Handler, routes, wiring and HTTP tests>** (<AC1, AC3>)
  - Files: `internal/<feature>/`: `dto.go`, `handler.go`, `routes.go`, `handler_test.go`;
    `internal/app/router.go`
  - Check: `make test`

## Finish

- [ ] Every acceptance criterion in `spec.md` has a passing test
- [ ] `gofmt -l cmd internal` prints nothing, and `go vet ./...` passes
- [ ] `make test` passes, and `make test-integration` too if SQL, a repository or a transaction
      changed
- [ ] The whole change was read with `git diff`: nothing outside the plan, no sensitive data
- [ ] `architecture.md` is updated if the structure changed
- [ ] `spec.md` and `plan.md` match the final code, and their status is Done

## Notes

<!-- Problems found on the way, tests that were not run, and work left for another branch. -->

- None
