## MODIFIED Requirements

### Requirement: Stage 0 is given the names of its keys
When the stage is `0-bootstrap`, OpenTofu SHALL get stage 0's inputs `state_keys` and `app_keys`
from the key ring's listing: each stage's and each App's key name (the last part of its resource
name), found by its label. A later stage's missing state key SHALL be left out of `state_keys`
(stage 0 names it, spec `stage-code`); any other missing key, or a doubled key, SHALL stop the
command. Other stages SHALL get neither input.

#### Scenario: Stage 0 gets its key names from the ring
- **WHEN** `stage plan 0-bootstrap` is run with valid settings and `tofu/0-bootstrap/` exists
- **THEN** OpenTofu gets `state_keys` = `{"0-bootstrap" = "key-0", "1-resman" = "key-1", "2-workloads" = "key-2"}` and `app_keys` = `{"readonly" = "app-readonly", "repos" = "app-repos", "labels" = "app-labels", "planning" = "app-planning"}`, and its encryption uses `…/cryptoKeys/key-0`

#### Scenario: A key stage 0 names is missing
- **WHEN** `stage plan 0-bootstrap` is run with valid settings but the key ring holds no key labelled `tackler-role=app-planning`, and again none labelled `tackler-role=state-0-bootstrap`
- **THEN** it stops with a message that contains `tackler-role=app-planning` (the first time) or `tackler-role=state-0-bootstrap` (the second)
- **AND** the read-only access of `tackler-bootstrap-ro@example-seed.iam.gserviceaccount.com` is not obtained and it calls no `tofu`

#### Scenario: A later stage's missing key is left out
- **WHEN** `stage plan 0-bootstrap` is run with valid settings but the key ring holds no key labelled `tackler-role=state-2-workloads`
- **THEN** the command exits 0, and OpenTofu gets `state_keys` = `{"0-bootstrap" = "key-0", "1-resman" = "key-1"}` and the four App keys

#### Scenario: A doubled key stops it
- **WHEN** `stage plan 0-bootstrap` is run with valid settings but the key ring holds two keys labelled `tackler-role=state-2-workloads`, `key-2` and `key-2b`
- **THEN** it stops with a message that contains `2 keys labelled tackler-role=state-2-workloads`, `key-2` and `key-2b`, and it calls no `tofu`

#### Scenario: A caller's key inputs are replaced
- **WHEN** `stage plan 0-bootstrap` is run with valid settings and `TF_VAR_state_keys` and `TF_VAR_app_keys` set to other maps in its environment
- **THEN** OpenTofu gets the inputs found on the ring, not the caller's

#### Scenario: Other stages need and get no other key
- **WHEN** a valid run is made in which the key ring holds only `key-1`, labelled `tackler-role=state-1-resman`, and `TF_VAR_state_keys` and `TF_VAR_app_keys` are set in its environment
- **THEN** the command exits 0, and OpenTofu gets neither input
