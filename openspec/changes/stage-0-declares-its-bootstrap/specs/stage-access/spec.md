# Spec Delta

## MODIFIED Requirements

### Requirement: Read-write identities keep main's access
Each stage's read-write identity SHALL keep the access main gives it: read and write its own
stage's state (lock included) with its own key, stage 1's write and stage 2's read of the
handed-on values, and the roles `config/gcp/org.yaml` gives it.

#### Scenario: A read-write identity reads and writes its own state
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each stage's read-write identity may read, write and delete objects under the stage's own prefix and encrypt and decrypt with that stage's state key, and with no other state key

#### Scenario: Stage 1 writes the handed-on values and stage 2 reads them
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-resman-rw` may write the objects under `outputs/` and `tackler-workloads-rw` may read them

#### Scenario: Configured roles reach the read-write identities
- **WHEN** stage 0 is planned with the test inputs and a configuration giving `bootstrap-rw` one role on the seed project, one on the organization and one on the billing account, and `resman-rw` one on the `units` folder
- **THEN** exactly those four grants are planned, the first three each on the object the test inputs name and `resman-rw`'s on the `units` folder stage 0 makes
