## Why

Stage `2-project-factory` will make the unit projects in the unit folders, whose IDs stage 1
hands on in `outputs/1-resman.json` (tackler#171). Its identities need the same read of the
handed-on values stage `2-workloads`' identities have. Adding the grant now also gives stage 0 a
change, so its Apply starts the new stage's empty state, which Apply 50035017280 missed.

## What Changes

- Stage 0 lets `tackler-project-factory-ro` and `tackler-project-factory-rw` read the objects
  under `outputs/` in the state bucket, as `tackler-workloads-ro`/`-rw` do. Stage 2-workloads'
  read stays until the unit projects have moved (expand first, contract later).
- Apply takes gcloud's `not found: 404` answer for a missing object as missing, so stage 0's
  Apply starts a later stage's missing state, and Plan says a stage has no state yet (a fix of
  existing behaviour; regression tests with gcloud's real answer).

## Capabilities

### Modified Capabilities

- `stage-access`: both stage 2 identities read what stage 1 hands on.

## Impact

- `tofu/0-bootstrap/access.tf`, `internal/stage` (missing-object check).
- Live: stage 0 adds two grants; its Apply starts `2-project-factory`'s state.
