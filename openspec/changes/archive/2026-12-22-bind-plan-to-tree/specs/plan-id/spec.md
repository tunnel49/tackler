## MODIFIED Requirements

### Requirement: Check a plan ID with `plan-id check-run` and `plan-id open <dir>`
The command `plan-id` SHALL take exactly `check-run`, or `open` and one directory, and no flags.
`check-run` SHALL exit 0 only for an acceptable Plan run and `open` only for files that are
exactly what the plan ID names; every other outcome is refused. In the scenarios Apply's checkout
has the git tree `bbbbccccddddeeeeffff00001111222233334444` ("the tree"), and an
acceptable run planned a commit whose tree, as GitHub names it, is that one.

#### Scenario: An acceptable run is accepted
- **WHEN** a valid check is made
- **THEN** the command exits 0
- **AND** `GITHUB_OUTPUT` holds exactly the line `run=555`

#### Scenario: A sealed plan is opened
- **WHEN** a valid open is made
- **THEN** the command exits 0

#### Scenario: Wrong arguments to plan-id
- **WHEN** the command is run with no arguments, as `plan-id seal tofu`, `plan-id check-run run.json`, `plan-id open`, `plan-id open a b`, or with any argument starting with `-`
- **THEN** it exits 2 and prints a usage line `usage: plan-id check-run | plan-id open <dir>` on stderr
- **AND** it makes no request to GitHub, writes nothing to `GITHUB_OUTPUT` and creates nothing

#### Scenario: A setting is missing
- **WHEN** a valid check is made without the plan ID, or without the token, or a valid open is made without `GITHUB_OUTPUT`
- **THEN** it is refused with one message that names the missing setting (its name as in design.md)
- **AND** no request is made to GitHub

### Requirement: The Plan run is checked before anything is fetched
`plan-id check-run` SHALL read from GitHub only the plan ID's run of the repository, with the
job's GitHub token, and SHALL make no other request and use no other credential.
It SHALL run no program but `git`, to read the tree of Apply's checkout. It SHALL NOT print the token.

#### Scenario: Only the plan ID's run is read
- **WHEN** a valid check is made
- **THEN** the fake API received exactly one request, a read of run 555 of `tunnel49/tackler`, made with the token `ghs_example`
- **AND** no program is run but `git`

#### Scenario: The token is not shown
- **WHEN** a valid check is made, and when a check is refused because the run was not found
- **THEN** `ghs_example` appears nowhere in stdout, stderr or `GITHUB_OUTPUT`

### Requirement: Each way a Plan run is unacceptable is refused with its own message
`plan-id check-run` SHALL refuse a plan ID whose run is not found, is of another repository, is
not a run of the Plan workflow, is not on main, was not started by a push or by hand, has not
finished, has not succeeded, or planned other files than Apply's checkout holds, each with a message that names
the run and says which.

#### Scenario: A run started by hand is accepted
- **WHEN** a valid check is made and run 555 was started by hand instead of by a push
- **THEN** the command exits 0 and `GITHUB_OUTPUT` holds `run=555`

#### Scenario: The run is not found
- **WHEN** a valid check is made and GitHub has no run 555 in the repository
- **THEN** it is refused with a message that contains `plan run 555 not found in tunnel49/tackler`

#### Scenario: The run is of another repository
- **WHEN** a valid check is made and run 555 as GitHub returns it belongs to `tunnel49/other`
- **THEN** it is refused with a message that contains `run 555 is of tunnel49/other, not tunnel49/tackler`

#### Scenario: The run is not a Plan run
- **WHEN** a valid check is made and run 555 is a run of `.github/workflows/apply.yaml`
- **THEN** it is refused with a message that contains `run 555 is not a Plan run` and `.github/workflows/apply.yaml`

#### Scenario: The run did not plan main
- **WHEN** a valid check is made and run 555 ran on branch `feature`
- **THEN** it is refused with a message that contains `run 555 did not plan main` and `feature`

#### Scenario: The run was not started by a merge or by hand
- **WHEN** a valid check is made and run 555, on main, was started by a `schedule`, a `pull_request`, a `workflow_run` or a `repository_dispatch` event
- **THEN** it is refused with a message that contains `run 555 was not started by a merge to main or by hand` and the event's name

#### Scenario: The run has not finished
- **WHEN** a valid check is made and run 555 is queued or in progress
- **THEN** it is refused with a message that contains `run 555 has not finished`

#### Scenario: The run did not succeed
- **WHEN** a valid check is made and run 555 finished as `failure` or as `cancelled`
- **THEN** it is refused with a message that contains `run 555 did not succeed` and the conclusion

#### Scenario: Another commit with the same files is accepted
- **WHEN** a valid check is made and run 555 planned commit `1111222233334444555566667777888899990000`, whose tree is the tree
- **THEN** the command exits 0 and `GITHUB_OUTPUT` holds `run=555`

#### Scenario: Main has moved since the plan
- **WHEN** a valid check is made and run 555 planned a commit whose tree is `2222333344445555666677778888999900001111`
- **THEN** it is refused with a message that contains `main has other files than plan run 555 planned`, `222233334444`, `bbbbccccdddd` and `run Setup · Plan again`

#### Scenario: GitHub can't be read
- **WHEN** a valid check is made and the fake API answers the read of run 555 with status 500, with a body that is not a run, or with a run that names no tree for its commit
- **THEN** it is refused with a message that contains `can't read plan run 555`

#### Scenario: Apply's own files can't be read
- **WHEN** a valid check is made, and again a valid open, but `git` fails with `fatal: not a git repository`
- **THEN** each time it is refused with a message that contains `fatal: not a git repository`

### Requirement: A refused plan tells Apply nothing
When `plan-id` refuses, it SHALL write nothing to `GITHUB_OUTPUT`, place no file under `tofu/`,
and its message SHALL NOT contain the stage, state generation or modules of the record.

#### Scenario: A refused open reports and places nothing
- **WHEN** a valid open is made after the saved plan was changed, and `GITHUB_OUTPUT` already holds text
- **THEN** it is refused, `GITHUB_OUTPUT` holds only that text, nothing exists under `tofu/2-project-factory/` but `main.tf`
- **AND** neither stdout nor stderr contains `1700000000000002` or `labels`

#### Scenario: A refused check reports nothing
- **WHEN** a valid check is refused because main has other files, and `GITHUB_OUTPUT` already holds text
- **THEN** `GITHUB_OUTPUT` holds only that text

### Requirement: The record must belong to the plan ID's run and Apply's files
`plan-id open <dir>` SHALL refuse files whose record names another run than the plan ID's, or
other files than Apply's checkout holds, even when the files hash to the plan ID's hash.

#### Scenario: The files of another run
- **WHEN** a valid open is made with its plan ID's run number `555` replaced by `556`
- **THEN** it is refused with a message that contains `sealed plan is of run 555, not 556`

#### Scenario: Apply runs at another commit
- **WHEN** a valid open is made, but Apply's checkout is another commit's, with the tree `2222333344445555666677778888999900001111`
- **THEN** it is refused with a message that contains `planned from files bbbbccccdddd`, `main now has 222233334444` and `run Setup · Plan again`

## RENAMED Requirements

- FROM: `### Requirement: The record must belong to the plan ID's run and Apply's commit`
- TO: `### Requirement: The record must belong to the plan ID's run and Apply's files`
