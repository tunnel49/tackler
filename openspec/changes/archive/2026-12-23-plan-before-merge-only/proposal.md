## Why

The plan is made on the pull request and Apply takes its plan ID after the merge
([#205](https://github.com/tunnel49/tackler/issues/205)). The Plan a merge starts on `main` repeats
it and holds the concurrency group Apply needs, so Apply first has to cancel it and wait.

Task: [#350](https://github.com/tunnel49/tackler/issues/350).

## What Changes

- Setup · Plan no longer starts on a push to `main`. It starts on a push to any other branch, or by
  hand on any branch, `main` included.
- When Apply refuses a branch's plan ID because `main` has other files, its message says to start
  Setup · Plan on `main`. A branch's run page says the same.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `plan-run`: "The Plan workflow only runs the command, on every branch" (renamed) and "A branch's
  run page says to merge first".
- `plan-id`: "Each way a Plan run is unacceptable is refused with its own message".

## Impact

- `.github/workflows/plan.yaml`, `internal/planid`, `internal/stage`, `docs/`.
- The issue of steps to take by hand is kept only by Plans started by hand on `main`.
- `cancel-plans` and `requeue-plans` stay, with only hand-started Plans of `main` to act on
  ([#351](https://github.com/tunnel49/tackler/issues/351) removes them).
