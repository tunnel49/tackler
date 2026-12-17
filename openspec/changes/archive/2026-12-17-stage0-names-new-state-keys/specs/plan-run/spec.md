## MODIFIED Requirements

### Requirement: A later stage is not used before it is reached
A stage's directory, read-only access and state, and OpenTofu's use of its key, SHALL come only
when the run reaches that stage. Stage 0's own key and every App key SHALL be on the key ring
from the start; a later stage's key may be missing until stage 0 makes it (stage 0, planned
first, is given every key on the ring), and the run SHALL stop when it reaches that stage
without its key.

#### Scenario: Bootstrapping, stage 0 has changes and the later stages don't exist yet
- **WHEN** a valid run is made with `tofu/1-resman/` and `tofu/2-workloads/` missing, and stage `0-bootstrap` has changes
- **THEN** the command exits 0 and only stage `0-bootstrap` is planned
- **AND** stages `1-resman` and `2-workloads` are not used: their read-only access is not obtained, their state is not read, OpenTofu is not run in their directories, and no `tofu` call's encryption uses `key-1` or `key-2`

#### Scenario: A key is missing from the ring
- **WHEN** a valid run is made but the key ring holds no key labelled `tackler-role=app-planning`
- **THEN** it stops with a message that contains `tackler-role=app-planning`
- **AND** no stage is planned: stage `0-bootstrap`'s read-only access is not obtained, and stages `1-resman` and `2-workloads` are not used

#### Scenario: A later stage's key is not on the ring yet
- **WHEN** a valid run is made but the key ring holds no key labelled `tackler-role=state-2-workloads`, and again the same way with stage `0-bootstrap` having changes
- **THEN** the first time it stops with a message that contains `tackler-role=state-2-workloads`, stages `0-bootstrap` and `1-resman` were planned, and stage `2-workloads`'s read-only access and state are not used
- **AND** the second time it exits 0 with stage `0-bootstrap` sealed, and stages `1-resman` and `2-workloads` are not used

#### Scenario: A key is doubled on the ring
- **WHEN** a valid run is made but the key ring holds two keys labelled `tackler-role=state-1-resman`, `key-1` and `key-1b`
- **THEN** it stops with a message that contains `2 keys labelled tackler-role=state-1-resman`
- **AND** no stage is planned, and stages `1-resman` and `2-workloads` are not used

#### Scenario: A reached stage's directory is missing
- **WHEN** a valid run is made with `tofu/2-workloads/` missing
- **THEN** it stops with a message `unknown stage 2-workloads`
- **AND** stages `0-bootstrap` and `1-resman` were planned, and stage `2-workloads`'s read-only access, key and state are not used
