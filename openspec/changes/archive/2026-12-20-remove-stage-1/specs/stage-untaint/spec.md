## MODIFIED Requirements

### Requirement: The untaint inputs are checked before anything is called
Before using any stage the run SHALL check the untaint inputs with its other settings and SHALL
stop when the stage is not a known stage, an address is not one literal resource address or is
given twice, or addresses are given without a stage or a stage without addresses.

#### Scenario: Unknown stage to untaint in
- **WHEN** an untaint run is made with the stage `3-nothing`, again with `resman`, and again with `1-resman` (folded into stage 0)
- **THEN** it stops with a message that contains `unknown stage` and the stage given
- **AND** it uses no stage and leaves no `sealed-plan/`, even when `sealed-plan/plan-meta.json` existed before the run

#### Scenario: Not a resource address
- **WHEN** an untaint run is made with the addresses `google_cloud_run_v2_service`, `data.google_storage_bucket_object_content.handed_on`, `module.labels`, `module.labels.github_label.this[*]` or `-lock=false`
- **THEN** it stops with a message that contains `is not a resource address` and the value given
- **AND** it uses no stage

#### Scenario: An address given twice
- **WHEN** an untaint run is made with the addresses `google_cloud_run_v2_service.tackler google_cloud_run_v2_service.tackler`
- **THEN** it stops with a message that contains `google_cloud_run_v2_service.tackler` and `given twice`
- **AND** it uses no stage

#### Scenario: A stage without addresses or addresses without a stage
- **WHEN** a valid run is made with the stage `2-workloads` and no addresses, and again with the address `google_cloud_run_v2_service.tackler` and the stage unset, empty or `none`
- **THEN** each time it stops with a message that contains `needs both a stage and the addresses to untaint`
- **AND** it uses no stage

#### Scenario: The untaint inputs can't add lines to the log
- **WHEN** an untaint run is made with an address made of `x`, a line break and `::warning::injected`
- **THEN** it stops, stderr holds exactly one line, and no line of stdout or stderr starts with `::warning::`

### Requirement: The Plan workflow passes the untaint inputs through the environment
`.github/workflows/plan.yaml` SHALL, when started by hand, take two optional inputs, the stage to
untaint in (a choice) and the addresses (a string), and SHALL give them to `stage plan-run` only
through `env:`, never in a shell line.

#### Scenario: Plan's untaint inputs
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** `workflow_dispatch` holds exactly two inputs, named as design.md (Decision 3) says, neither required: the stage, a `choice` of `none`, `0-bootstrap`, `2-project-factory` and `2-workloads` with default `none`, and the addresses, a `string` with an empty default

#### Scenario: The untaint inputs never reach a shell line
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** no step's `run:` contains `${{`, and the step that runs `stage plan-run` gets both untaint inputs through `env:` from `inputs.`, as the settings design.md (Decision 3) names
