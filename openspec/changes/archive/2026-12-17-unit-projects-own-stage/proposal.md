## Why

Fabric FAST makes projects in its own stage, `2-project-factory` (tackler#171). That stage is
live with an empty state; the unit projects are still made by stage `2-workloads`, beside the
GitHub modules and the sign-in service. No unit project exists yet (main's unit lists none), so
the code can move with nothing to move in the state.

## What Changes

- The unit projects' code (`modules/unit`, `modules/project`, reading `outputs/1-resman.json`)
  moves from `tofu/2-workloads/` to `tofu/2-project-factory/`, unchanged but for its label
  `tackler-stage`, now `2-project-factory`. Stage `2-workloads` keeps the GitHub modules and the
  sign-in service and reads no handed-on value; its inputs `state_bucket` and
  `billing_account` go with the projects.
- Plan checks that stage 1 has handed on before planning `2-project-factory` (with
  `tackler-project-factory-ro`) instead of `2-workloads`.
- Stage `2-workloads`' roles on the unit folders and the billing account stay until a later
  change takes them away (expand first, contract later).

## Capabilities

### Modified Capabilities

- `unit-projects`: the projects' label names their stage, `2-project-factory`.
- `stage-plan`: the handed-on check and the handed-on read are `2-project-factory`'s.
- `stage-code`: the projects' code, and its read of `outputs/1-resman.json`, are under
  `tofu/2-project-factory/`.

## Impact

- `tofu/2-workloads/`, `tofu/2-project-factory/`, `internal/stage` (handed-on map), the stage
  tests.
- Live: no project exists, so neither stage's Plan has a project to change; stage 2-workloads'
  sign-in image is rebuilt because `internal/stage` changed (tackler#186).
