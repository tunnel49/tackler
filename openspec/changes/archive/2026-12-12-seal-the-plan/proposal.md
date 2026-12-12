# Proposal

## Why

The approval of an apply is the approver starting Apply with a plan ID, after reading the plan. That
only means something if the ID names exactly what was read: the same saved plan, made by the same
provider binaries, from the same commit, against the same state. Change 2 left the Plan run
reporting at most one stage to apply, but nothing is sealed or kept for Apply yet, so there is no
plan ID and nothing Apply could check (change request 3; main's `cmd/plan-id`, docs/design.md
"Approval").

## What Changes

- `stage plan-run`, when it has a stage to apply, seals what Apply will use: that stage's saved
  plan, its provider binaries and dependency lock, and a record of the run (run, commit, stage,
  state generation, modules). It writes them to a directory of their own and shows the **plan
  ID** on the run page (`<run number>-<16 hex digits>`, main's form), with how to apply it and
  that it holds only while main stays at the planned commit. With nothing to apply, or when the
  run stops, there is no plan ID and nothing is kept. The decision is the command's, not a
  workflow condition.
- `stage plan-run` takes two more run settings, the run's number and commit, checked with the
  others before any stage is used.
- `.github/workflows/plan.yaml` keeps the sealed directory for Apply for one day, in a step with
  no condition that keeps nothing when the command sealed nothing. Permissions are unchanged.
- New command `plan-id` (main's name, `cmd/plan-id`, logic in `internal/planid`), for Apply:
  - `plan-id check-run`: before any credential of Apply and before fetching any file, checks that
    a plan ID names an acceptable Plan run (a finished, successful run of the Plan workflow, in
    this repository, on main, started by a merge or by hand, at the very commit Apply runs at). It
    reads that one run from GitHub and nothing else; each way a run is unacceptable is refused
    with its own message, and a moved main says to plan again.
  - `plan-id open <dir>`: after the Plan run's files were fetched into `<dir>`, checks that they
    are exactly what the ID names, that the record belongs to that run and commit, and that
    nothing outside the seal is there; only then reports the stage, state generation and modules
    and lays the files over the checkout. Anything else is refused and reports nothing.
  - Both refuse something that is not a plan ID with a message that says what one looks like,
    and forgive surrounding spaces and upper case.
- **Correction to main** (DECISIONS.md A3): a file outside the seal makes Apply refuse the plan;
  main ignored such files while laying them over its checkout.
- Specs state outcomes; the mechanics (where settings come from, the record's format, the hash,
  the GitHub API call, the upload step's settings) are in design.md and get unit tests.
- Test support: a fake GitHub API (`internal/testsupport/githubapi`, local HTTP server) that
  serves workflow runs and records requests, for the `plan-id check-run` behaviour tests.
- Not carried over from main: the refresh kind in the record and in what Apply learns, a record
  shaped for three stages, ignoring files outside the seal, `plan-id seal` as a separate
  workflow step behind an `if:`.

## Capabilities

### New Capabilities
- `plan-id`: Apply's checks of a plan ID, through the command `plan-id`. Requirements added:
  - Check a plan ID with `plan-id check-run` and `plan-id open <dir>`
  - A plan ID is read as people type it
  - Something that is not a plan ID is refused
  - The Plan run is checked before anything is fetched
  - Each way a Plan run is unacceptable is refused with its own message
  - The fetched files are opened only if they are exactly what the plan ID names
  - Nothing outside the seal is accepted
  - The record must belong to the plan ID's run and Apply's commit
  - An opened plan tells Apply its stage, state generation and modules and is laid over the checkout
  - A refused plan tells Apply nothing

### Modified Capabilities
- `plan-run`:
  - Modified: "The run's settings are checked before anything is called" (adds the run's number
    and commit, `GITHUB_RUN_ID` and `GITHUB_SHA`, with a new scenario for them).
  - Modified: "The Plan workflow only runs the command" (the workflow also keeps the sealed
    directory for Apply for one day, with no condition; new scenario "The workflow keeps the
    sealed plan for a day"; the existing scenarios are unchanged).
  - Added: "A run with a stage to apply seals it for Apply"
  - Added: "The run page shows the plan ID and how to apply it"
  - Added: "Nothing is kept for Apply when there is nothing to apply"
  - Added: "The plan ID changes with anything sealed"
- `stage-plan`: not changed (`stage plan <stage>` seals nothing).

## Impact

- Code: `internal/planid` (new: seal, hash, ID parsing, run check, open), `cmd/plan-id` (new,
  thin), `internal/stage` (the run seals through `internal/planid`; two more run settings; run
  page section), `.github/workflows/plan.yaml` (upload step). Standard library only.
- Test support: new `internal/testsupport/githubapi`; `fakecli` and `clitest` unchanged. New
  behaviour tests in `tests/behaviour/plan-id/`; additions in `tests/behaviour/stage/` and
  `tests/behaviour/workflows/`. Existing plan-run behaviour tests set the two new run settings in
  their valid run.
- Apply (a later request) will run `plan-id check-run`, fetch the artifact `plan` of the run it
  names into an empty directory, and run `plan-id open`; it needs `actions: read`.
- Nothing live changes: the Plan run uploads an artifact that nothing reads yet.
- Docs: `docs/design.md` (Seal and plan ID section), CLAUDE.md, README.md,
  `docs/owner-review.md` (Change 3).
