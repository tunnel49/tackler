## Why

A Plan run that starts after an Apply has started is lost (tackler#228). Apply's first job cancels every Plan run that hasn't finished, including one that a merge started in the minute before Apply's job `apply` takes the group `tackler-state`, and nothing plans that commit again: someone has to start Setup · Plan by hand. Plans that started before the Apply are rightly cancelled (Apply would leave their seals out of date); the ones that arrive after it are the ones to keep. Separately, the group keeps only one waiting run, so a Plan that arrives while an Apply waits for the group cancels that Apply.

## What Changes

- Apply's first job still cancels every Plan run that hasn't finished (unchanged).
- A new command `requeue-plans` re-runs, with their commit and inputs, the Plan runs created after the Apply run started that have finished by the time the Apply holds the group (cancelled by it, or run just before it took the group). Apply's job `apply` runs it once it holds `tackler-state` and has checked the operator, so they wait behind the Apply and run after it, whether it succeeds or fails.
- Plan's and Apply's concurrency on `tackler-state` sets `queue: max`, so a run waiting for the group is never replaced by a later one: a Plan arriving while an Apply waits no longer cancels it, and Plans arriving while an Apply runs all wait.

## Capabilities

### New Capabilities
- `requeue-plans`: re-runs the Plan runs that arrived after the Apply started and have finished, through GitHub's API, with its settings check and GitHub's own errors.

### Modified Capabilities
- `stage-apply`: adds "Apply re-runs the Plans that arrived after it started"; "The Apply workflow only runs the commands" gets the step `requeue-plans`, `actions: write` on the job `apply` and `queue: max` on both workflows' `tackler-state` group.

## Impact

- `.github/workflows/apply.yaml`, `.github/workflows/plan.yaml`; new `cmd/requeue-plans` with its logic in `internal/`; the fake GitHub API learns run times, its own run and re-runs. `cancel-plans` is unchanged.
- The job `apply`'s token gains `actions: write` (it already reads Actions for the sealed plan).
- `docs/design.md` (Apply's jobs and the group), `CLAUDE.md` (commands).
