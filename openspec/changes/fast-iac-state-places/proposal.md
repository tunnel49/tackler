## Why

Fabric FAST keeps each stage's state in its own place and lets only that stage's IaC accounts
reach it (FAST v61.0.0, `iac-0`'s `buckets`): `iac-org-state` for stage 0, a managed folder per
later stage in `iac-stage-state`, and `iac-outputs` for what the stages hand on. Tackler made
the three buckets (change `fast-state-buckets`) and the `iac-*` accounts (change
`fast-iac-accounts`) beside the old ones; neither has access yet. This is step 3 of tackler#172
(Task tackler#197), so that each stage can later move its state there (tackler#173).

## What Changes

- Stage 0 makes FAST's read-only custom role `storageViewer` (FAST's permissions) in the seed
  project, like Tackler's other custom roles; FAST makes it on the organization.
- `iac-org-state`: `iac-org-rw` gets `roles/storage.admin`, `iac-org-ro` `storageViewer`.
- `iac-stage-state`: stage 0 makes the managed folder `2-project-factory/`, where `iac-pf-rw`
  gets `roles/storage.admin` and `iac-pf-ro` `storageViewer`.
- `iac-outputs`: `iac-org-rw` and `iac-pf-rw` get `roles/storage.admin`, `iac-org-ro` and
  `iac-pf-ro` `storageViewer`.
- Not here: the GitHub stage's managed folder and any `iac-github-*` state access (its stage's
  name is chosen when it moves, tackler#174; it hands on and reads nothing), and each stage's
  roles beyond its state (the next step of #172). Nothing uses the new places yet.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-access`: "FAST's IaC accounts use only their stage's key" is replaced by "FAST's IaC accounts hold only their key and state places";
  added "FAST's IaC accounts reach their state places".
- `stage-code`: "Stage 0 makes FAST's three state buckets" no longer says no access is granted
  on them; added "Stage 0 makes FAST's read-only storage role and the project factory's managed
  folder".

## Impact

- `tofu/0-bootstrap/` (custom role, managed folder, grants), stage 0's tests (the grant address
  list grows), `docs/fast.md`, `docs/design.md`.
- Live: one Apply of stage 0 adds a custom role, a managed folder and eight grants. Nothing that
  exists changes.
