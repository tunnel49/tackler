## ADDED Requirements

### Requirement: Only main's Plan runs touch the issue
The issue describes `main`. On any other ref (`GITHUB_REF`), `manual-issue` SHALL make no request to
GitHub and SHALL say on stdout that the issue is left as it is. A valid run has
`GITHUB_REF=refs/heads/main`.

#### Scenario: A branch's run leaves the issue alone
- **WHEN** a valid run is made with `GITHUB_REF=refs/heads/feature`, with `manual-steps.json` listing `planning` and again holding `[]`, and the issue exists
- **THEN** each time the command exits 0, makes no request, and stdout says the issue is left as it is

## MODIFIED Requirements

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
