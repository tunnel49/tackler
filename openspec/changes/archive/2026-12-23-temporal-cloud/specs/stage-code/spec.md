## ADDED Requirements

### Requirement: Stage 0 makes the secret for Tackler's Temporal key, never a version
Stage 0 SHALL make the Secret Manager secret `temporal-admin-key` in the seed project, kept in the
stage's location, and no version of it: the key is added by hand.

#### Scenario: The Temporal key's secret is planned without a value
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a secret `temporal-admin-key` is planned in the seed project the inputs name, replicated only in the location the inputs name
- **AND** no secret version is planned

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
- **THEN** the only service accounts are FAST's `iac-org-ro`, `iac-org-rw`, `iac-pf-ro`, `iac-pf-rw`, `iac-github-ro`, `iac-github-rw`, `iac-weave-ro` and `iac-weave-rw` and the sign-in service's `tackler-web`, the pool is `github`, the provider `tackler`, the secrets `gandi-read` and `gandi-write`, and the custom roles include `tacklerKeyImporter`, `tacklerImportJobs` and `tacklerKeyLister`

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

### Requirement: Stage 0 makes FAST's IaC service accounts
Beside the `tackler-*` accounts, stage 0 SHALL make FAST's IaC service accounts in the seed
project, a read-only and a read-write one per stage: `iac-org-ro` and `iac-org-rw` (stage 0),
`iac-pf-ro` and `iac-pf-rw` (stage `2-project-factory`), `iac-github-ro` and
`iac-github-rw` (the GitHub and sign-in stage) and `iac-weave-ro` and `iac-weave-rw` (stage `3-weave`), each with FAST's display name.

#### Scenario: Every stage's accounts are planned
- **WHEN** stage 0 is planned with the test inputs
- **THEN** eight more service accounts are planned in the seed project the inputs name: `iac-org-ro`, `iac-org-rw`, `iac-pf-ro`, `iac-pf-rw`, `iac-github-ro`, `iac-github-rw`, `iac-weave-ro` and `iac-weave-rw`
- **AND** their display names are `IaC service account for <org setup|project factory|GitHub|weave> (<read-only|read-write>).`

### Requirement: Stage 0 makes the later stages' managed folders
Stage 0 SHALL make a managed folder per later stage in the bucket `iac-stage-state`,
`2-project-factory/`, `2-github/` (the GitHub and sign-in stage's name in FAST's pattern) and `3-weave/`, and
no custom storage role.

#### Scenario: The managed folders are planned
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the managed folders `2-project-factory/`, `2-github/` and `3-weave/` are planned in the bucket labelled `tackler-role=iac-stage-state`, and no other managed folder
- **AND** no custom role `storageViewer` is planned
