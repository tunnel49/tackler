## MODIFIED Requirements

### Requirement: A read-only identity reaches only its own stage's state
Each stage's read-only identity `tackler-<name>-ro` SHALL be able to read its own stage's state
object, use its own stage's state key (decrypt the state, encrypt the saved plan) and read the
values handed on to its stage, and nothing else: no role on any project, folder, the
organization or the billing account, no bucket settings or listing, no other stage's state or
key, and no create, replace or delete.

#### Scenario: A read-only identity reads its own state with its own key
- **WHEN** stage 0 is planned with the test inputs
- **THEN** for each stage `0-bootstrap`, `1-resman` and `2-workloads`, its read-only identity may read the objects under the stage's own prefix in the state bucket and may encrypt and decrypt with that stage's state key
- **AND** with no other state key

#### Scenario: A read-only identity holds no role on a project, folder, the organization or billing
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org.yaml`
- **THEN** no planned grant on a project, folder, the organization or the billing account names any read-only identity

#### Scenario: A read-only identity can't read the bucket's settings or another stage's state
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned grant of the state bucket to a read-only identity is limited to objects under that identity's own stage prefix, or to the values handed on to its stage (for stage 1, the object `outputs/0-bootstrap.json`; for stage 2, the objects under `outputs/`)
- **AND** none of them lets it read the bucket's settings

#### Scenario: A read-only identity can't list the state bucket
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant of the state bucket to a read-only identity applies to the bucket itself, so none lets it list the bucket's object names

#### Scenario: A read-only identity can create, replace or delete nothing
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant lets a read-only identity create, overwrite or delete any object in the state bucket, including a first state or a lock object
- **AND** none lets it act as another identity, sign with a key or read a secret

### Requirement: Only stage 2's read-only identity reads the values stage 1 hands on
The read-only identity of the last stage, `tackler-workloads-ro`, SHALL be able to read the
values stage 1 hands on in the bucket (`outputs/`); no other read-only identity SHALL, and
`tackler-resman-ro` SHALL read under `outputs/` only what stage 0 hands on.

#### Scenario: Stage 2's read-only identity reads the handed-on values
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-workloads-ro` may read the objects under `outputs/` in the state bucket

#### Scenario: Earlier read-only identities don't read the handed-on values
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-bootstrap-ro` may read no object under `outputs/`
- **AND** every planned grant of the state bucket to `tackler-resman-ro` that reaches `outputs/` is limited to the object `outputs/0-bootstrap.json`, so it may read no other object under `outputs/`

## ADDED Requirements

### Requirement: Stage 0 hands on to stage 1 alone
Stage 0's read-write identity `tackler-bootstrap-rw` SHALL be able to write the object stage 0
hands on, `outputs/0-bootstrap.json`, and no other object under `outputs/`. Stage 1's read-only
identity `tackler-resman-ro` SHALL be able to read that object. Each SHALL get it from one grant
of one member, limited by its condition to that object.

#### Scenario: Stage 0's read-write identity writes what stage 0 hands on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-bootstrap-rw` may create and overwrite the object `outputs/0-bootstrap.json` in the state bucket
- **AND** every planned grant of the state bucket to `tackler-bootstrap-rw` that reaches `outputs/` is limited to that object

#### Scenario: Stage 1's read-only identity reads what stage 0 hands on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-resman-ro` may read the object `outputs/0-bootstrap.json` in the state bucket, with `roles/storage.objectViewer` limited by its condition to that object
