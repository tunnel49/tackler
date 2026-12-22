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
- **THEN** main's accounts still made are `tackler-workloads-ro` and `tackler-workloads-rw`, the pool `github`, the provider `tackler`, the secrets `gandi-read` and `gandi-write`, and the custom roles `tacklerKeyImporter`, `tacklerImportJobs` and `tacklerKeyLister`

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

## REMOVED Requirements

### Requirement: Stage 0 hands on the `units` folder's and the unit folders' IDs
**Reason**: Nothing reads `outputs/0-bootstrap.json` in the old state bucket any more.
**Migration**: The same values are in `iac-outputs`.

### Requirement: Stage 0 hands on the same values in iac-outputs
**Reason**: It is the only place now.
**Migration**: "Stage 0 hands on the folders' IDs in iac-outputs".

## ADDED Requirements

### Requirement: Stage 0 hands on the folders' IDs in iac-outputs
When applied, stage 0 SHALL write the ID of the folder `units` it makes and the IDs of the unit
folders it makes to FAST's bucket `iac-outputs`, as the JSON object
`tfvars/0-org-setup.auto.tfvars.json`: the `units` folder's numeric ID under `units_folder`,
each unit folder's numeric ID under `units` by the unit's name. It SHALL hand on nothing else
and nothing secret.

#### Scenario: The handed-on values are written to iac-outputs
- **WHEN** stage 0 is planned with the test inputs, the repository's `config/gcp/project-factory/`, a stand-in `units` folder whose ID is `111111111111` and a stand-in unit folder `weave` whose ID is `222222222222`
- **THEN** one object `tfvars/0-org-setup.auto.tfvars.json` is planned in the bucket `iac-outputs`, with content type `application/json`
- **AND** its content is exactly `{"units":{"weave":"222222222222"},"units_folder":"111111111111"}`

#### Scenario: Stage 0 hands on nothing else
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no other object is planned in any bucket
