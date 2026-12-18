## MODIFIED Requirements

### Requirement: Only stage 2's read-only identity reads the values stage 1 hands on
The read-only identities of stage `2-project-factory`, `tackler-project-factory-ro` and FAST's
`iac-pf-ro`, SHALL be able to read the values stage 1 hands on in the bucket (`outputs/`), and
so SHALL the stage's read-write IaC account `iac-pf-rw`; no other read-only
identity SHALL, `tackler-workloads-ro` included, and
`tackler-resman-ro` SHALL read under `outputs/` only what stage 0 hands on.

#### Scenario: Stage 2's read-only identity reads the handed-on values
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-project-factory-ro`, `iac-pf-ro` and `iac-pf-rw` may each read the objects under `outputs/` in the state bucket, and only those
- **AND** no planned grant of the state bucket lets `tackler-workloads-ro` read under `outputs/`

#### Scenario: Earlier read-only identities don't read the handed-on values
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-bootstrap-ro` may read no object under `outputs/`
- **AND** every planned grant of the state bucket to `tackler-resman-ro` that reaches `outputs/` is limited to the object `outputs/0-bootstrap.json`, so it may read no other object under `outputs/`

### Requirement: FAST's IaC accounts hold only their key, state places and stages' roles
Each of FAST's IaC accounts SHALL be able to encrypt and decrypt with its stage's state key
(`iac-org-*` with stage `0-bootstrap`'s, `iac-pf-*` with `2-project-factory`'s, `iac-github-*`
with `2-workloads`'s) and with no other key. Beyond its state places, a read-only IaC account
SHALL hold no grant, and a read-write one only its stages' configured roles, but for the
project factory's two accounts' read of the values stage 1 hands on.

#### Scenario: A FAST account uses its stage's key and no other
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each of `iac-org-ro` and `iac-org-rw` may encrypt and decrypt with stage `0-bootstrap`'s state key, each of `iac-pf-ro` and `iac-pf-rw` with `2-project-factory`'s, and each of `iac-github-ro` and `iac-github-rw` with `2-workloads`'s
- **AND** no planned grant names any of them on another key

#### Scenario: A FAST account holds nothing else
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant names any of the six accounts other than its state key grant, the grant that lets the `plan` environment or approved Apply runs act as it, its grants on FAST's state buckets or a managed folder in them, for `iac-org-rw`, `iac-pf-rw` and `iac-github-rw` the grants of their stages' configured roles, and for `iac-pf-ro` and `iac-pf-rw` their read of `outputs/` in the state bucket
- **AND** no other grant on the state bucket names any of them
