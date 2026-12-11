# stage-plan Specification

## Purpose

Plan one stage of Tackler's OpenTofu code against that stage's state only, as the stage's
read-only identity, and report the result to the job and the run page.

## Requirements

### Requirement: A stage is planned as its read-only identity
`stage plan <stage>` SHALL run OpenTofu for the stage with an access token for that stage's `-ro`
service account (`tackler-<name>-ro@<seed project>.iam.gserviceaccount.com`, names `bootstrap`,
`resman`, `workloads` for `0-bootstrap`, `1-resman`, `2-workloads`) and no other Google credential,
and SHALL keep the token out of the log.

#### Scenario: OpenTofu runs with the stage's read-only token
- **WHEN** `stage plan 2-workloads` runs
- **THEN** it asks gcloud for an access token impersonating `tackler-workloads-ro@<seed project>.iam.gserviceaccount.com`
- **AND** every OpenTofu call runs in `tofu/2-workloads` with that token as `GOOGLE_OAUTH_ACCESS_TOKEN`

#### Scenario: The token is masked
- **WHEN** the command runs in GitHub Actions (`GITHUB_ACTIONS` is set)
- **THEN** it prints `::add-mask::<token>` before any OpenTofu call

#### Scenario: The identity can't be used
- **WHEN** impersonating the `-ro` account fails or returns no token
- **THEN** the command exits 1 with an error annotation naming the account
- **AND** OpenTofu is not run

### Requirement: A plan compares the code with the state only
The command SHALL plan with refresh off and without taking the state lock, and SHALL offer no
setting or mode that makes a plan read the objects under management.

#### Scenario: Refresh is off and no lock is taken
- **WHEN** `stage plan 1-resman` runs
- **THEN** OpenTofu is called as `plan` with `-refresh=false` and `-lock=false`, saving `plan.tfplan`

#### Scenario: A refresh setting is ignored
- **WHEN** the environment holds `REFRESH=full` (or `REFRESH=only`)
- **THEN** the plan call is the same as without it

#### Scenario: Only plan is offered
- **WHEN** the command is called with mode `drift` (or any mode other than `plan`)
- **THEN** it prints its usage, exits 2, and calls neither gcloud nor OpenTofu

### Requirement: State and plan are encrypted with the stage's own key
The command SHALL find the stage's state key by the label `tackler-role=state-<stage>` in the key
ring and pass OpenTofu an encryption configuration (`TF_ENCRYPTION`: AES-GCM, key provider
`gcp_kms`) that uses that key for both state and plan.

#### Scenario: The key is found by label
- **WHEN** exactly one key in the ring carries `tackler-role=state-2-workloads`
- **THEN** every OpenTofu call's `TF_ENCRYPTION` names that key for state and for plan

#### Scenario: No key or more than one
- **WHEN** zero or two keys carry the stage's label
- **THEN** the command exits 1, says how many it found, and OpenTofu is not run

### Requirement: The plan's result is reported to the job and the run page
The command SHALL write `changes`, `generation` and `modules` to the job outputs (`GITHUB_OUTPUT`)
and the plan's text to the run page (`GITHUB_STEP_SUMMARY`), under a heading that names the stage.

#### Scenario: A plan with changes
- **WHEN** OpenTofu's plan exits 2 (changes) in resources of module `unit["weave"]`
- **THEN** the outputs are `changes=true`, `generation=<the state generation>` and `modules=["unit"]`
- **AND** the run page shows a heading "Stage 2-workloads" and the plan text
- **AND** `plan.tfplan` is kept in the stage directory

#### Scenario: A plan without changes
- **WHEN** OpenTofu's plan exits 0 (no changes)
- **THEN** the outputs are `changes=false` and `modules=[]`, and the run page says "No changes."
- **AND** no `plan.tfplan` is left in the stage directory

#### Scenario: Modules are listed once, top level only, sorted
- **WHEN** the plan changes resources in `module.labels`, `module.unit["a"]`, `module.unit["b"].module.x` and a resource outside any module, and only reads a resource in `module.dns`
- **THEN** `modules` is `["labels","unit"]`

#### Scenario: Plan text too long for the run page
- **WHEN** the plan text is longer than 300,000 characters
- **THEN** the run page shows the first 300,000 characters and says the text was cut

#### Scenario: OpenTofu fails
- **WHEN** init or plan exits with any code other than 0 (or 2 for plan)
- **THEN** the command exits 1 with an annotation titled "<stage>: init failed" or "<stage>: plan failed"
- **AND** it writes no outputs

### Requirement: The plan records which state it was made against
The command SHALL read the generation of the stage's state object
(`gs://<bucket>/<stage>/default.tfstate`) as the stage's `-ro` identity and report it, so Apply
can refuse when the state has moved.

#### Scenario: A state exists
- **WHEN** the state object is at generation 41
- **THEN** the output is `generation=41`
- **AND** gcloud read it with the stage's `-ro` token

#### Scenario: No state yet
- **WHEN** the state object does not exist (the stage's first plan)
- **THEN** the output is `generation=none`

#### Scenario: The state can't be read
- **WHEN** reading the generation fails for any other reason
- **THEN** the command exits 1 with an annotation saying it can't read the state, and does not plan

### Requirement: Settings are checked before anything runs
The command SHALL stop before calling gcloud or OpenTofu when its arguments or settings
(`STATE_BUCKET`, `KEYRING`, `SEED_PROJECT`) are wrong.

#### Scenario: A setting is missing
- **WHEN** `KEYRING` (or `STATE_BUCKET`, or `SEED_PROJECT`) is empty
- **THEN** the command exits 1 naming the setting, and nothing else was called

#### Scenario: The key ring is not a key ring path
- **WHEN** `KEYRING` is not `projects/<p>/locations/<l>/keyRings/<r>`
- **THEN** the command exits 1 saying so, and nothing else was called

#### Scenario: Unknown stage
- **WHEN** the stage is not one of `0-bootstrap`, `1-resman`, `2-workloads`
- **THEN** the command exits 1 naming it, and nothing else was called

#### Scenario: Wrong number of arguments
- **WHEN** the command gets one argument
- **THEN** it prints its usage and exits 2
