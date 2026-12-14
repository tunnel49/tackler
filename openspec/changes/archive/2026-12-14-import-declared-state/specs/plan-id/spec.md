## MODIFIED Requirements

### Requirement: An opened plan tells Apply its stage, state generation and modules and is laid over the checkout
After the checks pass, `plan-id open <dir>` SHALL write `stage`, `state-generation`, `modules`,
`untaint` (the objects to untaint, spec `stage-untaint`, separated by spaces, empty when there
are none) and `imports` (the objects to import, spec `stage-import`, separated by spaces, empty
when there are none) to `GITHUB_OUTPUT` from the record, and SHALL place the stage's sealed files
in `tofu/<stage>/` of the current directory, with the provider binaries executable.

#### Scenario: Outputs of an opened plan
- **WHEN** a valid open is made
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=1-resman`, `state-generation=1700000000000002`, `modules=labels,repos`, `untaint=` and `imports=`

#### Scenario: The sealed files are laid over the checkout
- **WHEN** a valid open is made
- **THEN** `tofu/1-resman/plan.tfplan`, `tofu/1-resman/.terraform.lock.hcl` and every file under `tofu/1-resman/.terraform/` have exactly the content the sealed plan holds for them, and `tofu/1-resman/main.tf` is unchanged
- **AND** every provider binary under `tofu/1-resman/.terraform/providers/` is executable, and nothing else is created under `tofu/`

#### Scenario: A stage 2 plan's modules
- **WHEN** a valid open is made of a sealed plan whose stage was `2-workloads`, with changes only outside any module, and `tofu/2-workloads/` exists
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=2-workloads`, `state-generation=1700000000000003`, `modules=`, `untaint=` and `imports=`

#### Scenario: An opened plan's objects to untaint
- **WHEN** a valid open is made of a sealed plan whose stage was `2-workloads`, with no change but the objects to untaint `google_cloud_run_v2_service.tackler` and `module.labels.github_label.this["tackler/bug"]`, and `tofu/2-workloads/` exists
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=2-workloads`, `state-generation=1700000000000003`, `modules=`, `untaint=google_cloud_run_v2_service.tackler module.labels.github_label.this["tackler/bug"]` and `imports=`

#### Scenario: An opened plan's objects to import
- **WHEN** a valid open is made of a sealed plan whose stage was `2-workloads`, with no change but the objects to import `google_cloud_run_v2_service.tackler` and `module.unit["weave"].module.project["example"].google_project.this`, in a checkout whose `tofu/2-workloads/imports/` holds their descriptions as sealed
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=2-workloads`, `state-generation=1700000000000003`, `modules=`, `untaint=` and `imports=google_cloud_run_v2_service.tackler module.unit["weave"].module.project["example"].google_project.this`
