## MODIFIED Requirements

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
