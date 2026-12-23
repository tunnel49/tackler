## MODIFIED Requirements

### Requirement: Nothing outside the seal is accepted
`plan-id open <dir>` SHALL refuse the files when `<dir>` holds anything that is not part of the
seal, such as a file of another stage, a file of the stage other than its saved plan, dependency
lock and provider directory (and for stage `2-workloads` its record of the modules left out, spec
`plan-run`), or a symbolic link, naming what is outside it.

#### Scenario: A file outside the seal is refused
- **WHEN** a valid open is made after a file `2-project-factory/main.tf`, `0-org-setup/plan.tfplan` or `README.md` was added to the sealed plan
- **THEN** it is refused with a message that contains `not part of the sealed plan` and that file's path

#### Scenario: A symbolic link is refused
- **WHEN** a valid open is made after the saved plan `2-project-factory/plan.tfplan` was replaced by a symbolic link to a file with the same content
- **THEN** it is refused with a message that contains `not part of the sealed plan` and `2-project-factory/plan.tfplan`

### Requirement: A sealed plan is of one of the stages
`plan-id open` SHALL refuse a sealed plan whose record names a stage other than `0-org-setup`,
`2-project-factory` and `2-workloads`, as a malformed record, and SHALL tell Apply nothing.

#### Scenario: A sealed plan of stage 1 is refused
- **WHEN** a valid open is made of a sealed plan whose record names the stage `1-resman`, and again `3-nothing`
- **THEN** each time it is refused with a message that contains `malformed`, and `GITHUB_OUTPUT` holds no stage
