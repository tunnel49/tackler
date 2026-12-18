## ADDED Requirements

### Requirement: Stage 0 holds the seed project and gives it FAST's display name
Stage 0 SHALL hold the seed project the inputs name, with the display name the configuration
gives (`t49-prod-iac-core-0`, FAST's) and exactly the labels `managed-by=tackler`,
`tackler-stage=0-bootstrap`, `tackler-role=seed`, `integrity-tier=control` and
`data-class=confidential`. A plan SHALL never move the seed project or change its billing.

#### Scenario: The seed project is planned with FAST's display name
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration
- **THEN** one project with ID `t49-seedaa` and display name `t49-prod-iac-core-0` is planned
- **AND** it carries exactly the labels `managed-by=tackler`, `tackler-stage=0-bootstrap`, `tackler-role=seed`, `integrity-tier=control` and `data-class=confidential`

#### Scenario: The seed project stays where it is
- **WHEN** stage 0 is planned with the test inputs against a state holding only the seed project, as an import records it: in folder `123456789012`, linked to billing account `AAAAAA-BBBBBB-DDDDDD`, with display name `t49-seed` and the configured labels
- **THEN** the plan updates the seed project in place, changing only its display name, and destroys nothing

## MODIFIED Requirements

### Requirement: Permanent objects can't be destroyed by a plan
A plan of stage 0 that would destroy or replace a KMS key, the state bucket, one of FAST's three
state buckets, the folder `foundation`, the logs project or the seed project SHALL fail.

#### Scenario: Destroying a key or the bucket fails
- **WHEN** stage 0 is applied with stand-in providers and the test inputs, then planned again with a state key name or the bucket name changed
- **THEN** that plan fails because the object can't be destroyed

#### Scenario: Replacing foundation or the logs project fails
- **WHEN** stage 0 is applied with stand-in providers and the test inputs, then planned again asking to replace the folder `foundation`, and again asking to replace the logs project
- **THEN** each plan fails because the object can't be destroyed

#### Scenario: Replacing a FAST state bucket fails
- **WHEN** stage 0 is applied with stand-in providers and the test inputs, then planned again asking to replace the bucket `iac-org-state`
- **THEN** that plan fails because the object can't be destroyed

#### Scenario: Replacing the seed project fails
- **WHEN** stage 0 is applied with stand-in providers and the test inputs, then planned again asking to replace the seed project
- **THEN** that plan fails because the object can't be destroyed
