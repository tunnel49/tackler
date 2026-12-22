## Why

A plan is bound to the files it was made from (tackler#206), so a branch's plan is as good as
`main`'s once `main` has the same files. Apply still refuses it for the branch it ran on.
Issue: tackler#308, a Task of tackler#205.

## What Changes

- `plan-id check-run` accepts a Plan run on any branch when GitHub names, for the run's commit, the
  tree Apply has checked out. A branch's run with other files is refused with a message that names
  the branch and says what to do. A `pull_request` run stays refused: its workflow comes from a
  merge commit GitHub's record of the run doesn't name.
- `cancel-plans` and `requeue-plans` act only on Plan runs of `main`: a branch's Plan is another
  pull request's check. If the Apply changes the state meanwhile, that Plan's ID is refused for the
  state's version, as today.

Not here: Plan still runs only on `main` (tackler#309).

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `plan-id`: modifies "Each way a Plan run is unacceptable is refused with its own message".
- `cancel-plans`: modifies "Cancel the Plan runs that haven't finished with `cancel-plans`".
- `requeue-plans`: modifies "Re-run the Plan runs that arrived after the Apply started with
  `requeue-plans`".

## Impact

`internal/planid`, `internal/plancancel`, `internal/planrequeue`, the fake GitHub API's listing of
runs, their tests, `docs/design.md`, `CLAUDE.md`. The sign-in image links `internal/planid`, so
`main`'s Plan shows a rebuilt image in stage 2; it needs no Apply of its own.
