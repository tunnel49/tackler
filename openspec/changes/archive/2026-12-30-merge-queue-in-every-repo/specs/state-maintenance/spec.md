## MODIFIED Requirements

### Requirement: A maintenance pull request passes without the build and acceptance tests
On the maintenance track ci's job `ci` SHALL still run and report, and SHALL skip the heavy
steps; on the normal track it SHALL run them, and SHALL fail when there are no tests to run.
It SHALL run for every pull request, in the merge queue and for every push to `main`. The commits the track is decided from
SHALL reach the decision only through the environment.

#### Scenario: ci runs for every pull request and on main
- **WHEN** `.github/workflows/ci.yaml` is read as text
- **THEN** it runs on every pull request, in the merge queue and on a push to `main`, with no path filter, and its job `ci` has no condition

#### Scenario: The heavy steps run only on the normal track
- **WHEN** `.github/workflows/ci.yaml` is read as text
- **THEN** the track is decided by a step before the unit tests, the behaviour tests, the OpenSpec validation and actionlint
- **AND** each of those four steps runs only when the decision is not the maintenance track, and the decision's own step has no condition

#### Scenario: ci fails when it finds no tests
- **WHEN** ci's unit test step runs in a checkout with no Go package, and its behaviour test step in one with no `tests/`
- **THEN** each step fails

#### Scenario: The commits reach the decision only through the environment
- **WHEN** `.github/workflows/ci.yaml` is read as text
- **THEN** the step that decides the track takes the base and head commits from its `env:`, and its `run:` holds no `${{`

#### Scenario: A valid maintenance pull request passes without the heavy steps
- **WHEN** the track decision runs for a maintenance pull request that adds a dated `moved` block to `tofu/2-github/maintenance.tf`
- **THEN** it succeeds and hands on that the track is maintenance, and runs no `go`, `npx` or `actionlint`

#### Scenario: The normal track is handed on
- **WHEN** the track decision runs for a pull request that also changes `go.mod`
- **THEN** it succeeds and hands on that the track is normal
