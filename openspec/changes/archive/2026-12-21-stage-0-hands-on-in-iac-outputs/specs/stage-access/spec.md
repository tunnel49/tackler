## ADDED Requirements

### Requirement: FAST's IaC accounts reach only their state's objects and iac-outputs
A stage's read-write IaC account SHALL hold `roles/storage.objectUser` on its stage's state
place and its read-only account `roles/storage.objectViewer`: `iac-org-state` for stage 0, the
managed folders `2-project-factory/` and `2-github/` in `iac-stage-state` for the others. Stage
0's IaC accounts SHALL hold the same on `iac-outputs`, which the project factory's accounts
SHALL read. No other identity SHALL hold a grant there.

#### Scenario: Stage 0's accounts reach iac-org-state's objects
- **WHEN** stage 0 is planned with the test inputs
- **THEN** on the bucket `iac-org-state`, `iac-org-rw` holds `roles/storage.objectUser` and `iac-org-ro` `roles/storage.objectViewer`, and no one else holds a grant

#### Scenario: The project factory's accounts reach their managed folder's objects
- **WHEN** stage 0 is planned with the test inputs
- **THEN** on the managed folder `2-project-factory/` of `iac-stage-state`, `iac-pf-rw` holds `roles/storage.objectUser` and `iac-pf-ro` `roles/storage.objectViewer`, and no one else holds a grant
- **AND** no planned grant is on the bucket `iac-stage-state` itself

#### Scenario: The GitHub stage's accounts reach their managed folder's objects
- **WHEN** stage 0 is planned with the test inputs
- **THEN** on the managed folder `2-github/` of `iac-stage-state`, `iac-github-rw` holds `roles/storage.objectUser` and `iac-github-ro` `roles/storage.objectViewer`, and no one else holds a grant

#### Scenario: Stage 0 writes iac-outputs and the project factory reads it
- **WHEN** stage 0 is planned with the test inputs
- **THEN** on the bucket `iac-outputs`, `iac-org-rw` holds `roles/storage.objectUser`, and `iac-org-ro`, `iac-pf-ro` and `iac-pf-rw` hold `roles/storage.objectViewer`, and no one else holds a grant

#### Scenario: No IaC account manages a state place
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant gives any of FAST's IaC accounts a role other than `roles/storage.objectUser` or `roles/storage.objectViewer` on FAST's buckets or the managed folders, and no planned grant has a condition there

## REMOVED Requirements

### Requirement: FAST's IaC accounts reach only their state's objects
**Reason**: Stage 0 now writes what it hands on to `iac-outputs`, so its IaC accounts reach that bucket too; the scenario "Only the project factory reads iac-outputs" no longer holds.
**Migration**: Replaced by "FAST's IaC accounts reach only their state's objects and iac-outputs", with the same scenarios but that one, which becomes "Stage 0 writes iac-outputs and the project factory reads it".
