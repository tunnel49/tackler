## MODIFIED Requirements

### Requirement: The settings are checked before any call
The command SHALL check `GITHUB_REPOSITORY` (`<owner>/<name>`), `GITHUB_API_URL` (an `http` or
`https` URL with a host), `GITHUB_TOKEN` (set), `GITHUB_RUN_ID` (a positive whole number) and
`GITHUB_OUTPUT` (set) before any request, and stop with one message
that names every one that is missing or malformed.

#### Scenario: Settings are missing or malformed
- **WHEN** a valid run is made without `GITHUB_TOKEN` and with `GITHUB_REPOSITORY=tackler`, and again with `GITHUB_API_URL=example-api`
- **THEN** it is stopped with one message that names `GITHUB_TOKEN` and `GITHUB_REPOSITORY` (the first time) or `GITHUB_API_URL` (the second)
- **AND** it makes no request to GitHub

#### Scenario: The Apply run and the output file are missing
- **WHEN** a valid run is made without `GITHUB_OUTPUT` and with `GITHUB_RUN_ID=latest`
- **THEN** it is stopped with one message that names `GITHUB_OUTPUT` and `GITHUB_RUN_ID`
- **AND** it makes no request to GitHub

### Requirement: GitHub's refusal stops the command with GitHub's own message
When GitHub refuses to say when the Apply run started, to list the Plan runs or to cancel one with anything but 409, or can't be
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

#### Scenario: GitHub refuses to say when the Apply run started
- **WHEN** a valid run is made as Apply run 17 with Plan run 12 (`queued`) and GitHub answers the request for run 17 with 404 and `{"message":"Not Found"}`
- **THEN** it is stopped with a message that names run 17 and holds `Not Found`
- **AND** it asks GitHub to cancel no run

## ADDED Requirements

### Requirement: cancel-plans hands on the Plan runs created after its Apply started
The command SHALL write to `GITHUB_OUTPUT` the output `late`: the IDs, ascending and separated
by spaces, of the runs it cancelled that were created at or after the start of its own run
(`GITHUB_RUN_ID`, the Apply run), empty when there are none. It SHALL say on stdout that each of
those will run again after the Apply.

#### Scenario: Plan runs created after the Apply started are handed on
- **WHEN** a valid run is made as Apply run 17, which started at `2026-12-20T10:00:00Z`, and the repository has Plan runs 12 (`in_progress`, created `2026-12-20T09:58:00Z`), 15 (`queued`, created `2026-12-20T10:00:00Z`) and 14 (`queued`, created `2026-12-20T10:00:40Z`)
- **THEN** the command exits 0 and has asked GitHub to cancel runs 12, 14 and 15
- **AND** `GITHUB_OUTPUT` holds `late=14 15`, and stdout says that runs 14 and 15 will run again after the Apply and does not say so of run 12

#### Scenario: No Plan run arrived after the Apply started
- **WHEN** a valid run is made as Apply run 17, which started at `2026-12-20T10:00:00Z`, and the repository's only unfinished Plan run is 12 (`in_progress`, created `2026-12-20T09:58:00Z`), or there is none
- **THEN** the command exits 0 and `GITHUB_OUTPUT` holds `late=` with no ID

#### Scenario: A late Plan run that had already finished is not handed on
- **WHEN** a valid run is made as Apply run 17, which started at `2026-12-20T10:00:00Z`, with Plan run 15 (`queued`, created `2026-12-20T10:00:40Z`), and GitHub answers its cancel with 409
- **THEN** the command exits 0 and `GITHUB_OUTPUT` holds `late=` with no ID
