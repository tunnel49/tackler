## MODIFIED Requirements

### Requirement: Nothing outside the seal is accepted
`plan-id open <dir>` SHALL refuse the files when `<dir>` holds anything that is not part of the
seal, such as a file of another stage, a file of the stage other than its saved plan, dependency
lock and provider directory (and for stage `2-github` its record of the modules left out, spec
`plan-run`), or a symbolic link, naming what is outside it.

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
in `tofu/<stage>/` of the current directory, with the provider binaries executable.

#### Scenario: Outputs of an opened plan
- **WHEN** a valid open is made
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=2-project-factory`, `state-generation=1700000000000002`, `modules=labels,repos`, `untaint=` and `imports=`

#### Scenario: The sealed files are laid over the checkout
- **WHEN** a valid open is made
- **THEN** `tofu/2-project-factory/plan.tfplan`, `tofu/2-project-factory/.terraform.lock.hcl` and every file under `tofu/2-project-factory/.terraform/` have exactly the content the sealed plan holds for them, and `tofu/2-project-factory/main.tf` is unchanged
- **AND** every provider binary under `tofu/2-project-factory/.terraform/providers/` is executable, and nothing else is created under `tofu/`

#### Scenario: A stage 2 plan's modules
- **WHEN** a valid open is made of a sealed plan whose stage was `2-github`, with changes only outside any module, and `tofu/2-github/` exists
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=2-github`, `state-generation=1700000000000003`, `modules=`, `untaint=` and `imports=`

#### Scenario: An opened plan's objects to untaint
- **WHEN** a valid open is made of a sealed plan whose stage was `2-github`, with no change but the objects to untaint `google_cloud_run_v2_service.tackler` and `module.labels.github_label.this["tackler/bug"]`, and `tofu/2-github/` exists
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=2-github`, `state-generation=1700000000000003`, `modules=`, `untaint=google_cloud_run_v2_service.tackler module.labels.github_label.this["tackler/bug"]` and `imports=`

#### Scenario: An opened plan's objects to import
- **WHEN** a valid open is made of a sealed plan whose stage was `2-github`, with no change but the objects to import `google_cloud_run_v2_service.tackler` and `module.unit["weave"].module.project["example"].google_project.this`, in a checkout whose `tofu/2-github/imports/` holds their descriptions as sealed
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=2-github`, `state-generation=1700000000000003`, `modules=`, `untaint=` and `imports=google_cloud_run_v2_service.tackler module.unit["weave"].module.project["example"].google_project.this`

### Requirement: A sealed plan is of one of the stages
`plan-id open` SHALL refuse a sealed plan whose record names a stage other than `0-org-setup`,
`2-project-factory` and `2-github`, as a malformed record, and SHALL tell Apply nothing.

#### Scenario: A sealed plan of stage 1 is refused
- **WHEN** a valid open is made of a sealed plan whose record names the stage `1-resman`, and again `3-nothing`
- **THEN** each time it is refused with a message that contains `malformed`, and `GITHUB_OUTPUT` holds no stage
