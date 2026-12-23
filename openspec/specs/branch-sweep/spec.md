# branch-sweep Specification

## Purpose

Delete the branches of merged pull requests, which GitHub keeps under each pull request, so that no one deletes them by hand, and list every other branch with why it was kept.

Conventions used in the scenarios below. "A valid run" is `sweep-branches`, run with the settings
that name the repository `tunnel49/tackler` (`GITHUB_REPOSITORY`), the GitHub API's address
(`GITHUB_API_URL`) and the job's GitHub token `ghs_example` (`GITHUB_TOKEN`), with a run page
(`GITHUB_STEP_SUMMARY`); the GitHub API is a fake that serves the branches and pull requests a
scenario describes and records every request. The repository's default branch is `main`, which is
protected. A pull request "from" a branch has it as head, in this repository; "at" a commit means
its head commit. "Stopped" means: exit code 1, and a line on stderr that starts with `::error::`
and names the cause. The token never appears on stdout or stderr.

## Requirements

### Requirement: The branches of merged pull requests are deleted with `sweep-branches`
The command `sweep-branches` SHALL take no argument and no flag, and SHALL ask GitHub to delete,
once each, every branch that a merged pull request is from and that still points at that pull
request's head commit, unless the branch is protected, is the default branch, or is the head or
the base of an open pull request. It SHALL delete no other branch. It SHALL read every branch and
every pull request of the repository, however many there are.

#### Scenario: Merged pull requests' branches are deleted
- **WHEN** a valid run is made and the repository has branches `main`, `done-a` (at commit `a1`), `done-b` (at `b1`), `closed-c`, `loose-d`, `pushed-e` (at `e2`), `open-f`, `base-g` (at `g1`) and `kept-h` (protected, at `h1`), with pull requests 1 merged from `done-a` at `a1`, 2 merged from `done-b` at `b1`, 3 closed without merging from `closed-c`, 4 merged from `pushed-e` at `e1`, 5 open from `open-f`, 6 merged from `base-g` at `g1`, 7 open from `open-f` into `base-g`, and 8 merged from `kept-h` at `h1`
- **THEN** the command exits 0 and has asked GitHub to delete `done-a` and `done-b`, each exactly once, and no other branch

#### Scenario: More than a hundred branches and pull requests
- **WHEN** a valid run is made and the repository has 150 branches `done-1` to `done-150`, each the branch of a merged pull request at its commit
- **THEN** the command exits 0 and has asked GitHub to delete all 150 branches, each exactly once

#### Scenario: Nothing to delete
- **WHEN** a valid run is made and the repository's only branches are `main` and `loose-d`, with no pull request
- **THEN** the command exits 0, asks GitHub to delete no branch, and the run page says that no branch was deleted

#### Scenario: Wrong arguments to sweep-branches
- **WHEN** the command is run as `sweep-branches main` or `sweep-branches --all`
- **THEN** it exits 2 and prints a usage line `usage: sweep-branches` on stderr
- **AND** it makes no request to GitHub

### Requirement: The run page lists what was deleted and what was kept, and why
The command SHALL write to the run page (spec `run-log`) each branch it deleted with its pull
request, and each branch it kept besides the default branch with the reason: protected, open pull
request, closed without merging, changed since the merge, or no pull request.

#### Scenario: The run page names every branch
- **WHEN** a valid run is made with the branches and pull requests of Scenario "Merged pull requests' branches are deleted"
- **THEN** the run page, and the log, list `done-a` with pull request 1 and `done-b` with pull request 2 as deleted
- **AND** they list `kept-h` as protected, `open-f` and `base-g` as having an open pull request, `closed-c` as closed without merging, `pushed-e` as changed since the merge and `loose-d` as having no pull request

### Requirement: The settings are checked before any call
The command SHALL check `GITHUB_REPOSITORY` (`<owner>/<name>`), `GITHUB_API_URL` (an `http` or
`https` URL with a host), `GITHUB_TOKEN` and `GITHUB_STEP_SUMMARY` (set) before any request, and
stop with one message that names every one that is missing or malformed.

#### Scenario: sweep-branches's settings are missing or malformed
- **WHEN** a valid run is made without `GITHUB_TOKEN` and with `GITHUB_REPOSITORY=tackler`, and again with `GITHUB_API_URL=example-api`
- **THEN** it is stopped with one message that names `GITHUB_TOKEN` and `GITHUB_REPOSITORY` (the first time) or `GITHUB_API_URL` (the second)
- **AND** it makes no request to GitHub

### Requirement: GitHub's refusal is shown with GitHub's own message
When GitHub refuses to list the branches or the pull requests, or can't be reached, the command
SHALL stop with a message that holds GitHub's own message or the reason it couldn't be reached
(spec `upstream-errors`), and SHALL delete nothing. When GitHub refuses to delete a branch, the
command SHALL name the branch with GitHub's own message, go on with the other branches, and exit 1
at the end.

#### Scenario: GitHub refuses to list the pull requests
- **WHEN** a valid run is made with the branch `done-a` of merged pull request 1, and GitHub answers every request to list pull requests with 403 and `{"message":"Resource not accessible by integration"}`
- **THEN** it is stopped with a message that holds `Resource not accessible by integration`
- **AND** it asks GitHub to delete no branch

#### Scenario: GitHub refuses to delete a branch
- **WHEN** a valid run is made with the branches `done-a` and `done-b` of merged pull requests 1 and 2, and GitHub answers the delete of `done-a` with 422 and `{"message":"Cannot delete this branch"}`
- **THEN** it is stopped with a message that names `done-a` and holds `Cannot delete this branch`
- **AND** it has asked GitHub to delete `done-b`, and the run page lists `done-b` as deleted

#### Scenario: GitHub can't be reached by sweep-branches
- **WHEN** a valid run is made with `GITHUB_API_URL` naming an address where nothing listens
- **THEN** it is stopped with a message that holds the reason the request failed

### Requirement: The sweep workflow runs after every merge and only runs the command
The workflow `.github/workflows/sweep-branches.yaml` SHALL run on every push to `main`, once a day
and when started by hand, with no input; SHALL have one job that holds `contents: write` and
`pull-requests: read` and no other permission, in one concurrency group that never cancels a run;
and SHALL only check out the code, install the toolchain and run `sweep-branches` with the job's
token.

#### Scenario: The sweep runs after a merge, daily and by hand
- **WHEN** the workflow file is read
- **THEN** it runs on `push` to `main`, on a `schedule` and on `workflow_dispatch` with no input, and on nothing else

#### Scenario: The sweep job holds only what it needs
- **WHEN** the workflow file is read
- **THEN** the workflow's permissions are `contents: read`, its one job's are `contents: write` and `pull-requests: read` alone, and the job is in a concurrency group that doesn't cancel a run in progress
- **AND** its steps are the checkout (without kept credentials), the toolchain and `go run ./cmd/sweep-branches` with `GITHUB_TOKEN` set to the job's token
