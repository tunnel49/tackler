## RENAMED Requirements

- FROM: `### Requirement: Only stage 2-workloads's accounts are left of main's`
- TO: `### Requirement: Only stage 2-github's accounts are left of main's`

## MODIFIED Requirements

### Requirement: A read-only identity reaches only its own stage's state and lists the bucket
Main's read-only identity that is left, `tackler-workloads-ro`, SHALL be able to read its own
stage's old state object (under `2-workloads/`, stage `2-github`'s former name), list the old state bucket's object names (OpenTofu's init lists them) and
use its own stage's state key (decrypt the state, encrypt the saved plan), and nothing else: no
role on any project, folder, the organization or the billing account, no bucket settings, no
other stage's state or key, and no create, replace or delete.

#### Scenario: A read-only identity reads its own state with its own key
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-workloads-ro` may read the objects under `2-workloads/` in the state bucket and may encrypt and decrypt with that stage's state key
- **AND** with no other state key

#### Scenario: A read-only identity holds no role on a project, folder, the organization or billing
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant on a project, folder, the organization or the billing account names any read-only identity

#### Scenario: A read-only identity can't read the bucket's settings or another stage's state
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned grant of the state bucket to a read-only identity is limited to objects under that identity's own stage prefix, apart from the listing of object names
- **AND** none of them lets it read the bucket's settings

#### Scenario: A read-only identity lists the state bucket's object names
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each read-only identity's read of its own stage's prefix also applies to the state bucket itself, so it may list the bucket's object names, as a read-write identity may

#### Scenario: A read-only identity can create, replace or delete nothing
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant lets a read-only identity create, overwrite or delete any object in the state bucket, including a first state or a lock object
- **AND** none lets it act as another identity, sign with a key or read a secret

### Requirement: FAST's IaC accounts hold only their key, state places and stages' roles
Each of FAST's IaC accounts SHALL encrypt and decrypt with its stage's state key only
(`iac-org-*` stage `0-org-setup`'s, `iac-pf-*` `2-project-factory`'s, `iac-github-*`
`2-github`'s). Beyond its state places, a read-only IaC account SHALL hold no grant, and a
read-write one only its stages' configured roles and the grants named in the scenarios below.

#### Scenario: A FAST account uses its stage's key and no other
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each of `iac-org-ro` and `iac-org-rw` may encrypt and decrypt with stage `0-org-setup`'s state key, each of `iac-pf-ro` and `iac-pf-rw` with `2-project-factory`'s, and each of `iac-github-ro` and `iac-github-rw` with `2-github`'s
- **AND** no planned grant names any of them on another key

#### Scenario: A FAST account holds nothing else
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant names any of the six accounts other than its state key grant, the grant that lets the `plan` environment or approved Apply runs act as it, its grants on FAST's state buckets or a managed folder in them, for `iac-org-rw`, `iac-pf-rw` and `iac-github-rw` the grants of their stages' configured roles, and for `iac-org-rw` its update of the seed and logs projects and its read of the logs project's roles, and for `iac-github-rw` its deploy grants for the sign-in service (its push to the repository `tackler`, its use of `tackler-web`, `tacklerRunDeployer` and `tacklerRunLister`)
- **AND** no grant on the old state bucket names any of them

### Requirement: Only stage 2-github's accounts are left of main's
Of main's stage accounts, stage 0 SHALL make only `tackler-workloads-ro` and
`tackler-workloads-rw`, which stage `2-github` ran as under its former name, `2-workloads`.
`tackler-workloads-rw` SHALL be able to read and write that stage's old state (lock included)
with that stage's state key. No other
account SHALL reach the old state bucket.

#### Scenario: tackler-workloads-rw reads and writes its own state
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-workloads-rw` may read, write and delete objects under `2-workloads/` in the state bucket the inputs name, and encrypt and decrypt with that stage's state key, and with no other state key

#### Scenario: No other account reaches the old state bucket
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the only grants on the state bucket the inputs name are `roles/storage.objectViewer` to `tackler-workloads-ro` and `roles/storage.objectUser` to `tackler-workloads-rw`
- **AND** each is limited to listing object names and to the objects under `2-workloads/`
