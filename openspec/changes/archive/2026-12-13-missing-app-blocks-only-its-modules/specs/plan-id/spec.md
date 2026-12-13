## MODIFIED Requirements

### Requirement: Nothing outside the seal is accepted
`plan-id open <dir>` SHALL refuse the files when `<dir>` holds anything that is not part of the
seal, such as a file of another stage, a file of the stage other than its saved plan, dependency
lock and provider directory (and for stage `2-workloads` its record of the modules left out, spec
`plan-run`), or a symbolic link, naming what is outside it.

#### Scenario: A file outside the seal is refused
- **WHEN** a valid open is made after a file `1-resman/main.tf`, `0-bootstrap/plan.tfplan` or `README.md` was added to the sealed plan
- **THEN** it is refused with a message that contains `not part of the sealed plan` and that file's path

#### Scenario: A symbolic link is refused
- **WHEN** a valid open is made after the saved plan `1-resman/plan.tfplan` was replaced by a symbolic link to a file with the same content
- **THEN** it is refused with a message that contains `not part of the sealed plan` and `1-resman/plan.tfplan`
