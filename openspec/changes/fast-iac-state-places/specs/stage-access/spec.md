## REMOVED Requirements

### Requirement: FAST's IaC accounts use only their stage's key
**Reason**: The accounts now hold their state places too; replaced by "FAST's IaC accounts hold only their key and state places".
**Migration**: None: the key scenario carries over unchanged.

## ADDED Requirements

### Requirement: FAST's IaC accounts hold only their key and state places
Each of FAST's IaC accounts SHALL be able to encrypt and decrypt with its stage's state key
(`iac-org-*` with stage `0-bootstrap`'s, `iac-pf-*` with `2-project-factory`'s, `iac-github-*`
with `2-workloads`'s) and with no other key. Until its stage moves to it, it SHALL hold no other
grant than its state places: no access to the state bucket and no role on a project, folder,
the organization or the billing account.

#### Scenario: A FAST account uses its stage's key and no other
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each of `iac-org-ro` and `iac-org-rw` may encrypt and decrypt with stage `0-bootstrap`'s state key, each of `iac-pf-ro` and `iac-pf-rw` with `2-project-factory`'s, and each of `iac-github-ro` and `iac-github-rw` with `2-workloads`'s
- **AND** no planned grant names any of them on another key

#### Scenario: A FAST account has no role beyond its state yet
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant names any of the six accounts other than its state key grant, the grant that lets the `plan` environment or approved Apply runs act as it, and its grants on FAST's state buckets or a managed folder in them


### Requirement: FAST's IaC accounts reach their state places
As in FAST, a stage's read-write IaC account SHALL hold `roles/storage.admin` on its stage's
state place and on `iac-outputs`, and its read-only account FAST's `storageViewer` there.
Stage 0's place is the bucket `iac-org-state`, the project factory's the managed folder
`2-project-factory/` in `iac-stage-state`. No other identity SHALL hold a grant on FAST's
buckets or the managed folder, and the `iac-github-*` accounts none yet.

#### Scenario: Stage 0's accounts reach iac-org-state
- **WHEN** stage 0 is planned with the test inputs
- **THEN** on the bucket `iac-org-state`, `iac-org-rw` holds `roles/storage.admin` and `iac-org-ro` the seed project's `storageViewer`, and no one else holds a grant

#### Scenario: The project factory's accounts reach their managed folder
- **WHEN** stage 0 is planned with the test inputs
- **THEN** on the managed folder `2-project-factory/` of `iac-stage-state`, `iac-pf-rw` holds `roles/storage.admin` and `iac-pf-ro` the seed project's `storageViewer`, and no one else holds a grant
- **AND** no planned grant is on the bucket `iac-stage-state` itself

#### Scenario: Both stages' accounts reach iac-outputs
- **WHEN** stage 0 is planned with the test inputs
- **THEN** on the bucket `iac-outputs`, `iac-org-rw` and `iac-pf-rw` hold `roles/storage.admin` and `iac-org-ro` and `iac-pf-ro` the seed project's `storageViewer`, and no one else holds a grant

#### Scenario: A read-only IaC account can't write its state place
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the seed project's `storageViewer` holds exactly FAST v61.0.0's permissions, none of which creates, overwrites or deletes an object or changes a bucket, managed folder or policy
