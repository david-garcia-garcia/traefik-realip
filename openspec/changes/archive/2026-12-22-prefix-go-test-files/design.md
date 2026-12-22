# Design

## Context

Go selects test files by the `_test.go` suffix. It ignores files whose names start with `_` or `.`. The `zzz_` prefix keeps the suffix and starts with a letter.

## Goals / Non-Goals

- Goal: every Go test file name starts with `zzz_`, and the same tests still run.
- Non-goal: enforce the prefix automatically.

## Decisions

- Use `git mv` and leave the contents unchanged, so git records each file as a full rename.

## Risks / Trade-offs

- Open branches that edit the old files may need git to follow the rename when they merge.
- A new test file can be added without the prefix, because nothing checks it.
