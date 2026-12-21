## MODIFIED Requirements

### Requirement: Stages before the named stage must have no changes
The run SHALL plan the stages before the stage named to untaint in as it plans every stage, and
when one of them has changes it SHALL stop, naming that stage, so that no earlier stage is sealed
in place of the untaint.

#### Scenario: An earlier stage has changes
- **WHEN** an untaint run is made and stage `2-project-factory` has changes, and `sealed-plan/plan-meta.json` exists before the run
- **THEN** it stops with a message that contains `can't untaint in stage 2-workloads before stage 2-project-factory is applied` and `Setup · Plan`
- **AND** stages `0-org-setup` and `2-project-factory` were planned, stage `2-workloads` is not used, and `sealed-plan/` does not exist afterwards

#### Scenario: Untaint in the first stage
- **WHEN** a valid run is made with the untaint inputs `0-org-setup` and `google_folder.units`, stage `0-org-setup`'s state holds `google_folder.units` tainted, and stage `2-project-factory` would have changes
- **THEN** the command exits 0, `GITHUB_OUTPUT` holds `stage=0-org-setup`, and stage `0-org-setup` is sealed
- **AND** stages `2-project-factory` and `2-workloads` are not used

#### Scenario: The run stops at the named stage
- **WHEN** a valid run is made with the untaint inputs `2-project-factory` and `google_folder.units`, stage `2-project-factory`'s state holds `google_folder.units` tainted, and no stage has other changes
- **THEN** the command exits 0, `GITHUB_OUTPUT` holds `stage=2-project-factory` and `changes=true`, and stage `2-project-factory` is sealed
- **AND** stage `2-workloads` is not used

### Requirement: The Plan workflow passes the untaint inputs through the environment
`.github/workflows/plan.yaml` SHALL, when started by hand, take two optional inputs, the stage to
untaint in (a choice) and the addresses (a string), and SHALL give them to `stage plan-run` only
through `env:`, never in a shell line.

#### Scenario: Plan's untaint inputs
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** `workflow_dispatch` holds exactly two inputs, named as design.md (Decision 3) says, neither required: the stage, a `choice` of `none`, `0-org-setup`, `2-project-factory` and `2-workloads` with default `none`, and the addresses, a `string` with an empty default

#### Scenario: The untaint inputs never reach a shell line
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** no step's `run:` contains `${{`, and the step that runs `stage plan-run` gets both untaint inputs through `env:` from `inputs.`, as the settings design.md (Decision 3) names
