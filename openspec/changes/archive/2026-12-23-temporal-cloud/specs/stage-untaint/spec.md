## MODIFIED Requirements

### Requirement: The Plan workflow passes the untaint inputs through the environment
`.github/workflows/plan.yaml` SHALL, when started by hand, take two optional inputs, the stage to
untaint in (a choice) and the addresses (a string), and SHALL give them to `stage plan-run` only
through `env:`, never in a shell line.

#### Scenario: Plan's untaint inputs
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** `workflow_dispatch` holds exactly two inputs, named as design.md (Decision 3) says, neither required: the stage, a `choice` of `none`, `0-org-setup`, `2-project-factory`, `2-github` and `3-weave` with default `none`, and the addresses, a `string` with an empty default

#### Scenario: The untaint inputs never reach a shell line
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** no step's `run:` contains `${{`, and the step that runs `stage plan-run` gets both untaint inputs through `env:` from `inputs.`, as the settings design.md (Decision 3) names
