## REMOVED Requirements

### Requirement: Stage 0 makes FAST's read-only storage role and the project factory's managed folder
**Reason**: The read-only IaC accounts hold `roles/storage.objectViewer`, so FAST's custom role `storageViewer` isn't needed; replaced by "Stage 0 makes the project factory's managed folder".
**Migration**: None: the role was never applied.

## ADDED Requirements

### Requirement: Stage 0 makes the project factory's managed folder
Stage 0 SHALL make the managed folder `2-project-factory/` in the bucket `iac-stage-state`, and
no custom storage role.

#### Scenario: The managed folder is planned
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a managed folder `2-project-factory/` is planned in the bucket labelled `tackler-role=iac-stage-state`, and no other managed folder
- **AND** no custom role `storageViewer` is planned
