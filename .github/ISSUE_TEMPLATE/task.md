---
name: Task
about: One piece of work for one pull request
title: "T00: Short Title"
---

<!-- Fill in every [placeholder], then delete these comments and any section marked optional that you do not need.
     Labels: area (backend, frontend, database, auth), size, and security, testing or documentation if they apply. -->

| Size | Depends on | Branch |
|---|---|---|
| [S or M] | [T00 (#0), or None] | `[feat, fix, docs or test]/T00-short-name` |

## Goal

<!-- One or two sentences: what will work after this task, and for whom. -->

## Current behaviour

<!-- Optional, for fixes: what happens now, how to reproduce it, and what should happen instead. -->

## Specification

<!-- Exact table columns or function signatures first, if any. They must be matched exactly.
     Then numbered rules, one testable behaviour each. Keep one numbering across all groups.
     Give exact values: limits, status codes, error names, defaults.
     Cover bad input, bans, locked cities, permissions and simultaneous requests where they apply.
     If a rule comes from another document, repeat it here. -->

### [Group]

1. [Rule]
2. [Rule]

## Out of scope

<!-- What someone might reasonably add but should not, and the task that covers it. -->

## Files

<!-- Full paths. If only part of a file may change, say which part. -->

- `[path]`

You may add tests beside these files and update dependency files.

## Required tests

<!-- Exact names. Every important rule above needs a test. -->

- [ ] `[TestName]`: [what it proves, if the name is not enough]

## Definition of done

- [ ] [A result someone can check by using it]
- [ ] `make check` passes.
- [ ] Pull request title: `[type]([scope]): [summary]`

## Read first

<!-- Remove what does not apply. -->

`docs/CONTRIBUTING.md`, `docs/RULES.md`, `docs/SCHEMA.md`, `docs/AUTH.md`
