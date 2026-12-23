# Contributing

## Workflow
1. Take one task. Create the branch named at the top of it.
2. Change only the files the task says you own. You may also add `_test.go` files beside them and update `go.mod` and `go.sum`. If you need any other file, ask the reviewer first.
3. Write the required tests before or with the code, using the exact names given.
4. Run `make check`.
5. Open a pull request. One task per pull request, reviewed by one person, merged by squash.

New tasks use the [task template](../.github/ISSUE_TEMPLATE/task.md). Reviews use the [review template](REVIEW_TEMPLATE.md).

## Commits
[Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/): `feat(scope): ...`, `fix(scope): ...`, `test`, `docs`, `chore`, `build`.

## Layers
`service` holds business rules and transactions. `repository` holds database queries. `scoring` holds pure formulas. Public functions listed in tasks are methods on `service.Service`. Repository function names are your choice.

## Definition of done
- Signatures match the task exactly.
- All listed tests exist and pass against real PostgreSQL. Database code is not mocked.
- Errors are the four shared errors, checked with `errors.Is`. Map GORM errors: not found → ErrNotFound, duplicate → ErrConflict, check or foreign key → ErrInvalid.
- No secrets committed. Test data is invented, with `@example.test` emails.

## When the specification is unclear
Do not guess. Ask the reviewer, then update the issue, and RULES in the same pull request.
