# Spec Delta

## MODIFIED Requirements

### Requirement: Plan one stage with `stage plan <stage>`
The command `stage plan <stage>` SHALL plan the stage directory `tofu/<stage>/` of the current
directory against that stage's state and exit 0 when a plan was made, with or without changes. It
SHALL take exactly the two arguments `plan` and a stage, and no flags.

#### Scenario: A stage with changes is planned
- **WHEN** a valid run is made and `tofu plan` exits 2 (changes)
- **THEN** the command exits 0
- **AND** `tofu/1-resman/plan.tfplan` exists afterwards

#### Scenario: A stage without changes is planned
- **WHEN** a valid run is made and `tofu plan` exits 0 (no changes), having written `plan.tfplan`
- **THEN** the command exits 0
- **AND** `tofu/1-resman/plan.tfplan` does not exist afterwards

#### Scenario: Wrong arguments
- **WHEN** the command is run with no arguments, with only `plan`, with a first argument other than `plan`, `plan-run` and `apply`, with `plan` and more than one further argument, or with any argument starting with `-`
- **THEN** it exits 2 and prints a usage line `usage: stage plan <stage>` on stderr
- **AND** it calls neither `gcloud` nor `tofu` and writes nothing to `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY`

