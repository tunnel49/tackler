## MODIFIED Requirements

### Requirement: The plan reads nothing but its own stage's state and the names of the keys
The command SHALL read, in Google Cloud, only its own stage's state object (its generation, and
the state OpenTofu reads through the stage's backend), for stage `1-resman` the object stage 0
hands on (`outputs/0-bootstrap.json`), for stage `2-workloads` the object stage 1 hands on
(`outputs/1-resman.json`), and the list of the key ring's keys with their labels. It
SHALL NOT read a key's versions or material, any other object of the key ring, the bucket's
settings or another stage's state.

#### Scenario: Only the stage's own state is read
- **WHEN** a valid run is made and `tofu plan` exits 2
- **THEN** the only state read is `gs://example-state/1-resman/default.tfstate`, and OpenTofu is run only in `tofu/1-resman/`, with its backend in bucket `example-state` under prefix `1-resman`
- **AND** the only other object of the bucket read is `gs://example-state/outputs/0-bootstrap.json`
- **AND** the only Cloud KMS read is one listing of the keys of `projects/example-seed/locations/europe-north1/keyRings/example-ring`, and nothing that is run reads a key's versions, the bucket's settings or another stage's state

#### Scenario: Another stage's state is not read
- **WHEN** `stage plan 2-workloads` is run with valid settings and `tofu/2-workloads/` exists
- **THEN** the only state read is `gs://example-state/2-workloads/default.tfstate`, and no state or prefix of stage `1-resman` is read (`gs://example-state/1-resman/…`)
- **AND** the only other object of the bucket read is `gs://example-state/outputs/1-resman.json`, so `gs://example-state/outputs/0-bootstrap.json` is not read

## ADDED Requirements

### Requirement: Stage 2 is not planned before stage 1 has handed on
When stage 1's handed-on object `outputs/1-resman.json` does not exist in the state bucket,
`stage plan 2-workloads` SHALL stop, saying that stage 1 has handed nothing on yet and must be
applied first, and SHALL NOT run `tofu plan`. When the object can't be read for any other
reason, it SHALL stop, naming the object and the error. It SHALL read the object with the
stage's read-only access.

#### Scenario: Stage 1 has handed nothing on yet
- **WHEN** `stage plan 2-workloads` is run with valid settings and `tofu/2-workloads/` exists, but `gs://example-state/outputs/1-resman.json` does not exist
- **THEN** it stops with a message that contains `stage 1 has handed nothing on yet` and `apply stage 1 first`
- **AND** it runs no `tofu plan`

#### Scenario: Stage 1's handed-on object is read with stage 2's read-only access
- **WHEN** `stage plan 2-workloads` is run with valid settings, `tofu/2-workloads/` exists and `tofu plan` exits 2
- **THEN** `gs://example-state/outputs/1-resman.json` is read with the access of `tackler-workloads-ro@example-seed.iam.gserviceaccount.com`, not the job's own sign-in

#### Scenario: Stage 1's handed-on object can't be read
- **WHEN** `stage plan 2-workloads` is run with valid settings and `tofu/2-workloads/` exists, but reading `gs://example-state/outputs/1-resman.json` fails for a reason other than it being missing (for example access is denied)
- **THEN** it stops with a message that contains `gs://example-state/outputs/1-resman.json` and the error
- **AND** it runs no `tofu plan`

#### Scenario: Stage 1 doesn't need stage 2's object
- **WHEN** a valid run is made and `gs://example-state/outputs/1-resman.json` does not exist
- **THEN** the command exits 0 and `gs://example-state/outputs/1-resman.json` is not read
