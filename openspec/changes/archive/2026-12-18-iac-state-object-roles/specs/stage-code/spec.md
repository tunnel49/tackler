## REMOVED Requirements

### Requirement: Stage 0 makes FAST's read-only storage role and the project factory's managed folder
**Reason**: The read-only IaC accounts hold `roles/storage.objectViewer`, so FAST's custom role `storageViewer` isn't needed; replaced by "Stage 0 makes the later stages' managed folders".
**Migration**: None: the role was never applied.

## ADDED Requirements

### Requirement: Stage 0 makes the later stages' managed folders
Stage 0 SHALL make a managed folder per later stage in the bucket `iac-stage-state`,
`2-project-factory/` and `2-github/` (the GitHub and sign-in stage's name in FAST's pattern), and
no custom storage role.

#### Scenario: The managed folders are planned
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the managed folders `2-project-factory/` and `2-github/` are planned in the bucket labelled `tackler-role=iac-stage-state`, and no other managed folder
- **AND** no custom role `storageViewer` is planned
