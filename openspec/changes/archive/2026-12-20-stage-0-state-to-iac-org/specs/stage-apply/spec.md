## MODIFIED Requirements

### Requirement: Stage 0's Apply starts a later stage's missing state
After stage `0-bootstrap` is applied, Apply SHALL start the empty state of each later stage
whose directory exists and that has no state: as that stage's read-write account, encrypted
with that stage's key (found on the key ring by its label), holding no resource. A state that
exists SHALL be left alone. The run page SHALL name each state started. Apply of any other stage SHALL start no
state.

#### Scenario: A later stage's missing state is started
- **WHEN** `stage apply 0-bootstrap` applies stage 0 and stage `2-workloads` has no state
- **THEN** the command exits 0, and OpenTofu, as `tackler-workloads-rw@example-seed.iam.gserviceaccount.com` with `key-2`, starts a state at the prefix `2-workloads` of `example-state` from a configuration with no resource
- **AND** the run page says the empty state of stage `2-workloads` was started

#### Scenario: An existing state is left alone
- **WHEN** `stage apply 0-bootstrap` applies stage 0 and every later stage has its state
- **THEN** the command exits 0, no state is started, and OpenTofu runs nowhere but in `tofu/0-bootstrap/`

#### Scenario: Only stage 0's Apply starts a state
- **WHEN** a valid apply is made and stage `2-workloads` has no state
- **THEN** the command exits 0, and no state is started

## ADDED Requirements

### Requirement: A later stage's state is looked for and started at its own place
Stage 0's Apply SHALL look for a later stage's state, and start a missing one, at the place the
stage names (spec `state-move`), as that stage's read-write account, not with stage 0's access.
A state still at the place the stage moves from SHALL count as its state.

#### Scenario: A later stage's missing state is started at its own place
- **WHEN** `stage apply 0-bootstrap` applies stage 0, stage `2-project-factory`'s `state-place.json` names the bucket labelled `iac-stage-state`, prefix `2-project-factory` and accounts `iac-pf`, with no `from`, and it has no state there
- **THEN** the command exits 0, whether the state exists is read as `iac-pf-rw@example-seed.iam.gserviceaccount.com`, and OpenTofu, as that account, starts a state at the prefix `2-project-factory` of that bucket

#### Scenario: A state still at the place it moves from is left alone
- **WHEN** `stage apply 0-bootstrap` applies stage 0, and stage `2-project-factory` has no state at the place its `state-place.json` names but has one at its `from` place
- **THEN** the command exits 0 and no state is started

#### Scenario: Stage 0 at its own place finds the later stages' states
- **WHEN** `stage apply 0-bootstrap` applies stage 0 whose `state-place.json` names the bucket labelled `iac-org-state` and accounts `iac-org`, and every later stage has its state
- **THEN** the command exits 0, no later stage's state is read as `iac-org-rw`, and no state is started
