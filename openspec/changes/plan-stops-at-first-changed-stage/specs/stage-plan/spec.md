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
- **WHEN** the command is run with no arguments, with only `plan`, with a first argument other than `plan` and `plan-run`, with `plan` and more than one further argument, or with any argument starting with `-`
- **THEN** it exits 2 and prints a usage line `usage: stage plan <stage>` on stderr
- **AND** it calls neither `gcloud` nor `tofu` and writes nothing to `GITHUB_OUTPUT` or `GITHUB_STEP_SUMMARY`

## ADDED Requirements

### Requirement: OpenTofu gets no GitHub or Gandi credential
Every `tofu` call SHALL get `TF_VAR_token_repos`, `TF_VAR_token_labels`, `TF_VAR_token_planning`
and `TF_VAR_token_gandi` set to the placeholder `none`, whatever the environment held, and SHALL
NOT see any other variable whose name starts with `TF_VAR_token_` or `GANDI_`, nor `GITHUB_TOKEN`
or `GH_TOKEN`.

#### Scenario: The token placeholders are set
- **WHEN** a valid run is made
- **THEN** every `tofu` call's environment holds exactly one value for each of `TF_VAR_token_repos`, `TF_VAR_token_labels`, `TF_VAR_token_planning` and `TF_VAR_token_gandi`, and that value is `none`

#### Scenario: The environment can't replace a placeholder
- **WHEN** a valid run is made with `TF_VAR_token_repos=ghs_example`, `TF_VAR_token_gandi=example-gandi`, `TF_VAR_token_org=ghs_org`, `GITHUB_TOKEN=ghs_ambient`, `GH_TOKEN=gho_ambient` and `GANDI_PERSONAL_ACCESS_TOKEN=example-pat` set in its environment
- **THEN** every `tofu` call has `TF_VAR_token_repos` and `TF_VAR_token_gandi` equal to `none` and has none of `TF_VAR_token_org`, `GITHUB_TOKEN`, `GH_TOKEN` and `GANDI_PERSONAL_ACCESS_TOKEN`
- **AND** none of `ghs_example`, `example-gandi`, `ghs_org`, `ghs_ambient`, `gho_ambient` and `example-pat` appears in any `tofu` call's environment
