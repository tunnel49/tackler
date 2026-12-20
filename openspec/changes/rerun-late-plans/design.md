## Context

Apply has two jobs: `cancel-plans` (no group, so it runs while a Plan holds `tackler-state`) and `apply` (group `tackler-state`, `needs: cancel-plans`). A Plan that starts after the Apply started but before the job `apply` waits for the group is cancelled by `cancel-plans` if it is listed in time; if it slips in after the listing, it takes the group first and the Apply waits for it, and its seal is out of date once the Apply ends. Either way that commit has no usable plan afterwards.

GitHub's concurrency groups now take `queue: max`: up to 100 runs wait, first in first out by the time each started waiting, instead of the newest replacing the one waiting ([GitHub docs](https://docs.github.com/en/actions/concepts/workflows-and-actions/concurrency)).

## Goals / Non-Goals

**Goals:** a Plan that arrives after an Apply started runs after that Apply; a run waiting for `tackler-state` is never cancelled by a later one.

**Non-Goals:** running again the Plans that started before the Apply (their commit is what the Apply applies, or older); planning after an Apply that nothing arrived during.

## Decisions

### 1. Cancel every unfinished Plan, then re-run the late ones from the job `apply`
The late Plans can't simply be left alone: one that starts waiting for the group before the job `apply` does runs first (first in first out), so the Apply waits for it and its plan is out of date. So `cancel-plans` cancels them all, as now, and hands on the late ones; the job `apply` re-runs them once it holds the group, and the re-runs then wait behind it. Alternative: hold the group from Apply's first job: then Apply would wait for a running Plan, which `cancel-plans` exists to avoid.

### 2. Re-run, not a new Plan of `main`
A re-run (`POST /repos/<repo>/actions/runs/<id>/rerun`) keeps the run's commit, event and inputs, so a late Plan started by hand with untaint inputs comes back as it was, and its plan ID is still that run's. A new dispatch of `main` would drop the inputs. A re-run of a push Plan whose commit `main` has since moved past is refused by Apply's `plan-id check-run` as today (`main has moved`), and a later push has its own Plan.

### 3. "Late" is created at or after the Apply run's start
`cancel-plans` reads its own run (`GET /repos/<repo>/actions/runs/<GITHUB_RUN_ID>`) and takes `run_started_at`, the start of this attempt; a Plan run whose `created_at` is not before it is late. The IDs go to `GITHUB_OUTPUT` as `late`, the job's output, and reach `requeue-plans` as `PLAN_RUNS` through `env:` (never a shell line). A 409 on cancel means the run finished on its own, so it isn't handed on.

### 4. `requeue-plans` checks each run before it re-runs it
It reads each run first and re-runs only a finished Plan run: a re-run of Apply's job `apply` alone reuses `late` from the first attempt, and those runs may already be running again. Its own command and package beside `plancancel`, so `cancel-plans` keeps no argument and each command does one thing.

### 5. Where the step sits
In the job `apply`, directly after `require-operator`, which moves before the two builds (the step-order scenario ignores where the builds are). So a failed build or plan check still re-runs the late Plans, and someone who isn't an operator re-runs nothing. The job's token gains `actions: write` for the re-run.

### 6. `queue: max` on both workflows' group
With the default single slot, a Plan that arrives while an Apply waits for the group (behind another Apply, or before its listing) cancels that Apply, and of two Plans arriving during an Apply only the later survives. `queue: max` with `cancel-in-progress: false` keeps every waiting run.

## Risks / Trade-offs

- [Several pushes during an Apply now each run a Plan, one after another] → Plans are read-only and short; each later one replaces the earlier seal anyway.
- [GitHub refuses a re-run of a run cancelled before it started] → the command stops with GitHub's message (spec `upstream-errors`) before the Apply's checks, so the run page says which Plan to start again; the Apply itself is not lost to that, since the step fails the job before any credential.
- [A queue longer than 100 cancels the extra runs] → far beyond Tackler's rate of runs.
