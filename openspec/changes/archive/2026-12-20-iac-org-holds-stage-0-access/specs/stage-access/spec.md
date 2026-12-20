## MODIFIED Requirements

### Requirement: Stage 0 hands on to stage 1 alone
Stage 0's read-write identities, `tackler-bootstrap-rw` and FAST's `iac-org-rw`, SHALL each be
able to write the object stage 0 hands on, `outputs/0-bootstrap.json`, and no other object
under `outputs/`. Stage 1's read-only identity `tackler-resman-ro` SHALL be able to read that
object. Each SHALL get it from one grant of one member, limited by its condition to that object.

#### Scenario: Stage 0's read-write identity writes what stage 0 hands on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-bootstrap-rw` and `iac-org-rw` may each create and overwrite the object `outputs/0-bootstrap.json` in the state bucket
- **AND** every planned grant of the state bucket to `tackler-bootstrap-rw` or `iac-org-rw` that reaches `outputs/` is limited to that object

#### Scenario: Stage 1's read-only identity reads what stage 0 hands on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-resman-ro` may read the object `outputs/0-bootstrap.json` in the state bucket, with `roles/storage.objectViewer` limited by its condition to that object

### Requirement: Stage 0's read-write identity can rename the seed project
Stage 0 SHALL grant `tackler-bootstrap-rw` and `iac-org-rw`, on the seed project, a custom role
of the seed project holding only `resourcemanager.projects.update`, so they can change the seed
project's display name and labels. Stage 0 SHALL grant `iac-org-rw`, on the logs project, a
custom role of the logs project holding only `resourcemanager.projects.update`
(`tackler-bootstrap-rw` owns the logs project as its creator).

#### Scenario: The bootstrap read-write identity may update the seed project
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-bootstrap-rw` holds `projects/t49-seedaa/roles/tacklerProjectUpdater` on the seed project `t49-seedaa`
- **AND** that role holds exactly `resourcemanager.projects.update`

#### Scenario: iac-org-rw may update the seed and logs projects
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `iac-org-rw` holds `projects/t49-seedaa/roles/tacklerProjectUpdater` on the seed project `t49-seedaa`
- **AND** `iac-org-rw` holds the logs project's custom role `tacklerProjectUpdater` on the logs project, and that role holds exactly `resourcemanager.projects.update`

### Requirement: FAST's IaC accounts hold only their key, state places and stages' roles
Each of FAST's IaC accounts SHALL encrypt and decrypt with its stage's state key only
(`iac-org-*` stage `0-bootstrap`'s, `iac-pf-*` `2-project-factory`'s, `iac-github-*`
`2-workloads`'s). Beyond its state places, a read-only IaC account SHALL hold no grant, and a
read-write one only its stages' configured roles and the grants named in the scenarios below.

#### Scenario: A FAST account uses its stage's key and no other
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each of `iac-org-ro` and `iac-org-rw` may encrypt and decrypt with stage `0-bootstrap`'s state key, each of `iac-pf-ro` and `iac-pf-rw` with `2-project-factory`'s, and each of `iac-github-ro` and `iac-github-rw` with `2-workloads`'s
- **AND** no planned grant names any of them on another key

#### Scenario: A FAST account holds nothing else
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant names any of the six accounts other than its state key grant, the grant that lets the `plan` environment or approved Apply runs act as it, its grants on FAST's state buckets or a managed folder in them, for `iac-org-rw`, `iac-pf-rw` and `iac-github-rw` the grants of their stages' configured roles, for `iac-pf-ro` and `iac-pf-rw` their read of `outputs/` in the state bucket, and for `iac-org-rw` its update of the seed and logs projects and its write of `outputs/0-bootstrap.json`
- **AND** no other grant on the state bucket names any of them
