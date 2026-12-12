## MODIFIED Requirements

### Requirement: A read-only identity reaches only its own stage's state
Each stage's read-only identity `tackler-<name>-ro` SHALL be able to read its own stage's state
object and use its own stage's state key (decrypt the state, encrypt the saved plan), and
nothing else: no role on any project, folder, the organization or the billing account, no access
to the bucket's settings, no listing of the bucket's object names, no access to another stage's
state or key, and no create, replace or delete.

#### Scenario: A read-only identity reads its own state with its own key
- **WHEN** stage 0 is planned with the test inputs
- **THEN** for each stage `0-bootstrap`, `1-resman` and `2-workloads`, its read-only identity may read the objects under the stage's own prefix in the state bucket and may encrypt and decrypt with that stage's state key
- **AND** with no other state key

#### Scenario: A read-only identity holds no role on a project, folder, the organization or billing
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org.yaml`
- **THEN** no planned grant on a project, folder, the organization or the billing account names any read-only identity

#### Scenario: A read-only identity can't read the bucket's settings or another stage's state
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned grant of the state bucket to a read-only identity is limited to objects under that identity's own stage prefix (and, for stage 2, the handed-on values)
- **AND** none of them lets it read the bucket's settings

#### Scenario: A read-only identity can't list the state bucket
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant of the state bucket to a read-only identity applies to the bucket itself, so none lets it list the bucket's object names

#### Scenario: A read-only identity can create, replace or delete nothing
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant lets a read-only identity create, overwrite or delete any object in the state bucket, including a first state or a lock object
- **AND** none lets it act as another identity, sign with a key or read a secret
