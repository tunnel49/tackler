## Why

A change is planned only after its merge, so each one waits for a Plan between merge and Apply. A
branch may sign in to plan (tackler#307) and Apply takes a branch's plan (tackler#308), but nothing
runs Plan there. Issue: tackler#309, the last Task of tackler#205.

## What Changes

- Setup · Plan starts on a push to any branch, so a pull request shows it beside ci. It starts on
  `push`, not `pull_request`: that event's workflow and files come from a merge commit GitHub's
  record of the run doesn't name, so Apply couldn't trust them.
- A branch's run is in a concurrency group of its own: it never waits for an Apply or another Plan,
  and holds none up. `main`'s runs stay in `tackler-state`.
- A branch's run page says to merge first, and what to do when Apply refuses the plan ID.
- A sealed plan is kept for seven days instead of one, to outlast a review.
- `manual-issue` leaves the issue of steps to take by hand alone on a branch: it describes `main`.
- Plan restores no GitHub Actions cache: an earlier push to the branch could have filled it, and
  Apply runs the provider the sealed plan holds.

A new push doesn't cancel the branch's Plan that is still running: GitHub refuses `queue: max`
together with `cancel-in-progress: true`, and takes no expression for `queue`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `plan-run`: "The Plan workflow only runs the command" is replaced by "The Plan workflow only runs
  the command, on every branch"; adds "The run knows its branch" and
  "A branch's run page says to merge first"; modifies "The run page shows the
  plan ID and how to apply it".
- `stage-apply`: modifies "The Apply workflow only runs the commands" (its scenario on Plan's group).
- `manual-steps-issue`: adds "Only main's Plan runs touch the issue"; modifies "Bad settings stop
  before any request".

## Impact

`.github/workflows/plan.yaml`, `internal/stage`, `internal/manualissue`, their tests,
`docs/design.md`, `CLAUDE.md`. The GitHub environment `plan` must allow branches other than `main`.
The sign-in image links `internal/stage`, so `main`'s Plan shows it rebuilt in stage 2.
