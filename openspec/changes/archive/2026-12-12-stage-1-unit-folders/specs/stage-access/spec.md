## MODIFIED Requirements

### Requirement: Read-write identities keep main's access
Each stage's read-write identity SHALL keep the access main gives it: read and write its own
stage's state (lock included) with its own key, stage 2's read of the handed-on values, and the
roles `config/gcp/org.yaml` gives it. Stage 1's read-write identity SHALL write under `outputs/`
only what stage 1 hands on, `outputs/1-resman.json`, and SHALL read what stage 0 hands on.

#### Scenario: A read-write identity reads and writes its own state
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each stage's read-write identity may read, write and delete objects under the stage's own prefix and encrypt and decrypt with that stage's state key, and with no other state key

#### Scenario: Stage 1 writes the handed-on values and stage 2 reads them
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-resman-rw` may create and overwrite the object `outputs/1-resman.json` and `tackler-workloads-rw` may read the objects under `outputs/`
- **AND** every planned grant of the state bucket to `tackler-resman-rw` that lets it create, overwrite or delete under `outputs/` is limited to the object `outputs/1-resman.json`, so it can't overwrite `outputs/0-bootstrap.json`

#### Scenario: Stage 1's read-write identity reads what stage 0 hands on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-resman-rw` may read the object `outputs/0-bootstrap.json`, and no other object under `outputs/` but `outputs/1-resman.json`

#### Scenario: Configured roles reach the read-write identities
- **WHEN** stage 0 is planned with the test inputs and a configuration giving `bootstrap-rw` one role on the seed project, one on the organization and one on the billing account, and `resman-rw` one on the `units` folder
- **THEN** exactly those four grants are planned, the first three each on the object the test inputs name and `resman-rw`'s on the `units` folder stage 0 makes
