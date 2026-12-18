## MODIFIED Requirements

### Requirement: The plan reads nothing but its own stage's state and the names of the keys
The command SHALL read, in Google Cloud, only its own stage's state object (its generation, and
the state OpenTofu reads through the stage's backend), the object the previous stage hands on, the key
ring's keys with their labels, for `2-workloads` the App keys' version states, and what spec
`state-move` lets a stage read. It SHALL read nothing else: no key material, no other object of
the ring, no bucket setting, no other state.

#### Scenario: Only the stage's own state is read
- **WHEN** a valid run is made and `tofu plan` exits 2
- **THEN** the only state read is `gs://example-state/1-resman/default.tfstate`, and OpenTofu is run only in `tofu/1-resman/`, with its backend in bucket `example-state` under prefix `1-resman`
- **AND** the only other object of the bucket read is `gs://example-state/outputs/0-bootstrap.json`
- **AND** the only Cloud KMS read is one listing of the keys of `projects/example-seed/locations/europe-north1/keyRings/example-ring`, and nothing that is run reads a key's versions, the bucket's settings or another stage's state

#### Scenario: Another stage's state is not read
- **WHEN** `stage plan 2-project-factory` is run with valid settings and `tofu/2-project-factory/` exists
- **THEN** the only state read is `gs://example-state/2-project-factory/default.tfstate`, and no state or prefix of stage `1-resman` is read (`gs://example-state/1-resman/…`)
- **AND** the only other object of the bucket read is `gs://example-state/outputs/1-resman.json`, so `gs://example-state/outputs/0-bootstrap.json` is not read

#### Scenario: Stage 2 reads only the App keys' versions
- **WHEN** `stage plan 2-workloads` is run with valid settings and `tofu/2-workloads/` exists
- **THEN** the only Cloud KMS reads are one listing of the key ring's keys and one listing of the versions of each of `app-readonly`, `app-repos`, `app-labels` and `app-planning`, made with the job's own sign-in
- **AND** no state key's versions are read, no key's material or public key is read, and nothing is signed
