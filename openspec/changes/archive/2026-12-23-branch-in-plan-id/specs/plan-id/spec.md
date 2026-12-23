## MODIFIED Requirements

### Requirement: A plan ID is read as people type it
A plan ID SHALL be the name of the branch the Plan run was of, a colon, the run's number, a colon,
and 16 hexadecimal digits. Spaces, tabs and line breaks around it and upper-case hexadecimal digits
SHALL be accepted as the same plan ID. The branch's name SHALL be read as it is written, case
included.

#### Scenario: A pasted plan ID with spaces and upper case is checked
- **WHEN** a valid check is made with the plan ID ` main:555:0123456789ABCDEF ` followed by a line break
- **THEN** the command exits 0 and `GITHUB_OUTPUT` holds `run=555`

#### Scenario: A pasted plan ID with spaces and upper case is opened
- **WHEN** a valid open is made with its plan ID's hexadecimal digits in upper case, with spaces before and after it
- **THEN** the command exits 0

### Requirement: Something that is not a plan ID is refused
A value that is not a plan ID SHALL be refused, by `check-run` and by `open`, with a message
that says what a plan ID looks like, before anything is requested or read. A plan ID in the
earlier form, with a dash in place of the colon, or without a branch, is not a plan ID.

#### Scenario: Not a plan ID
- **WHEN** a valid check is made with the plan ID `yes please`, `555`, `555:0123456789abcdef`, `:555:0123456789abcdef`, `main:555:0123`, `main:555:0123456789abcdeg`, `main:abc:0123456789abcdef`, `main:555:0123456789abcdef0`, `main:555-0123456789abcdef` or `a branch:555:0123456789abcdef`
- **THEN** it is refused with a message that contains `is not a plan ID` and `<branch>:<run number>:<16 hex digits>`
- **AND** no request is made to GitHub

#### Scenario: Not a plan ID when opening
- **WHEN** a valid open is made with the plan ID `yes please`
- **THEN** it is refused with a message that contains `is not a plan ID`
- **AND** nothing is placed under `tofu/`

#### Scenario: A plan ID can't add lines to the log
- **WHEN** a valid check is made with a plan ID made of `x`, a line break and `::warning::injected`
- **THEN** it is refused and stderr holds exactly one line, and no line of stdout or stderr starts with `::warning::`

### Requirement: Each way a Plan run is unacceptable is refused with its own message
`plan-id check-run` SHALL refuse a plan ID whose run is not found, is of another repository, is
not a run of the Plan workflow, was not started by a push or by hand, is of another branch than the plan ID names, has not
finished, has not succeeded, or planned other files than Apply's checkout holds, each with a message that names
the run and says which. Which branch it ran on SHALL NOT matter, as long as the plan ID names it.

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
- **WHEN** a valid check is made with the plan ID `feature:555:0123456789abcdef` and run 555 ran on branch `feature`, of a commit whose tree is the tree
- **THEN** the command exits 0 and `GITHUB_OUTPUT` holds `run=555`

#### Scenario: A branch's run planned other files than main has
- **WHEN** a valid check is made with the plan ID `feature:555:0123456789abcdef` and run 555 ran on branch `feature`, of a commit whose tree is `2222333344445555666677778888999900001111`
- **THEN** it is refused with a message that contains `main has other files than plan run 555 planned on branch feature`, `222233334444`, `bbbbccccdddd` and `merge the branch first, or apply the plan ID of main's own Setup · Plan run`

#### Scenario: The plan ID names another branch than the run's
- **WHEN** a valid check is made with the plan ID `feature:555:0123456789abcdef`, and again with `Main:555:0123456789abcdef`, while run 555 ran on branch `main`
- **THEN** each time it is refused with a message that contains `plan run 555 is of branch main, not ` and the branch the plan ID names

#### Scenario: The run was not started by a merge or by hand
- **WHEN** a valid check is made and run 555 was started by a `schedule`, a `pull_request`, a `workflow_run` or a `repository_dispatch` event
- **THEN** it is refused with a message that contains `run 555 was not started by a push or by hand` and the event's name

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
