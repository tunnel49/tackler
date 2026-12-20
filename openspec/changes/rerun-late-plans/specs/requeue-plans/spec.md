## Purpose

Run again the Setup · Plan runs that an Apply cancelled although they arrived after it started, so that they wait behind the Apply instead of being lost.

In these scenarios "a valid run" is `requeue-plans`, run with `GITHUB_REPOSITORY=tunnel49/tackler`, the fake GitHub API's address as `GITHUB_API_URL` and `GITHUB_TOKEN=ghs_example`; "stopped" means exit code 1 and one line on stderr that starts with `::error::` and names the cause; the token never appears on stdout or stderr.

## ADDED Requirements

### Requirement: Re-run the Plan runs named in `PLAN_RUNS` with `requeue-plans`
The command `requeue-plans` SHALL take no argument and no flag, and SHALL ask GitHub once to
re-run each run whose ID `PLAN_RUNS` names (IDs separated by spaces), with the commit and
inputs it had. It SHALL name on stdout each run it re-ran, or say that there was no Plan run to
re-run.

#### Scenario: The late Plan runs are re-run
- **WHEN** a valid run is made with `PLAN_RUNS=14 15` and Plan runs 14 and 15 are `completed`
- **THEN** the command exits 0 and has asked GitHub to re-run runs 14 and 15, each exactly once, and no other run
- **AND** stdout names runs 14 and 15

#### Scenario: No Plan run to re-run
- **WHEN** a valid run is made with `PLAN_RUNS` empty
- **THEN** the command exits 0, makes no request to GitHub, and stdout says that there was no Plan run to re-run

#### Scenario: Wrong arguments to requeue-plans
- **WHEN** the command is run as `requeue-plans 14` or `requeue-plans --all`
- **THEN** it exits 2 and prints a usage line `usage: requeue-plans` on stderr
- **AND** it makes no request to GitHub

### Requirement: requeue-plans leaves alone a run that isn't a finished Plan run
The command SHALL re-run only a run of `.github/workflows/plan.yaml` that has finished, and SHALL
say on stdout why it left each other run alone.

#### Scenario: A run that isn't a finished Plan run is left alone
- **WHEN** a valid run is made with `PLAN_RUNS=14 17` and Plan run 14 is `queued` (an earlier attempt of this Apply re-ran it) and run 17 is a run of `apply.yaml`
- **THEN** the command exits 0, asks GitHub to re-run no run, and stdout says that run 14 hasn't finished and that run 17 is not a Setup · Plan run

### Requirement: requeue-plans checks its settings before any call
The command SHALL check `GITHUB_REPOSITORY` (`<owner>/<name>`), `GITHUB_API_URL` (an `http` or
`https` URL with a host), `GITHUB_TOKEN` (set) and `PLAN_RUNS` (empty, or positive whole numbers
separated by spaces) before any request, and stop with one message that names every one that is
missing or malformed.

#### Scenario: requeue-plans's settings are missing or malformed
- **WHEN** a valid run is made without `GITHUB_TOKEN` and with `PLAN_RUNS=14,15`, and again with `GITHUB_API_URL=example-api`
- **THEN** it is stopped with one message that names `GITHUB_TOKEN` and `PLAN_RUNS` (the first time) or `GITHUB_API_URL` (the second)
- **AND** it makes no request to GitHub

### Requirement: GitHub's refusal stops requeue-plans with GitHub's own message
When GitHub refuses to show a run or to re-run one, or can't be reached, the command SHALL stop
with a message that names the run and holds GitHub's own message or the reason it couldn't be
reached (spec `upstream-errors`), and SHALL re-run nothing after it.

#### Scenario: GitHub refuses to re-run a Plan run
- **WHEN** a valid run is made with `PLAN_RUNS=14 15`, both `completed`, and GitHub answers the re-run of run 14 with 403 and `{"message":"Resource not accessible by integration"}`
- **THEN** it is stopped with a message that names run 14 and holds `Resource not accessible by integration`
- **AND** it has not asked GitHub to re-run run 15, and neither stdout nor stderr contains `ghs_example`

#### Scenario: GitHub can't be reached by requeue-plans
- **WHEN** a valid run is made with `PLAN_RUNS=14` and `GITHUB_API_URL` naming an address where nothing listens
- **THEN** it is stopped with a message that holds the reason the request failed
