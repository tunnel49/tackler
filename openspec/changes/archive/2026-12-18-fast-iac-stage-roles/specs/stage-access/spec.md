## MODIFIED Requirements

### Requirement: Read-write identities keep main's access
Each stage's read-write identity SHALL keep the access main gives it: read and write its own
stage's state (lock included) with its own key, stage `2-project-factory` reading the handed-on values, and the
roles `config/gcp/org-setup/` gives it. Stage 1's read-write identity SHALL write under `outputs/`
only what stage 1 hands on, `outputs/1-resman.json`, and SHALL read what stage 0 hands on.

#### Scenario: A read-write identity reads and writes its own state
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each stage's read-write identity may read, write and delete objects under the stage's own prefix and encrypt and decrypt with that stage's state key, and with no other state key

#### Scenario: Stage 1 writes the handed-on values and stage 2 reads them
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-resman-rw` may create and overwrite the object `outputs/1-resman.json` and `tackler-project-factory-rw` may read the objects under `outputs/`, and no planned grant lets `tackler-workloads-rw` read under `outputs/`
- **AND** every planned grant of the state bucket to `tackler-resman-rw` that lets it create, overwrite or delete under `outputs/` is limited to the object `outputs/1-resman.json`, so it can't overwrite `outputs/0-bootstrap.json`

#### Scenario: Stage 1's read-write identity reads what stage 0 hands on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-resman-rw` may read the object `outputs/0-bootstrap.json`, and no other object under `outputs/` but `outputs/1-resman.json`

#### Scenario: Configured roles reach the read-write identities
- **WHEN** stage 0 is planned with the test inputs and a configuration giving `bootstrap-rw` one role on the seed project, one on the organization and one on the billing account, and `resman-rw` one on the `units` folder
- **THEN** exactly those four grants to `tackler-*` identities are planned, the first three each on the object the test inputs name and `resman-rw`'s on the `units` folder stage 0 makes

## REMOVED Requirements

### Requirement: FAST's IaC accounts hold only their key and state places
**Reason**: A read-write IaC account now also holds its stages' configured roles; replaced by "FAST's IaC accounts hold only their key, state places and stages' roles".
**Migration**: None: nothing is taken away; the new requirement keeps the key and the read-only accounts' limits.

## ADDED Requirements

### Requirement: FAST's IaC accounts hold only their key, state places and stages' roles
Each of FAST's IaC accounts SHALL be able to encrypt and decrypt with its stage's state key
(`iac-org-*` with stage `0-bootstrap`'s, `iac-pf-*` with `2-project-factory`'s, `iac-github-*`
with `2-workloads`'s) and with no other key. Beyond its state places, a read-only IaC account
SHALL hold no grant, and a read-write one only its stages' configured roles.

#### Scenario: A FAST account uses its stage's key and no other
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each of `iac-org-ro` and `iac-org-rw` may encrypt and decrypt with stage `0-bootstrap`'s state key, each of `iac-pf-ro` and `iac-pf-rw` with `2-project-factory`'s, and each of `iac-github-ro` and `iac-github-rw` with `2-workloads`'s
- **AND** no planned grant names any of them on another key

#### Scenario: A FAST account holds nothing else
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant names any of the six accounts other than its state key grant, the grant that lets the `plan` environment or approved Apply runs act as it, its grants on FAST's state buckets or a managed folder in them, and, for `iac-org-rw`, `iac-pf-rw` and `iac-github-rw`, the grants of their stages' configured roles
- **AND** no grant on the state bucket itself names any of them

### Requirement: FAST's read-write IaC accounts hold their stages' configured roles
Each role `config/gcp/org-setup/` gives under `stages:` SHALL also be granted, on the same
object, to the read-write IaC account standing for that stage: `iac-org-rw` for `bootstrap-rw`
and `resman-rw`, `iac-pf-rw` for `project-factory-rw`,
`iac-github-rw` for `workloads-rw`.

#### Scenario: iac-org-rw holds stage 0's and stage 1's configured roles
- **WHEN** stage 0 is planned with the test inputs and a configuration giving `bootstrap-rw` one role on the seed project, one on the organization and one on the billing account, and `resman-rw` one on the `units` folder
- **THEN** `iac-org-rw` holds each of those four roles on the same object as the `tackler-*` identity it was configured for, and no other role on a project, folder, the organization or the billing account

#### Scenario: iac-pf-rw holds the project factory's configured roles
- **WHEN** stage 0 is planned with the test inputs and a configuration giving `project-factory-rw` one role on the `units` folder and one on the billing account
- **THEN** `iac-pf-rw` holds those two roles on the `units` folder stage 0 makes and on the billing account the test inputs name, and no other role on a project, folder, the organization or the billing account

#### Scenario: iac-github-rw holds the workloads stage's configured roles
- **WHEN** stage 0 is planned with the test inputs and a configuration giving `workloads-rw` one role on the seed project
- **THEN** `iac-github-rw` holds that role on the seed project the test inputs name, and no other role on a project, folder, the organization or the billing account
- **AND** none of the sign-in service's deploy grants `tackler-workloads-rw` holds beyond its configured roles names `iac-github-rw`
