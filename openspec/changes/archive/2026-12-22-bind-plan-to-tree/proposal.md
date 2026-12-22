## Why

A sealed plan is bound to the commit it was planned at, so a plan made on a branch can never be
applied after the squash merge, which makes a new commit with the same files. Apply uses only the
checkout's content: equal git trees mean identical files, so the same build and the same plan.
Issue: tackler#206, the first Task of tackler#205.

## What Changes

- The Plan run seals the git tree of its checkout in place of the commit, and its run page says
  the plan ID holds while `main` has the planned files.
- `plan-id check-run` compares the tree GitHub names for the run's commit with the tree Apply has
  checked out; `plan-id open` compares the sealed tree with it.
- Neither command needs `GITHUB_SHA` any more; both read the checkout's tree with `git`.

Not here: the run must still be a Plan of `main` (tackler#308), and Plan still runs only there
(tackler#307, tackler#309).

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `plan-id`: modifies "Check a plan ID with `plan-id check-run` and `plan-id open <dir>`", "The
  Plan run is checked before anything is fetched" and "Each way a Plan run is unacceptable is
  refused with its own message"; "The record must belong to the plan ID's run and Apply's commit"
  becomes "… and Apply's files".
- `plan-run`: modifies "A run with a stage to apply seals it for Apply", "The run page shows the
  plan ID and how to apply it" and "The plan ID changes with anything sealed"; "The run's settings
  are checked before anything is called" is replaced by "The run's settings and files are checked
  before any stage is used".

## Impact

`internal/planid`, `internal/stage`, `cmd/plan-id`, the fake GitHub API's runs, their tests,
`docs/design.md`, `CLAUDE.md`. No workflow, stage code or configuration changes, so no Apply
follows the merge.
