## Why

A branch's plan is on its Plan run's own page only, so a reviewer has to open the run to see what
the pull request would change. Issue: tackler#327, a Task of tackler#205.

## What Changes

- A second job in Setup · Plan, `comment`, puts the run page's text, with the plan ID, in one comment
  on the branch's open pull request, and updates that comment on each push.
- The comment names the planned commit. When the Plan failed it says so and shows no plan ID.
- That job checks out nothing and runs none of the branch's Go code; only its token may write to pull
  requests. It is shell and the runner's own `gh`, no new command.

A Plan starts on push, so it can finish before the pull request is opened: then there is nothing to
comment on until the next push, or until the job `comment` is run again. Starting on
`pull_request` would close that gap with a run whose files GitHub's record doesn't name.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `plan-run`: adds "The plan is shown on the pull request"; modifies "The Plan workflow only runs the
  command, on every branch" and "The Plan workflow keeps the steps issue" (a second job).

## Impact

`.github/workflows/plan.yaml`, its tests, `docs/design.md`. No Go code of Tackler's changes, so the
sign-in image stays as it is.
