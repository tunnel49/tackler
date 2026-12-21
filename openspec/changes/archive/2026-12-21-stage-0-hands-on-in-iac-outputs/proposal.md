## Why

Stage 0 hands on the `units` folder's and the unit folders' IDs as `outputs/0-bootstrap.json` in
the old state bucket. FAST's `0-org-setup` writes what it hands on to the bucket `iac-outputs`,
as `tfvars/0-org-setup.auto.tfvars.json` (FAST v61.0.0, `output-files.tf`), and its
`iac-0.yaml` lets `iac-org-rw` write that bucket and `iac-org-ro` read it. Stage 0 now runs as
`iac-org-rw` (tackler#236), so it can take FAST's place for what it hands on. Task tackler#241,
under tackler#175.

## What Changes

- Stage 0 also writes the same values to `iac-outputs`, as `tfvars/0-org-setup.auto.tfvars.json`.
  The content keeps Tackler's keys (`units_folder`, `units`), not FAST's `folder_ids`: the
  project factory reads those keys, and renaming them is not part of a move (`docs/fast.md`).
- `iac-org-rw` holds `roles/storage.objectUser` on `iac-outputs` and `iac-org-ro`
  `roles/storage.objectViewer`, as FAST grants them (objects only, not FAST's `storage.admin`,
  as for the state places).
- The old object stays until the contract step (tackler#176); the project factory switches to
  the new one in its own Task.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-code`: stage 0 hands on its values in `iac-outputs` too.
- `stage-access`: stage 0's IaC accounts reach `iac-outputs`; only they and the project
  factory's accounts do.

## Impact

- `tofu/0-bootstrap/organization.tf`, `access.tf`, stage 0's tests, `docs/design.md`,
  `docs/fast.md`.
- Live: stage 0 adds one object and two grants. `iac-org-rw` already writes the seed project's
  buckets (its `roles/storage.admin` there), so the Apply doesn't wait on the new grant.
