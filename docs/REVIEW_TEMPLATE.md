# Pull request review template

A review has one summary, plus one inline comment for each point. Delete any section that does not apply.

## Before writing

1. Read the linked issue, `RULES.md`, `SCHEMA.md` and, for login or permission work, `AUTH.md`.
2. Compare the pull request with the issue: signatures, required tests, listed files, title and target branch (`develop`).
3. Check the usual weak spots:
   - **Rules:** bans, locked cities and permissions, including their city scope.
   - **Input:** lengths counted in characters, ranges and URLs.
   - **Database:** transactions, lock order, simultaneous requests, and `updated_at` changing by accident.
   - **Errors:** only the four shared errors, checked with `errors.Is`.
   - **Security:** no secrets, tokens or password hashes in responses, logs or commits.
4. Run `make check`, and reproduce each problem where possible. State only what was actually run.

## Levels

| Level | Meaning | Review status |
|---|---|---|
| **Must fix** | Breaks the issue, a rule, security or data, or a required test is missing | Request changes |
| **Optional** | A real improvement that can wait | Does not block approval |

Leave out personal taste and anything `gofmt` handles.

## Summary

```markdown
Thanks, <what is correct, in one specific sentence>. <CI result.> <Number> fixes are needed before merge.

**Must fix**
1. <Problem and its effect, in one sentence>. See the comment on `<path>`.

**Optional**
- <Improvement, in one sentence>. See the comment on `<path>`.

**Before you push**
- Add the tests described in the comments.
- <Only if needed: update the branch from `develop`, rename the pull request to `<title from the issue>`, remove files outside the task.>
- Run `make check`.

<What was run to confirm the problems and the fixes, and the result.>
```

## Inline comment

One problem per comment, on the line where the fix starts. Each comment must make sense without the others.

````markdown
**<Must fix or Optional>: <the problem in a few words>**

**Where:** `<function>` in `<full path from the repository root>`

### Problem
<What the code does now, what it should do, and which rule or issue point says so.>

Example: <specific input or steps> gives <actual result>, but should give <expected result>.

### Solution
<What to change and why it works. Name existing code that already does this.>

```go
<the smallest code change that fixes it>
```

### Test to add
`<TestName>` in `<path>`: <setup, action, expected result>.
````

For problems between simultaneous requests, show the steps in a table with one column per request.

## Second review

Check every earlier point against the new commits. If all are fixed:

```markdown
<What was fixed>, with tests. Approved.
```

Otherwise, list only what is left.
