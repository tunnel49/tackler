## MODIFIED Requirements

### Requirement: Kept objects are named from inputs, never anew
Every object of stage 0 that `00-kept-from-main` keeps SHALL take its name or ID from the stage's
inputs or configuration, as main names it. The stage SHALL generate no random name but the logs
project's ID, the state keys' kept names and FAST's three state buckets' names, each made once
and kept in its state.

#### Scenario: Keys, ring, bucket and project come from the inputs
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the key ring, the state keys the inputs name and the four App keys have the names the inputs give, each key labelled `tackler-role=state-<stage directory>` or `tackler-role=app-<role>`
- **AND** the bucket has the name the inputs give, with label `tackler-role=state`, and every planned object outside the organization baseline (spec `organization-baseline`) and the folder `units` is in the seed project the inputs name

#### Scenario: Accounts, pool, provider and secrets have main's names
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the accounts are `tackler-<bootstrap|resman|project-factory|workloads>-<ro|rw>`, the pool `github`, the provider `tackler`, the secrets `gandi-read` and `gandi-write`, and the custom roles `tacklerKeyImporter`, `tacklerImportJobs` and `tacklerKeyLister`

#### Scenario: The baseline's objects have main's names
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** the folder is `foundation`, the logs project's display name `t49-prod-audit-logs-0` (FAST's), the log bucket and the organization sink `audit-logs`, and the dataset `billing_export`

#### Scenario: The logs project's ID is the only random name
- **WHEN** stage 0 is applied with stand-in providers and the test inputs
- **THEN** besides one kept name per stage's state key and one per FAST state bucket, the logs project's ID is the only name or ID stage 0 generated, and it matches `^t49-[a-z0-9]{6}$`
- **AND** every state key has the name the inputs give

#### Scenario: A key name that is not opaque is refused
- **WHEN** stage 0 is planned with the test inputs but the state key name of `1-resman` set to `resman-state`
- **THEN** the plan fails naming that input, and nothing is planned

#### Scenario: Objects are marked as stage 0's
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned object that takes labels carries `managed-by=tackler` and `tackler-stage=0-org-setup`, and none carries `tackler-root`

### Requirement: A state key the inputs don't name gets a kept random name
Stage 0 SHALL keep in its state one name for each stage's state key, `t49-` and six lowercase
letters or digits, made once. A state key the inputs don't name (a stage added after the
bootstrap run, whose key isn't on the key ring yet) SHALL take that name; a key the inputs name
keeps the inputs' name. `state_keys` SHALL name stage 0's own key and no stage that doesn't exist.

#### Scenario: A state key the inputs don't name is named anew
- **WHEN** stage 0 is applied with stand-in providers and the test inputs but no state key name for `2-workloads`, then planned again the same way
- **THEN** the state key of `2-workloads` is named `t49-` and six lowercase letters or digits, labelled `tackler-role=state-2-workloads`
- **AND** a second plan keeps that name

#### Scenario: Stage 0's own key must be named
- **WHEN** stage 0 is planned with the test inputs but no state key name for `0-org-setup`, and again with a name for a stage `3-nothing` that doesn't exist
- **THEN** the plan fails naming `state_keys`, and nothing is planned

### Requirement: Stage 0 holds the seed project and gives it FAST's display name
Stage 0 SHALL hold the seed project the inputs name, with the display name the configuration
gives (`t49-prod-iac-core-0`, FAST's) and exactly the labels `managed-by=tackler`,
`tackler-stage=0-org-setup`, `tackler-role=seed`, `integrity-tier=control` and
`data-class=internal`. A plan SHALL never move the seed project or change its billing.

#### Scenario: The seed project is planned with FAST's display name
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration
- **THEN** one project with ID `t49-seedaa` and display name `t49-prod-iac-core-0` is planned
- **AND** it carries exactly the labels `managed-by=tackler`, `tackler-stage=0-org-setup`, `tackler-role=seed`, `integrity-tier=control` and `data-class=internal`

#### Scenario: The seed project stays where it is
- **WHEN** stage 0 is planned with the test inputs against a state holding only the seed project, as an import records it: in folder `123456789012`, linked to billing account `AAAAAA-BBBBBB-DDDDDD`, with display name `t49-seed` and the configured labels
- **THEN** the plan updates the seed project in place, changing only its display name, and destroys nothing

### Requirement: A stage reads only its inputs and what stage 0 hands on while it is planned
No stage's code SHALL read Google Cloud, GitHub or Gandi while it is planned. What a stage needs
to know about existing objects SHALL come from its inputs or from values stage 0 hands on in
`iac-outputs`.

#### Scenario: Stage 0 has no data source
- **WHEN** the code under `tofu/0-org-setup/` is read
- **THEN** it declares no data source of the Google, GitHub or Gandi providers

#### Scenario: Stage 2 reads only what stage 0 hands on
- **WHEN** the code under `tofu/2-project-factory/` is read, its modules included
- **THEN** its only data source of the Google, GitHub or Gandi providers or of Tackler's own provider reads the object `tfvars/0-org-setup.auto.tfvars.json` of the bucket its input `outputs_bucket` names

#### Scenario: The seed project's number comes from an input
- **WHEN** stage 0 is planned with the test inputs, whose seed project number is `123456789012`
- **THEN** every planned grant to the `plan` environment or to approved runs names the identity pool under `projects/123456789012/`

#### Scenario: A missing input stops the plan
- **WHEN** stage 0 is planned with the test inputs but without the seed project number
- **THEN** the plan fails naming the missing input, and nothing is planned
