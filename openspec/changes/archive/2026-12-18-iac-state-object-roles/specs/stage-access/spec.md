## REMOVED Requirements

### Requirement: FAST's IaC accounts reach their state places
**Reason**: `storage.admin` gives more than a state needs (a place's settings, its access policy, deleting the bucket, and on `iac-outputs` every other stage's file); replaced by "FAST's IaC accounts reach only their state's objects".
**Migration**: None: the grants were never applied.

## ADDED Requirements

### Requirement: FAST's IaC accounts reach only their state's objects
A stage's read-write IaC account SHALL hold `roles/storage.objectUser` on its stage's state
place and its read-only account `roles/storage.objectViewer`: stage 0's is the bucket
`iac-org-state`, the project factory's the managed folder `2-project-factory/` in
`iac-stage-state`. On `iac-outputs`, only the project factory's two accounts SHALL hold a grant,
`roles/storage.objectViewer`. No other identity SHALL hold a grant on FAST's buckets or the
managed folder.

#### Scenario: Stage 0's accounts reach iac-org-state's objects
- **WHEN** stage 0 is planned with the test inputs
- **THEN** on the bucket `iac-org-state`, `iac-org-rw` holds `roles/storage.objectUser` and `iac-org-ro` `roles/storage.objectViewer`, and no one else holds a grant

#### Scenario: The project factory's accounts reach their managed folder's objects
- **WHEN** stage 0 is planned with the test inputs
- **THEN** on the managed folder `2-project-factory/` of `iac-stage-state`, `iac-pf-rw` holds `roles/storage.objectUser` and `iac-pf-ro` `roles/storage.objectViewer`, and no one else holds a grant
- **AND** no planned grant is on the bucket `iac-stage-state` itself

#### Scenario: Only the project factory reads iac-outputs
- **WHEN** stage 0 is planned with the test inputs
- **THEN** on the bucket `iac-outputs`, `iac-pf-ro` and `iac-pf-rw` hold `roles/storage.objectViewer`, and no one else holds a grant

#### Scenario: No IaC account manages a state place
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant gives any of FAST's IaC accounts a role other than `roles/storage.objectUser` or `roles/storage.objectViewer` on FAST's buckets or the managed folder, and no planned grant has a condition there
