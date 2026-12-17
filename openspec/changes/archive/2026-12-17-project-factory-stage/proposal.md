## Why

Unit projects get their own stage, `2-project-factory`, FAST's stage for projects (tackler#171,
part of tackler#153). Its accounts, state key and access to its own state are live (change
`project-factory-identities`). This change brings the stage in, still empty, so Plan and Apply
run it between `1-resman` and `2-workloads` and everything keeps working; the unit projects move
into it in the next change, with nothing live to move (no unit lists a project yet).

## What Changes

- A new stage directory `tofu/2-project-factory/`, holding no object yet: its OpenTofu version,
  the Google provider, its backend (prefix `2-project-factory`) and enforced encryption.
- Plan and Apply know the stage: the stage order is `0-bootstrap`, `1-resman`,
  `2-project-factory`, `2-workloads`; Plan's untaint choice lists it; a sealed plan may be of it.
- Its read-write account gets the roles it will make projects with, as configuration in FAST's
  dataset: on the folder `units` main's four unit roles (`projectCreator`, `projectIamAdmin`,
  `serviceUsageAdmin`, `folderViewer`, inherited by every unit folder), and `billing.user` on the
  billing account. Stage 2's account keeps its own until the move is done (expand first, contract
  later).
- So stage 0 has changes: its Apply then starts the new stage's empty state (change
  `apply-starts-missing-states`) before any Plan reaches it.
- The new-organization run names four state keys and starts the empty states of `1-resman`,
  `2-project-factory` and `2-workloads`.
- Kept difference from FAST (docs/fast.md): FAST gives its project factory `roles/owner`,
  `folderAdmin`, `projectCreator` and `tagUser` on its teams folder; Tackler keeps main's four
  narrower unit roles, which are what making a unit project needs.

## Capabilities

### Modified Capabilities

- `plan-run`: the stage order has `2-project-factory` after `1-resman`.
- `bootstrap-program`: the new-organization run starts the state of `2-project-factory` too and
  names four state keys.

## Impact

- `tofu/2-project-factory/` (new), `config/gcp/org-setup/folders/units/.config.yaml`,
  `config/gcp/org-setup/billing-accounts/default.yaml`.
- `internal/stage` (stage order), `internal/planid` (stages a seal may be of),
  `internal/bootstrap` (state keys, states started), `.github/workflows/plan.yaml` (untaint
  choice).
- Live: stage 0 adds five grants; its Apply starts the stage's empty state; the stage then plans
  no change.
