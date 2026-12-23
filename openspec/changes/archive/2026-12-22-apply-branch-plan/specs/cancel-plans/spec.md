## MODIFIED Requirements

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
