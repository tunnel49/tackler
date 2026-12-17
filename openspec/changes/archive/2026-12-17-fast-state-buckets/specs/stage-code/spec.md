## ADDED Requirements

### Requirement: Stage 0 makes FAST's three state buckets
Beside the state bucket, stage 0 SHALL make FAST's three buckets in the seed project,
`iac-org-state`, `iac-stage-state` and `iac-outputs`, each with an opaque random name, labelled
with FAST's name and set up as the state bucket. Stage 0 SHALL grant no access on them yet.

#### Scenario: The three buckets are planned
- **WHEN** stage 0 is planned with the test inputs
- **THEN** three more buckets are planned in the seed project the inputs name, labelled `tackler-role=iac-org-state`, `tackler-role=iac-stage-state` and `tackler-role=iac-outputs`, each in location `EUROPE-NORTH1` with versioning on, uniform bucket-level access on and public access prevention enforced
- **AND** no planned grant is on any of them

#### Scenario: Their names are opaque
- **WHEN** stage 0 is applied with stand-in providers and the test inputs
- **THEN** each of the three buckets' names matches `^t49-[a-z0-9]{6}$`, and the three differ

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
- **THEN** the folder is `foundation`, the logs project's display name `t49-logs`, the log bucket and the organization sink `audit-logs`, and the dataset `billing_export`

#### Scenario: The logs project's ID is the only random name
- **WHEN** stage 0 is applied with stand-in providers and the test inputs
- **THEN** besides one kept name per stage's state key and one per FAST state bucket, the logs project's ID is the only name or ID stage 0 generated, and it matches `^t49-[a-z0-9]{6}$`
- **AND** every state key has the name the inputs give

#### Scenario: A key name that is not opaque is refused
- **WHEN** stage 0 is planned with the test inputs but the state key name of `1-resman` set to `resman-state`
- **THEN** the plan fails naming that input, and nothing is planned

#### Scenario: Objects are marked as stage 0's
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned object that takes labels carries `managed-by=tackler` and `tackler-stage=0-bootstrap`, and none carries `tackler-root`

### Requirement: Permanent objects can't be destroyed by a plan
A plan of stage 0 that would destroy or replace a KMS key, the state bucket, one of FAST's three
state buckets, the folder `foundation` or the logs project SHALL fail.

#### Scenario: Destroying a key or the bucket fails
- **WHEN** stage 0 is applied with stand-in providers and the test inputs, then planned again with a state key name or the bucket name changed
- **THEN** that plan fails because the object can't be destroyed

#### Scenario: Replacing foundation or the logs project fails
- **WHEN** stage 0 is applied with stand-in providers and the test inputs, then planned again asking to replace the folder `foundation`, and again asking to replace the logs project
- **THEN** each plan fails because the object can't be destroyed

#### Scenario: Replacing a FAST state bucket fails
- **WHEN** stage 0 is applied with stand-in providers and the test inputs, then planned again asking to replace the bucket `iac-org-state`
- **THEN** that plan fails because the object can't be destroyed
