# cancel-plans Specification

## Purpose

Cancel the repository's Setup · Plan runs that haven't finished, so that an Apply never waits for
a Plan whose seal it is about to make out of date.

Conventions used in the scenarios below. "A valid run" is `cancel-plans`, run with the settings
that name the repository `tunnel49/tackler` (`GITHUB_REPOSITORY`), the GitHub API's address
(`GITHUB_API_URL`) and the job's GitHub token `ghs_example` (`GITHUB_TOKEN`); the GitHub API is a
fake that serves the workflow runs a scenario describes and records every request. A Plan run is
a run of `.github/workflows/plan.yaml`, an Apply run one of `.github/workflows/apply.yaml`.
"Stopped" means: exit code 1, and one line on stderr that starts with `::error::` and names the
cause. The command runs no program, and the token never appears on stdout or stderr.

## Requirements

### Requirement: Cancel the Plan runs that haven't finished with `cancel-plans`
The command `cancel-plans` SHALL take no argument and no flag, and SHALL ask GitHub to cancel
every Plan run of the repository's branch `main` whose status is `requested`, `queued`, `waiting`, `pending` or
`in_progress`, each once, and no other run. It SHALL name on stdout each run it cancelled, or say
that there was no Plan run to cancel. A run on another branch is a pull request's check and SHALL
be left alone.

#### Scenario: Unfinished Plan runs are cancelled
- **WHEN** a valid run is made and the repository has, on `main`, Plan runs 11 (`requested`), 12 (`queued`), 13 (`waiting`), 14 (`pending`), 15 (`in_progress`) and 16 (`completed`), and Apply run 17 (`in_progress`)
- **THEN** the command exits 0 and has asked GitHub to cancel runs 11, 12, 13, 14 and 15, each exactly once, and no other run
- **AND** stdout names runs 11, 12, 13, 14 and 15

#### Scenario: No Plan run to cancel
- **WHEN** a valid run is made and the repository's only Plan run is 16 (`completed`)
- **THEN** the command exits 0, asks GitHub to cancel no run, and stdout says that there was no Plan run to cancel

#### Scenario: Wrong arguments to cancel-plans
- **WHEN** the command is run as `cancel-plans 12` or `cancel-plans --all`
- **THEN** it exits 2 and prints a usage line `usage: cancel-plans` on stderr
- **AND** it makes no request to GitHub

#### Scenario: Another branch's Plan run is left alone
- **WHEN** a valid run is made and the repository has Plan runs 12 (`in_progress`) on branch `feature` and 15 (`in_progress`) on `main`
- **THEN** the command exits 0, has asked GitHub to cancel run 15 and no other run, and stdout doesn't name run 12

### Requirement: A Plan run that finishes first is not an error
When GitHub answers a cancel with 409 (the run finished in the meantime), the command SHALL say so
on stdout and go on with the other runs.

#### Scenario: A Plan run finishes before it is cancelled
- **WHEN** a valid run is made with Plan runs 12 (`queued`) and 15 (`in_progress`), and GitHub answers the cancel of run 15 with 409 and `{"message":"Cannot cancel a workflow run that is completed."}`
- **THEN** the command exits 0, has asked GitHub to cancel runs 12 and 15, and stdout says that run 15 had already finished

### Requirement: The settings are checked before any call
The command SHALL check `GITHUB_REPOSITORY` (`<owner>/<name>`), `GITHUB_API_URL` (an `http` or
`https` URL with a host) and `GITHUB_TOKEN` (set) before any request, and stop with one message
that names every one that is missing or malformed.

#### Scenario: Settings are missing or malformed
- **WHEN** a valid run is made without `GITHUB_TOKEN` and with `GITHUB_REPOSITORY=tackler`, and again with `GITHUB_API_URL=example-api`
- **THEN** it is stopped with one message that names `GITHUB_TOKEN` and `GITHUB_REPOSITORY` (the first time) or `GITHUB_API_URL` (the second)
- **AND** it makes no request to GitHub

### Requirement: GitHub's refusal stops the command with GitHub's own message
When GitHub refuses to list the Plan runs or to cancel one with anything but 409, or can't be
reached, the command SHALL stop with a message that holds GitHub's own message or the reason it
couldn't be reached (spec `upstream-errors`), and SHALL cancel nothing after it.

#### Scenario: GitHub refuses to list the Plan runs
- **WHEN** a valid run is made with Plan run 12 (`queued`) and GitHub answers every request to list runs with 403 and `{"message":"Resource not accessible by integration"}`
- **THEN** it is stopped with a message that holds `Resource not accessible by integration`
- **AND** it asks GitHub to cancel no run, and neither stdout nor stderr contains `ghs_example`

#### Scenario: GitHub refuses to cancel a Plan run
- **WHEN** a valid run is made with Plan run 12 (`queued`) and GitHub answers its cancel with 403 and `{"message":"Resource not accessible by integration"}`
- **THEN** it is stopped with a message that names run 12 and holds `Resource not accessible by integration`
- **AND** neither stdout nor stderr contains `ghs_example`

#### Scenario: GitHub can't be reached
- **WHEN** a valid run is made with `GITHUB_API_URL` naming an address where nothing listens
- **THEN** it is stopped with a message that holds the reason the request failed
