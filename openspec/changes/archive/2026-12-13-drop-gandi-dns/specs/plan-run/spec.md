## MODIFIED Requirements

### Requirement: Stages are planned in order and the run stops at the first with changes
The run SHALL plan the stages in the order `0-bootstrap`, `1-resman`, `2-workloads`, each as
`stage plan <stage>` plans it, and SHALL use no stage after the first stage whose plan has
changes.

#### Scenario: Planning stops at the first stage with changes
- **WHEN** a valid run is made and stage `1-resman` has changes
- **THEN** stage `0-bootstrap` is planned, then stage `1-resman`
- **AND** stage `2-workloads` is not used

#### Scenario: All stages are planned when none has changes
- **WHEN** a valid run is made and no stage has changes
- **THEN** stages `0-bootstrap`, `1-resman` and `2-workloads` are planned, in that order

#### Scenario: Each stage is planned with its own key
- **WHEN** a valid run is made and no stage has changes
- **THEN** each stage `<n>-<name>`'s state and plan are encrypted with its own key, the one labelled `tackler-role=state-<n>-<name>` on the key ring (`…/key-<n>`), as `stage-plan` encrypts them, and with no other stage's key
- **AND** only stage `0-bootstrap` is given the inputs `state_keys` and `app_keys`, as `stage-plan` gives them

#### Scenario: The stopping stage keeps its saved plan and no other does
- **WHEN** a valid run is made, stage `1-resman` has changes, and `tofu/0-bootstrap/plan.tfplan` and `tofu/2-workloads/plan.tfplan` exist before the run
- **THEN** afterwards `tofu/1-resman/plan.tfplan` exists and neither `tofu/0-bootstrap/plan.tfplan` nor `tofu/2-workloads/plan.tfplan` does

#### Scenario: Stage 2 is planned from its state alone
- **WHEN** a valid run is made, stage `2-workloads` has changes, and a GitHub App token (`ghs_example`) and a GitHub token (`ghs_ambient`) are in the run's environment
- **THEN** stage `2-workloads` is planned with the placeholder `none` as every module's GitHub token
- **AND** none of `ghs_example` and `ghs_ambient` reaches OpenTofu

