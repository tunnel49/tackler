# requeue-plans Specification

## Purpose

Run again the Setup · Plan runs that arrived after the Apply started and were cancelled or ran before it, so that they run after the Apply instead of being lost or left out of date.

In these scenarios "a valid run" is `requeue-plans`, run as Apply run 17, which started at `2026-12-20T10:00:00Z`, with `GITHUB_REPOSITORY=tunnel49/tackler`, the fake GitHub API's address as `GITHUB_API_URL`, `GITHUB_TOKEN=ghs_example` and `GITHUB_RUN_ID=17`; a Plan run is a run of `.github/workflows/plan.yaml`. "Stopped" means exit code 1 and one line on stderr that starts with `::error::` and names the cause. The command runs no program, and the token never appears on stdout or stderr.

## Requirements

### Requirement: Re-run the Plan runs that arrived after the Apply started with `requeue-plans`
The command `requeue-plans` SHALL take no argument and no flag, and SHALL ask GitHub once to
re-run, with the commit and inputs it had, each Plan run of `main` that has finished, whatever its
conclusion, and was created at or after the start of its own run (`GITHUB_RUN_ID`, the Apply
run), and no other run. A run on another branch is a pull request's check and SHALL be left alone. It SHALL name
on stdout each run it re-ran, or say that there was no Plan run to re-run.

#### Scenario: The Plan runs that arrived after the Apply started are re-run
- **WHEN** a valid run is made and the repository has, on `main`, cancelled Plan runs 12 (created `2026-12-20T09:58:00Z`), 14 (created `2026-12-20T10:00:40Z`) and 15 (created `2026-12-20T10:00:00Z`), Plan run 13 (`completed`, `success`, created `2026-12-20T09:59:00Z`), Plan run 16 (`completed`, `success`, created `2026-12-20T10:01:00Z`) and Plan run 18 (`pending`, created `2026-12-20T10:02:00Z`)
- **THEN** the command exits 0 and has asked GitHub to re-run runs 14, 15 and 16, each exactly once, and no other run
- **AND** stdout names runs 14, 15 and 16

#### Scenario: No Plan run to re-run
- **WHEN** a valid run is made and the repository's only finished Plan run is 12 (cancelled, created `2026-12-20T09:58:00Z`)
- **THEN** the command exits 0, asks GitHub to re-run no run, and stdout says that there was no Plan run to re-run

#### Scenario: Wrong arguments to requeue-plans
- **WHEN** the command is run as `requeue-plans 14` or `requeue-plans --all`
- **THEN** it exits 2 and prints a usage line `usage: requeue-plans` on stderr
- **AND** it makes no request to GitHub

#### Scenario: Another branch's Plan run is not re-run
- **WHEN** a valid run is made and the repository has finished Plan runs 14 (created `2026-12-20T10:00:40Z`) on branch `feature` and 15 (created `2026-12-20T10:00:50Z`) on `main`
- **THEN** the command exits 0, has asked GitHub to re-run run 15 and no other run, and stdout doesn't name run 14

### Requirement: requeue-plans checks its settings before any call
The command SHALL check `GITHUB_REPOSITORY` (`<owner>/<name>`), `GITHUB_API_URL` (an `http` or
`https` URL with a host), `GITHUB_TOKEN` (set) and `GITHUB_RUN_ID` (a positive whole number)
before any request, and stop with one message that names every one that is missing or malformed.

#### Scenario: requeue-plans's settings are missing or malformed
- **WHEN** a valid run is made without `GITHUB_TOKEN` and with `GITHUB_RUN_ID=latest`, and again with `GITHUB_REPOSITORY=tackler` and `GITHUB_API_URL=example-api`
- **THEN** it is stopped with one message that names `GITHUB_TOKEN` and `GITHUB_RUN_ID` (the first time) or `GITHUB_REPOSITORY` and `GITHUB_API_URL` (the second)
- **AND** it makes no request to GitHub

### Requirement: GitHub's refusal stops requeue-plans with GitHub's own message
When GitHub refuses to show the Apply run, to list the Plan runs or to re-run one, or can't be
reached, the command SHALL stop with a message that holds GitHub's own message or the reason it
couldn't be reached (spec `upstream-errors`), and SHALL re-run nothing after it.

#### Scenario: GitHub refuses to show the Apply run
- **WHEN** a valid run is made with cancelled Plan run 14 (created `2026-12-20T10:00:40Z`) and GitHub answers the request for run 17 with 404 and `{"message":"Not Found"}`
- **THEN** it is stopped with a message that names run 17 and holds `Not Found`
- **AND** it asks GitHub to re-run no run

#### Scenario: GitHub refuses to list the Plan runs to re-run
- **WHEN** a valid run is made and GitHub answers every request to list runs with 403 and `{"message":"Resource not accessible by integration"}`
- **THEN** it is stopped with a message that holds `Resource not accessible by integration`
- **AND** it asks GitHub to re-run no run, and neither stdout nor stderr contains `ghs_example`

#### Scenario: GitHub refuses to re-run a Plan run
- **WHEN** a valid run is made with cancelled Plan runs 14 (created `2026-12-20T10:00:40Z`) and 15 (created `2026-12-20T10:00:50Z`), and GitHub answers the re-run of run 14 with 403 and `{"message":"Resource not accessible by integration"}`
- **THEN** it is stopped with a message that names run 14 and holds `Resource not accessible by integration`
- **AND** it has not asked GitHub to re-run run 15, and neither stdout nor stderr contains `ghs_example`

#### Scenario: GitHub can't be reached by requeue-plans
- **WHEN** a valid run is made with `GITHUB_API_URL` naming an address where nothing listens
- **THEN** it is stopped with a message that holds the reason the request failed
