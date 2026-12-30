# plan-id Specification

## Purpose

Apply's checks of a plan ID: that it names an acceptable Plan run, checked before Apply uses any
credential or fetches anything, and that the files fetched from that run are exactly what the ID
names, before Apply learns anything from them or lays them over its checkout.

Conventions used in the scenarios below. "The tree" is
`bbbbccccddddeeeeffff00001111222233334444`, the git tree of Apply's checkout; "the repository" is
`tunnel49/tackler`. The plan ID, the repository, the GitHub API's address and the job's GitHub
token are given to `plan-id` as design.md (Decision 6) says; the GitHub API is a
fake that serves the runs a scenario describes and records every request, and the token is
`ghs_example`. "An acceptable run" is run 555 of the repository: a run of the workflow
`.github/workflows/plan.yaml` ("Setup · Plan"), on branch `main`, started by a push, finished and
successful, of a commit whose tree GitHub names as the tree. "A valid check" is `plan-id check-run` with the plan ID
`main:555:0123456789abcdef`, the repository, the fake API and the token, while GitHub holds
an acceptable run 555. "A sealed plan" is a copy of the directory `sealed-plan/` that a valid
`stage plan-run` (spec `plan-run`) with run number 555 in a checkout with the tree left when stage `2-project-factory`
had changes in modules `labels` and `repos` at state generation `1700000000000002`, and "its
plan ID" is the plan ID that run's page shows. "A valid open" is `plan-id open fetched`, started
in a directory that holds `tofu/2-project-factory/` (with only a `main.tf`) and, in `fetched/`, a sealed
plan, given its plan ID, in a checkout with the tree. "Refused" means: exit code 1, one line on stderr that
starts with `::error::` and names the cause, nothing written to `GITHUB_OUTPUT`, and nothing
created or changed under `tofu/`. No scenario runs `gcloud` or `tofu`: `plan-id` runs no program but `git`, to read the tree.

## Requirements

### Requirement: Check a plan ID with `plan-id check-run` and `plan-id open <dir>`
The command `plan-id` SHALL take exactly `check-run`, or `open` and one directory, and no flags.
`check-run` SHALL exit 0 only for an acceptable Plan run and `open` only for files that are
exactly what the plan ID names; every other outcome is refused.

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

### Requirement: The fetched files are opened only if they are exactly what the plan ID names
`plan-id open <dir>` SHALL accept the files in `<dir>` only when they hash to the plan ID, so a
changed, added or removed sealed file, or a plan ID with another hash, is refused with a message
that says the files don't match the plan ID.

#### Scenario: A changed sealed file is refused
- **WHEN** a valid open is made after one of the sealed plan's files (the saved plan or the record) was changed by one byte
- **THEN** it is refused with a message that contains `don't match plan ID`

#### Scenario: A removed sealed file is refused
- **WHEN** a valid open is made after the sealed plan's saved plan was removed
- **THEN** it is refused with a message that contains `don't match plan ID`

#### Scenario: An added file is refused
- **WHEN** a valid open is made after a provider binary under `2-project-factory/.terraform/providers/`, or a dependency lock `2-project-factory/.terraform.lock.hcl`, was added to the sealed plan
- **THEN** it is refused with a message that contains `not part of the sealed plan` and that file's path

#### Scenario: Another hash is refused
- **WHEN** a valid open is made with its plan ID's last hexadecimal digit changed
- **THEN** it is refused with a message that contains `don't match plan ID`

#### Scenario: An empty or missing directory is refused
- **WHEN** a valid open is made with `fetched/` empty, or missing
- **THEN** it is refused with a message that names `fetched`

### Requirement: Nothing outside the seal is accepted
`plan-id open <dir>` SHALL refuse the files when `<dir>` holds anything that is not part of the
seal, such as a file of another stage, a file of the stage other than its saved plan (and for
stage `2-github` its record of the modules left out, spec `plan-run`), or a symbolic link, naming what is outside it.

#### Scenario: A file outside the seal is refused
- **WHEN** a valid open is made after a file `2-project-factory/main.tf`, `0-org-setup/plan.tfplan` or `README.md` was added to the sealed plan
- **THEN** it is refused with a message that contains `not part of the sealed plan` and that file's path

#### Scenario: A symbolic link is refused
- **WHEN** a valid open is made after the saved plan `2-project-factory/plan.tfplan` was replaced by a symbolic link to a file with the same content
- **THEN** it is refused with a message that contains `not part of the sealed plan` and `2-project-factory/plan.tfplan`

### Requirement: The record must belong to the plan ID's run and Apply's files
`plan-id open <dir>` SHALL refuse files whose record names another run than the plan ID's, or
other files than Apply's checkout holds, even when the files hash to the plan ID's hash.

#### Scenario: The files of another run
- **WHEN** a valid open is made with its plan ID's run number `555` replaced by `556`
- **THEN** it is refused with a message that contains `sealed plan is of run 555, not 556`

#### Scenario: Apply runs at another commit
- **WHEN** a valid open is made, but Apply's checkout is another commit's, with the tree `2222333344445555666677778888999900001111`
- **THEN** it is refused with a message that contains `planned from files bbbbccccdddd`, `main now has 222233334444` and `run Setup · Plan again`

### Requirement: An opened plan tells Apply its stage, state generation and modules and is laid over the checkout
After the checks pass, `plan-id open <dir>` SHALL write `stage`, `state-generation`, `modules`,
`untaint` (the objects to untaint, spec `stage-untaint`, separated by spaces, empty when there
are none) and `imports` (the objects to import, spec `stage-import`, separated by spaces, empty
when there are none) to `GITHUB_OUTPUT` from the record, and SHALL place the stage's sealed files
in `tofu/<stage>/` of the current directory.

#### Scenario: Outputs of an opened plan
- **WHEN** a valid open is made
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=2-project-factory`, `state-generation=1700000000000002`, `modules=labels,repos`, `untaint=` and `imports=`

#### Scenario: The sealed files are laid over the checkout
- **WHEN** a valid open is made
- **THEN** `tofu/2-project-factory/plan.tfplan` has exactly the content the sealed plan holds for it, and `tofu/2-project-factory/main.tf` is unchanged
- **AND** nothing else is created under `tofu/`

#### Scenario: A stage 2 plan's modules
- **WHEN** a valid open is made of a sealed plan whose stage was `2-github`, with changes only outside any module, and `tofu/2-github/` exists
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=2-github`, `state-generation=1700000000000003`, `modules=`, `untaint=` and `imports=`

#### Scenario: An opened plan's objects to untaint
- **WHEN** a valid open is made of a sealed plan whose stage was `2-github`, with no change but the objects to untaint `google_cloud_run_v2_service.tackler` and `module.labels.github_label.this["tackler/bug"]`, and `tofu/2-github/` exists
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=2-github`, `state-generation=1700000000000003`, `modules=`, `untaint=google_cloud_run_v2_service.tackler module.labels.github_label.this["tackler/bug"]` and `imports=`

#### Scenario: An opened plan's objects to import
- **WHEN** a valid open is made of a sealed plan whose stage was `2-github`, with no change but the objects to import `google_cloud_run_v2_service.tackler` and `module.unit["weave"].module.project["example"].google_project.this`, in a checkout whose `tofu/2-github/imports/` holds their descriptions as sealed
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=2-github`, `state-generation=1700000000000003`, `modules=`, `untaint=` and `imports=google_cloud_run_v2_service.tackler module.unit["weave"].module.project["example"].google_project.this`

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

### Requirement: A sealed plan is of one of the stages
`plan-id open` SHALL refuse a sealed plan whose record names a stage other than `0-org-setup`,
`2-project-factory`, `2-github` and `3-weave`, as a malformed record, and SHALL tell Apply nothing.

#### Scenario: A sealed plan of stage 1 is refused
- **WHEN** a valid open is made of a sealed plan whose record names the stage `1-resman`, and again `3-nothing`
- **THEN** each time it is refused with a message that contains `malformed`, and `GITHUB_OUTPUT` holds no stage
