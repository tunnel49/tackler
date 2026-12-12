## MODIFIED Requirements

### Requirement: The plan reads nothing but its own stage's state and the names of the keys
The command SHALL read, in Google Cloud, only its own stage's state object (its generation, and
the state OpenTofu reads through the stage's backend), for stage `1-resman` the object stage 0
hands on (`outputs/0-bootstrap.json`), and the list of the key ring's keys with their labels. It
SHALL NOT read a key's versions or material, any other object of the key ring, the bucket's
settings or another stage's state.

#### Scenario: Only the stage's own state is read
- **WHEN** a valid run is made and `tofu plan` exits 2
- **THEN** the only state read is `gs://example-state/1-resman/default.tfstate`, and OpenTofu is run only in `tofu/1-resman/`, with its backend in bucket `example-state` under prefix `1-resman`
- **AND** the only other object of the bucket read is `gs://example-state/outputs/0-bootstrap.json`
- **AND** the only Cloud KMS read is one listing of the keys of `projects/example-seed/locations/europe-north1/keyRings/example-ring`, and nothing that is run reads a key's versions, the bucket's settings or another stage's state

#### Scenario: Another stage's state is not read
- **WHEN** `stage plan 2-workloads` is run with valid settings and `tofu/2-workloads/` exists
- **THEN** the only state read is `gs://example-state/2-workloads/default.tfstate`, and nothing that is run names `1-resman`
- **AND** `gs://example-state/outputs/0-bootstrap.json` is not read

## ADDED Requirements

### Requirement: Stage 1 is not planned before stage 0 has handed on
When stage 0's handed-on object `outputs/0-bootstrap.json` does not exist in the state bucket,
`stage plan 1-resman` SHALL stop, saying that stage 0 has handed nothing on yet and must be
applied first, and SHALL NOT run `tofu plan`. When the object can't be read for any other
reason, it SHALL stop, naming the object and the error, and SHALL NOT run `tofu plan`. It SHALL
read the object with the stage's read-only access.

#### Scenario: Stage 0 has handed nothing on yet
- **WHEN** a valid run is made but `gs://example-state/outputs/0-bootstrap.json` does not exist
- **THEN** it stops with a message that contains `stage 0 has handed nothing on yet` and `apply stage 0 first`
- **AND** it runs no `tofu plan`

#### Scenario: The handed-on object is read with the read-only access
- **WHEN** a valid run is made and `tofu plan` exits 2
- **THEN** `gs://example-state/outputs/0-bootstrap.json` is read with the access of `tackler-resman-ro@example-seed.iam.gserviceaccount.com`, not the job's own sign-in

#### Scenario: The handed-on object can't be read
- **WHEN** a valid run is made but reading `gs://example-state/outputs/0-bootstrap.json` fails for a reason other than it being missing (for example access is denied)
- **THEN** it stops with a message that contains `gs://example-state/outputs/0-bootstrap.json` and the error
- **AND** it runs no `tofu plan`
