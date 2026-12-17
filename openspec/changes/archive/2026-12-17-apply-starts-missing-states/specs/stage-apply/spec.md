## ADDED Requirements

### Requirement: Stage 0's Apply starts a later stage's missing state
After stage `0-bootstrap` is applied, Apply SHALL start the empty state of each later stage
whose directory exists and that has no state: as that stage's read-write account, encrypted
with that stage's key (found on the key ring by its label), holding no resource. A state that
exists SHALL be left alone. The run page SHALL name each state started. Apply of any other
stage SHALL start no state.

#### Scenario: A later stage's missing state is started
- **WHEN** `stage apply 0-bootstrap` applies stage 0 and stage `2-workloads` has no state
- **THEN** the command exits 0, and OpenTofu, as `tackler-workloads-rw@example-seed.iam.gserviceaccount.com` with `key-2`, starts a state at the prefix `2-workloads` of `example-state` from a configuration with no resource
- **AND** the run page says the empty state of stage `2-workloads` was started

#### Scenario: An existing state is left alone
- **WHEN** `stage apply 0-bootstrap` applies stage 0 and every later stage has its state
- **THEN** the command exits 0, no later stage's read-write access is obtained, and OpenTofu runs nowhere but in `tofu/0-bootstrap/`

#### Scenario: Only stage 0's Apply starts a state
- **WHEN** a valid apply is made and stage `2-workloads` has no state
- **THEN** the command exits 0, and no state is started

### Requirement: A failed start is tried again, then stops the run
An attempt to start a state that fails SHALL be tried again after a wait, a few times; a start
that still fails SHALL stop the run with the upstream message, saying that stage 0 was applied.

#### Scenario: A failed start is tried again
- **WHEN** `stage apply 0-bootstrap` applies stage 0, stage `2-workloads` has no state, and its first attempt fails because `tackler-workloads-rw` can't be acted as yet
- **THEN** the command exits 0 and the state of `2-workloads` is started by a later attempt

#### Scenario: A start that keeps failing stops the run
- **WHEN** `stage apply 0-bootstrap` applies stage 0, stage `2-workloads` has no state, and every attempt to start it fails with `Error: Failed to get existing workspaces: googleapi: Error 403: denied`
- **THEN** the command exits 1, with a message that says stage 0 was applied, names stage `2-workloads` and contains `Error 403: denied`
