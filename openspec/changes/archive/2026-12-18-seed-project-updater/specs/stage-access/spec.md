## ADDED Requirements

### Requirement: Stage 0's read-write identity can rename the seed project
Stage 0 SHALL grant `tackler-bootstrap-rw`, on the seed project, a custom role of the seed project
holding only `resourcemanager.projects.update`, so it can change the seed project's display name
and labels.

#### Scenario: The bootstrap read-write identity may update the seed project
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-bootstrap-rw` holds `projects/t49-seedaa/roles/tacklerProjectUpdater` on the seed project `t49-seedaa`
- **AND** that role holds exactly `resourcemanager.projects.update`
