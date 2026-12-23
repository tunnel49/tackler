## Why

Stage 0 writes what it hands on to FAST's bucket `iac-outputs` as
`tfvars/0-org-setup.auto.tfvars.json` (tackler#241). The project factory still reads
`outputs/0-bootstrap.json` in the old state bucket: the stage command checks it exists before
planning, and the stage's data source reads it. Both move to the new object, so the old one can
go in the contract step (tackler#176). Task tackler#262, under tackler#175.

## What Changes

- A new input, `outputs_bucket`: a stage that declares it gets the name of the seed project's
  bucket labelled `tackler-role=iac-outputs`, found as Plan and Apply find a state place's bucket
  (one listing with the job's own sign-in). A caller's own value never reaches OpenTofu.
- `stage plan 2-project-factory` checks `tfvars/0-org-setup.auto.tfvars.json` in that bucket,
  with the stage's read-only access, instead of `outputs/0-bootstrap.json`.
- `tofu/2-project-factory/` declares `outputs_bucket` instead of `state_bucket`, and its one data
  source reads `tfvars/0-org-setup.auto.tfvars.json` from it. Same content, so no change in its
  plan.
- unit-projects' Purpose names the new object (text only).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-plan`: the handed-on object's place; the input `outputs_bucket`.
- `stage-apply`: Apply gives `outputs_bucket` as Plan does.
- `stage-code`: the project factory's one data source reads the new object.
- `unit-projects`: a unit is handed on in the new object.

## Impact

- `internal/stage` (place.go, stage.go, apply.go, env.go), `tofu/2-project-factory/`, its stage
  tests, the stage command's behaviour tests, `docs/design.md`, `CLAUDE.md`.
- Live: no change in any stage's plan; the project factory reads the same values from the new
  object.
