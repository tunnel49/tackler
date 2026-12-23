## MODIFIED Requirements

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
