# manual-steps-issue Specification

## Purpose

Tell the owner, through one GitHub issue, which stage 2 modules are left out and the steps only
they can take, after every Plan run that planned stage 2.

Conventions used in the scenarios below. "A valid run" is `manual-issue`, run with the settings
`GITHUB_REPOSITORY=tunnel49/tackler`, `GITHUB_API_URL` (the fake GitHub API's address),
`GITHUB_TOKEN=ghs_example`, `GITHUB_SERVER_URL=https://github.com`, `GITHUB_RUN_ID=555`,
`GITHUB_STEP_SUMMARY` naming a writable file, in a working directory whose `manual-steps.json`
(left by `stage plan-run`) holds
`[{"module":"planning","reason":"App t49-tackler-tracking isn't ready: example-reason"}]`, unless
the scenario says otherwise. The GitHub API is a fake that serves the repository's issues and
labels and records every request; the repository has the label `tackler:manual`. "The title" is
`Tackler: steps to take by hand`; "the issue" is an open issue of the repository with the title,
opened by `github-actions[bot]`. "The run's address" is
`https://github.com/tunnel49/tackler/actions/runs/555`. "Stopped" means: exit code 1, and one
line on stderr that starts with `::error::` and names the cause. The token never appears on stdout
or stderr.

## Requirements

### Requirement: Open the issue when modules are left out
When `manual-steps.json` lists modules and there is no issue, `manual-issue` SHALL open one with the
title, labelled `tackler:manual` when the repository has that label, whose body holds a line for
each module, in the order given, that starts with the module's name in a code span followed by
its reason, and the run's address. It SHALL say on stdout and on the run page which issue it
opened.

#### Scenario: No issue yet
- **WHEN** a valid run is made and the repository has no issue
- **THEN** the command exits 0 and the repository has one open issue with the title, opened by `github-actions[bot]` and labelled `tackler:manual`
- **AND** its body holds the line ``- `planning`: App t49-tackler-tracking isn't ready: example-reason`` and the run's address
- **AND** stdout and `GITHUB_STEP_SUMMARY` name the issue's address

#### Scenario: Two modules keep their order
- **WHEN** a valid run is made with `manual-steps.json` listing `planning` then `labels`, and the repository has no issue
- **THEN** the issue's body holds the line for `planning` before the line for `labels`

#### Scenario: The label doesn't exist yet
- **WHEN** a valid run is made and the repository has no issue and no label `tackler:manual`
- **THEN** the command exits 0, the repository has one open issue with the title and no label, and the repository still has no label `tackler:manual`

### Requirement: Update the issue while modules are left out
When `manual-steps.json` lists modules and there is an issue, `manual-issue` SHALL replace its body as
in "Open the issue when modules are left out", give it the label `tackler:manual` when the
repository has it and the issue doesn't, and open no other issue. It SHALL say on stdout and on
the run page which issue it updated.

#### Scenario: The issue is updated
- **WHEN** a valid run is made and the issue exists with an older body and no label
- **THEN** the command exits 0, the issue's body holds the line for `planning` and the run's address, it is labelled `tackler:manual`, and no issue was opened
- **AND** stdout and `GITHUB_STEP_SUMMARY` name the issue's address

### Requirement: Close the issue when nothing is left out
When `manual-steps.json` holds `[]`, `manual-issue` SHALL close the issue as completed, saying so on stdout
and on the run page, and SHALL make no change when there is none.

#### Scenario: Nothing left out closes the issue
- **WHEN** a valid run is made with `manual-steps.json` holding `[]` and the issue exists
- **THEN** the command exits 0, the issue is closed as completed, and stdout and `GITHUB_STEP_SUMMARY` name it

#### Scenario: Nothing left out and no issue
- **WHEN** a valid run is made with `manual-steps.json` holding `[]` and the repository has no issue
- **THEN** the command exits 0 and makes no request that changes anything

### Requirement: The issue is left alone when stage 2 wasn't planned
When there is no `manual-steps.json` (the Plan run didn't reach stage 2), `manual-issue` SHALL
make no request to GitHub and SHALL say on stdout that the issue is left as it is.

#### Scenario: Stage 2 not reached
- **WHEN** a valid run is made with no `manual-steps.json` and the issue exists
- **THEN** the command exits 0, makes no request, and stdout says the issue is left as it is

### Requirement: Only Tackler's own issue is touched
`manual-issue` SHALL treat as the issue only an open issue with the title opened by
`github-actions[bot]`; an issue anyone else opened, whatever its title or labels, SHALL be neither
edited nor closed.

#### Scenario: Someone else's issue with the title
- **WHEN** a valid run is made and the repository's only issue is open, has the title and the label `tackler:manual`, and was opened by `someone-else`
- **THEN** that issue is unchanged and a new issue with the title is opened by `github-actions[bot]`

#### Scenario: Someone else's issue is not closed
- **WHEN** a valid run is made with `manual-steps.json` holding `[]` and the repository's only issue is open, has the title, and was opened by `someone-else`
- **THEN** that issue is still open and no request changes anything

### Requirement: Bad settings stop before any request
`manual-issue` SHALL stop before any request when `GITHUB_REPOSITORY`, `GITHUB_API_URL`,
`GITHUB_TOKEN`, `GITHUB_SERVER_URL`, `GITHUB_RUN_ID`, `GITHUB_REF` or `GITHUB_STEP_SUMMARY` is missing while
there is a `manual-steps.json`, or when it isn't a JSON list of objects with a non-empty
`module` and `reason`.

#### Scenario: A setting is missing
- **WHEN** a valid run is made with `GITHUB_TOKEN` unset
- **THEN** it is stopped, naming `GITHUB_TOKEN`, and no request was made

#### Scenario: Steps that can't be read
- **WHEN** a valid run is made with `manual-steps.json` holding `not-json`, and again `[{"module":""}]`
- **THEN** each is stopped, naming `manual-steps.json`, and no request was made

### Requirement: GitHub's refusal stops the command with its message
When GitHub refuses a request or can't be reached, `manual-issue` SHALL stop with a message that
says what it was doing and holds GitHub's own message (spec `upstream-errors`).

#### Scenario: GitHub refuses to open the issue
- **WHEN** a valid run is made, the repository has no issue, and GitHub answers the request that opens an issue with status 403 and the message `example-refusal`
- **THEN** it is stopped with a message that contains `can't open` and `example-refusal`

### Requirement: Only main's Plan runs touch the issue
The issue describes `main`. On any other ref (`GITHUB_REF`), `manual-issue` SHALL make no request to
GitHub and SHALL say on stdout that the issue is left as it is. A valid run has
`GITHUB_REF=refs/heads/main`.

#### Scenario: A branch's run leaves the issue alone
- **WHEN** a valid run is made with `GITHUB_REF=refs/heads/feature`, with `manual-steps.json` listing `planning` and again holding `[]`, and the issue exists
- **THEN** each time the command exits 0, makes no request, and stdout says the issue is left as it is
