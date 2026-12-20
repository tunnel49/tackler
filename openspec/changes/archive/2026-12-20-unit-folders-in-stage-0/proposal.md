## Why

FAST (v61.0.0) has one stage, `0-org-setup`, where Tackler has two: stage 0 and stage 1
(`1-resman`), which only makes the unit folders. Folding stage 1 into stage 0 (tackler#175) starts
with the unit folders changing owner. Task tackler#225.

## What Changes

- Stage 0 makes one folder for each unit in `config/gcp/project-factory/`, inside `units`,
  never destroyed by a plan, and hands their IDs on beside the `units` folder's, in
  `outputs/0-bootstrap.json` (`{"units":{<unit>:<id>},"units_folder":<id>}`).
- The live folder `weave` is adopted by stage 0 with an `import` block in
  `tofu/0-bootstrap/maintenance.tf` and its description (spec `stage-import`), from the live
  values.
- Stage 1 makes no folder. It lets its folders go with a `removed` block (`destroy = false`) and
  keeps writing `outputs/1-resman.json`, now from what stage 0 hands on, so the project factory
  stage doesn't change in this step.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `unit-folders`: removes "Stage 1 makes a folder for each unit"; adds "Stage 0 makes a folder
  for each unit" and "Stage 1 makes no folder and lets its folders go"; modifies "Stage 1 hands
  the unit folders on to stage 2" (from what stage 0 hands on) and "A plan never deletes a unit
  folder" (stage 0's plan).
- `stage-code`: modifies "Stage 0 hands on the `units` folder's ID", renamed "Stage 0 hands on
  the `units` folder's and the unit folders' IDs".

## Impact

- `tofu/0-bootstrap/` (organization.tf, maintenance.tf, imports/), `tofu/1-resman/` (units.tf,
  maintenance.tf), their stage tests.
- `docs/design.md`, `docs/bootstrap.md`.
- Live, two Applies: stage 0 imports `google_folder.unit["weave"]` and updates
  `outputs/0-bootstrap.json`; then stage 1 forgets its folder, its handed-on object unchanged.
  The folder itself is never changed.
