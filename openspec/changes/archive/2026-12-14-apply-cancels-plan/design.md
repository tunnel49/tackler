## Context

Plan (`plan.yaml`) and Apply (`apply.yaml`) share the concurrency group `tackler-state` with
`cancel-in-progress: false`, both at the workflow's level. An Apply started while a Plan is queued
or running waits for it (tackler#127).

## Decisions

### Decision 1: Apply cancels Plans through the API, in a job of its own

GitHub's `cancel-in-progress` can't tell a Plan from an Apply in the same group, and an Apply must
never be cancelled mid-way. So Apply's first job, `cancel-plans`, asks GitHub to cancel the Plan
runs, and the job `apply` takes `tackler-state` at job level once that job is done. A step inside
the job `apply` couldn't do it: the job waits for the group before its first step runs.

- The first job has no environment, no Google sign-in and no concurrency group, and the job's
  token gets `actions: write` there only; the job `apply` keeps `actions: read`.
- It checks the operator first (`require-operator`), as the job `apply` does: someone who may
  start the workflow but isn't an operator cancels nothing.
- The job `apply` `needs:` it: when GitHub refuses a cancel, Apply stops before it waits for the
  group, with GitHub's message, rather than wait for a Plan it was meant to stop.
- A Plan started between the cancel and the job `apply` taking the group is still waited for. The
  window is short and harmless (the Apply waits, as before).

### Decision 2: Unfinished runs are listed per status

GitHub's list of a workflow's runs filters by one status at a time. The command lists Plan runs
(`/actions/workflows/plan.yaml/runs`) once for each of `requested`, `queued`, `waiting`, `pending`
and `in_progress`, 100 a page, first page only: the group lets at most one Plan run and one wait,
so more never build up. Listing every run and filtering would read the whole history instead.

### Decision 3: 409 means the run finished first

GitHub answers a cancel of a finished run with 409. That is the outcome the command wants, so it
says so and goes on; any other refusal stops it (spec `upstream-errors`). It never uses
`force-cancel`.

## Risks / Trade-offs

- `actions: write` lets that job's token cancel or re-run any workflow run of the repository; the
  job runs only the operator check and `cancel-plans`, from the checked-out code.
- A cancelled Plan leaves no sealed plan; Apply's next Plan (tackler#85) is started separately.
