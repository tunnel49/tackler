## MODIFIED Requirements

### Requirement: Each way a Plan run is unacceptable is refused with its own message
`plan-id check-run` SHALL refuse a plan ID whose run is not found, is of another repository, is
not a run of the Plan workflow, was not started by a push, by the merge queue or by hand, is of another branch than the plan ID names, has not
finished, has not succeeded, or planned other files than Apply's checkout holds, each with a message that names
the run and says which. Which branch it ran on SHALL NOT matter, as long as the plan ID names it.

#### Scenario: A run started by hand is accepted
- **WHEN** a valid check is made and run 555 was started by hand instead of by a push
- **THEN** the command exits 0 and `GITHUB_OUTPUT` holds `run=555`

#### Scenario: A run of the merge queue is accepted
- **WHEN** a valid check is made with the plan ID `gh-readonly-queue/main/pr-7-0123abcd:555:0123456789abcdef`, and run 555 was started by a `merge_group` event on the branch `gh-readonly-queue/main/pr-7-0123abcd`, of a commit whose tree is the tree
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
- **THEN** it is refused with a message that contains `main has other files than plan run 555 planned on branch feature`, `222233334444`, `bbbbccccdddd` and `merge the branch first, or start Setup · Plan on main and apply its plan ID`

#### Scenario: The plan ID names another branch than the run's
- **WHEN** a valid check is made with the plan ID `feature:555:0123456789abcdef`, and again with `Main:555:0123456789abcdef`, while run 555 ran on branch `main`
- **THEN** each time it is refused with a message that contains `plan run 555 is of branch main, not ` and the branch the plan ID names

#### Scenario: The run was not started by a merge or by hand
- **WHEN** a valid check is made and run 555 was started by a `schedule`, a `pull_request`, a `workflow_run` or a `repository_dispatch` event
- **THEN** it is refused with a message that contains `run 555 was not started by a push, the merge queue or by hand` and the event's name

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
