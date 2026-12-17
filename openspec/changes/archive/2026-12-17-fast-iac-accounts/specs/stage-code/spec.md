## ADDED Requirements

### Requirement: Stage 0 makes FAST's IaC service accounts
Beside the `tackler-*` accounts, stage 0 SHALL make FAST's IaC service accounts in the seed
project, a read-only and a read-write one per stage: `iac-org-ro` and `iac-org-rw` (stage 0),
`iac-pf-ro` and `iac-pf-rw` (stage `2-project-factory`) and `iac-github-ro` and
`iac-github-rw` (the GitHub and sign-in stage), each with FAST's display name.

#### Scenario: The six accounts are planned
- **WHEN** stage 0 is planned with the test inputs
- **THEN** six more service accounts are planned in the seed project the inputs name: `iac-org-ro`, `iac-org-rw`, `iac-pf-ro`, `iac-pf-rw`, `iac-github-ro` and `iac-github-rw`
- **AND** their display names are `IaC service account for <org setup|project factory|GitHub> (<read-only|read-write>).`
