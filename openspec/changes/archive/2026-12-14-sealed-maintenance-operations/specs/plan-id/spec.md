## MODIFIED Requirements

### Requirement: An opened plan tells Apply its stage, state generation and modules and is laid over the checkout
After the checks pass, `plan-id open <dir>` SHALL write `stage`, `state-generation`, `modules`
and `operations` (the record's operations joined by `; `, empty when it has none) to
`GITHUB_OUTPUT` from the record, and SHALL place the stage's sealed files in
`tofu/<stage>/` of the current directory, with the provider binaries executable.

#### Scenario: Outputs of an opened plan
- **WHEN** a valid open is made
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=1-resman`, `state-generation=1700000000000002`, `modules=labels,repos` and `operations=`

#### Scenario: The sealed files are laid over the checkout
- **WHEN** a valid open is made
- **THEN** `tofu/1-resman/plan.tfplan`, `tofu/1-resman/.terraform.lock.hcl` and every file under `tofu/1-resman/.terraform/` have exactly the content the sealed plan holds for them, and `tofu/1-resman/main.tf` is unchanged
- **AND** every provider binary under `tofu/1-resman/.terraform/providers/` is executable, and nothing else is created under `tofu/`

#### Scenario: A stage 2 plan's modules
- **WHEN** a valid open is made of a sealed plan whose stage was `2-workloads`, with changes only outside any module, and `tofu/2-workloads/` exists
- **THEN** `GITHUB_OUTPUT` holds exactly the lines `stage=2-workloads`, `state-generation=1700000000000003`, `modules=` and `operations=`

#### Scenario: The operations of an opened plan
- **WHEN** a valid open is made of a sealed plan whose run had `OPERATIONS_STAGE=1-resman` and `OPERATIONS=untaint google_folder.units` and `forget google_folder.old` on two lines
- **THEN** `GITHUB_OUTPUT` holds the line `operations=untaint google_folder.units; forget google_folder.old`

## ADDED Requirements

### Requirement: A record with a malformed operation is refused
`plan-id open` SHALL refuse a record whose operations are not a list of strings, each one
operation as `stage plan-run` reads them (spec `plan-run`), with no address in two of them, as a
malformed record.

#### Scenario: A malformed operation in the record
- **WHEN** a valid open is made of a sealed plan whose record's operations were replaced with `["untaint -lock=false"]`, and again with `["forget google_folder.a", "import google_folder.a folders/1"]`, and the plan ID recomputed for the changed files
- **THEN** each time it is refused with a message that contains `the record of the sealed plan is malformed`
