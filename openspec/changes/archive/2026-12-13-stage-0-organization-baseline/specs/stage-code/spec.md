## MODIFIED Requirements

### Requirement: Kept objects are named from inputs, never anew
Every object of stage 0 that `00-kept-from-main` keeps SHALL take its name or ID from the stage's
inputs or configuration, as main names it; the stage SHALL generate no random name but the logs
project's ID, made once and kept in its state (spec `organization-baseline`), for the reason
unit projects have. Stage 2's random project IDs (spec `unit-projects`) are intended too.

#### Scenario: Keys, ring, bucket and project come from the inputs
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the key ring, the three state keys and the four App keys have the names the inputs give, each key labelled `tackler-role=state-<stage directory>` or `tackler-role=app-<role>`
- **AND** the bucket has the name the inputs give, with label `tackler-role=state`, and every planned object outside the organization baseline (spec `organization-baseline`) and the folder `units` is in the seed project the inputs name

#### Scenario: Accounts, pool, provider and secrets have main's names
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the accounts are `tackler-<bootstrap|resman|workloads>-<ro|rw>`, the pool `github`, the provider `tackler`, the secrets `gandi-read` and `gandi-write`, and the custom roles `tacklerKeyImporter`, `tacklerImportJobs` and `tacklerKeyLister`

#### Scenario: The baseline's objects have main's names
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org.yaml`
- **THEN** the folder is `foundation`, the logs project's display name `t49-logs`, the log bucket and the organization sink `audit-logs`, and the dataset `billing_export`

#### Scenario: The logs project's ID is the only random name
- **WHEN** stage 0 is applied with stand-in providers and the test inputs
- **THEN** the logs project's ID is the only name or ID stage 0 generated, and it matches `^t49-[a-z0-9]{6}$`

#### Scenario: A key name that is not opaque is refused
- **WHEN** stage 0 is planned with the test inputs but the state key name of `1-resman` set to `resman-state`
- **THEN** the plan fails naming that input, and nothing is planned

#### Scenario: Objects are marked as stage 0's
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned object that takes labels carries `managed-by=tackler` and `tackler-stage=0-bootstrap`, and none carries `tackler-root`

### Requirement: Permanent objects can't be destroyed by a plan
A plan of stage 0 that would destroy or replace a KMS key, the state bucket, the folder
`foundation` or the logs project SHALL fail.

#### Scenario: Destroying a key or the bucket fails
- **WHEN** stage 0 is applied with stand-in providers and the test inputs, then planned again with a state key name or the bucket name changed
- **THEN** that plan fails because the object can't be destroyed

#### Scenario: Replacing foundation or the logs project fails
- **WHEN** stage 0 is applied with stand-in providers and the test inputs, then planned again asking to replace the folder `foundation`, and again asking to replace the logs project
- **THEN** each plan fails because the object can't be destroyed

### Requirement: Stage 0 turns on the seed project's APIs its objects use
Stage 0 SHALL turn on, in the seed project, each API its objects use, one API per object, and
a plan of stage 0 SHALL never turn an API off.

#### Scenario: The APIs stage 0 uses are turned on in the seed project
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the APIs `iam.googleapis.com`, `iamcredentials.googleapis.com`, `sts.googleapis.com`, `cloudkms.googleapis.com`, `storage.googleapis.com`, `secretmanager.googleapis.com`, `cloudresourcemanager.googleapis.com`, `cloudbilling.googleapis.com`, `serviceusage.googleapis.com`, `orgpolicy.googleapis.com`, `logging.googleapis.com` and `essentialcontacts.googleapis.com` are turned on in the seed project the inputs name, each as its own planned object

#### Scenario: An API stage 0 stops managing stays on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned API object is set to leave its API on when the object is removed from stage 0 or destroyed, and to leave on the APIs that depend on it
