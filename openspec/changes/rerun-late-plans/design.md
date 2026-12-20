## Context

Apply has two jobs: `cancel-plans` (no group, so it runs while a Plan holds `tackler-state`) and `apply` (group `tackler-state`, `needs: cancel-plans`). A Plan that starts after the Apply started but before the job `apply` waits for the group is cancelled by `cancel-plans` if it is listed in time; if it slips in after the listing, it takes the group first and the Apply waits for it, and its seal is out of date once the Apply ends. Either way that commit has no usable plan afterwards.

GitHub's concurrency groups now take `queue: max`: up to 100 runs wait, first in first out by the time each started waiting, instead of the newest replacing the one waiting ([GitHub docs](https://docs.github.com/en/actions/concepts/workflows-and-actions/concurrency)).

## Goals / Non-Goals

**Goals:** a Plan that arrives after an Apply started runs after that Apply; a run waiting for `tackler-state` is never cancelled by a later one.

**Non-Goals:** running again the Plans that started before the Apply (their commit is what the Apply applies, or older); planning after an Apply that nothing arrived during.

## Decisions

### 1. Cancel every unfinished Plan, then re-run the late ones from the job `apply`
The late Plans can't simply be left alone: one that starts waiting for the group before the job `apply` does runs first (first in first out), so the Apply waits for it and its plan is out of date. So `cancel-plans` cancels them all, unchanged, and the job `apply` re-runs the late ones once it holds the group; the re-runs then wait behind it. Alternative: hold the group from Apply's first job: then Apply would wait for a running Plan, which `cancel-plans` exists to avoid.

### 2. `requeue-plans` finds the late runs itself
It reads its own run (`GET /repos/<repo>/actions/runs/<GITHUB_RUN_ID>`, `run_started_at`: this attempt's start), lists the finished Plan runs (`status=completed`, 100 a page) and re-runs those whose `created_at` is not before that start. It runs while the job `apply` holds the group, so such a run either was cancelled by `cancel-plans` or slipped in after the cancel's listing and ran before the Apply took the group (its seal is out of date once the Apply ends); both need to run again. Nothing passes between the jobs, so `cancel-plans` stays as it is and no ID reaches a shell line. Alternative considered: `cancel-plans` hands the cancelled IDs on as a job output; more moving parts, and it would miss the run that slipped past the listing. A late Plan cancelled by hand in that minute is re-run too: harmless, a Plan only reads.

### 3. Re-run, not a new Plan of `main`
A re-run (`POST /repos/<repo>/actions/runs/<id>/rerun`) keeps the run's commit, event and inputs, so a late Plan started by hand with untaint inputs comes back as it was, and its plan ID is still that run's. A new dispatch of `main` would drop the inputs. A re-run of a push Plan whose commit `main` has since moved past is refused by Apply's `plan-id check-run` as today (`main has moved`), and the later push has its own Plan.

### 4. Where the step sits
In the job `apply`, directly after `require-operator`, which moves before the two builds (the step-order scenario ignores where the builds are). So a failed build or plan check still re-runs the late Plans, and a re-run attempt by someone who isn't an operator re-runs nothing. The job's token gains `actions: write` for the re-run.

### 5. `queue: max` on both workflows' group
With the default single slot, a Plan that arrives while an Apply waits for the group cancels that Apply, and of two Plans arriving during an Apply only the later survives. `queue: max` with `cancel-in-progress: false` keeps every waiting run.

## Risks / Trade-offs

- [Several pushes during an Apply now each run a Plan, one after another] → Plans only read and are short; each later seal replaces the earlier.
- [GitHub refuses to re-run a run cancelled before it started] → the command stops with GitHub's message (spec `upstream-errors`), so the run page names the Plan to start again; this happens before any credential.
- [A queue longer than 100 cancels the extra runs] → far beyond Tackler's rate of runs.
