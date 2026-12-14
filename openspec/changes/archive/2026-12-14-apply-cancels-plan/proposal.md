## Why

Plan and Apply share the concurrency group `tackler-state` without cancelling, so an Apply started
while a Plan is queued or running waits for that Plan to finish. The Apply changes the state
anyway, which leaves that Plan's seal out of date, so the wait only delays the Apply. Cancelling a
Plan is safe: it only reads and seals, and Apply plans again against the live objects in any case
(tackler#127).

## What Changes

- A new command, `cancel-plans`, cancels every Setup · Plan run of the repository that hasn't
  finished (requested, queued, waiting, pending or in progress). A run that finishes before it is
  cancelled is not an error; any other refusal stops the command with GitHub's own message.
- Setup · Apply gets a first job that checks the operator and runs `cancel-plans`, with
  `actions: write` and no environment, no Google sign-in and no concurrency group. The `apply` job
  needs it, and takes the concurrency group `tackler-state` itself (job level, no cancelling), so
  an Apply still waits for another Apply and a Plan started while an Apply runs still waits for
  that Apply. Plan's workflow is unchanged.

## Capabilities

### New Capabilities

- `cancel-plans`: the command that cancels the repository's unfinished Plan runs.

### Modified Capabilities

- `stage-apply`: the requirement "The Apply workflow only runs the commands" describes the two
  jobs (its scenarios about steps, permissions and concurrency now name the `apply` job, and
  "Plan and Apply never run at the same time" holds with the group at job level); the
  requirements "Apply installs Tackler's provider from the checked-out code" and "Apply builds the
  sign-in image from the checked-out code" name the `apply` job; a new requirement "Apply cancels
  the Plan runs that haven't finished before it waits" covers the first job.

## Impact

`.github/workflows/apply.yaml`, a new `cmd/cancel-plans` with its logic in `internal/`, the fake
GitHub API (`internal/testsupport/githubapi`: Plan runs listed by workflow and status, cancelled
by ID), the workflow text tests, CLAUDE.md and docs/design.md. The Apply run's `GITHUB_TOKEN` gets
`actions: write` in the first job only.
