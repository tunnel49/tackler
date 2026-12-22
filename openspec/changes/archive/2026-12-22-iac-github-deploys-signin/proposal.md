## Why

Stage `2-workloads` moves to FAST's place and runs as `iac-github-ro`/`iac-github-rw`
(tackler#174). `iac-github-rw` already has its state place, its stage's state key and its
stage's configured roles, but not the four grants that let `tackler-workloads-rw` deploy the
sign-in service. Without them the first Apply of the moved stage would be refused. Task
tackler#290.

## What Changes

- Stage 0 grants `iac-github-rw` what `tackler-workloads-rw` holds for the sign-in service: push
  to the repository `tackler`, act as `tackler-web`, and the custom roles `tacklerRunDeployer`
  and `tacklerRunLister` on the seed project.
- `tackler-workloads-rw` keeps its grants until the contract step (tackler#176).
- Where the sign-in service belongs in the end (tackler#201) stays open: if it leaves the GitHub
  stage, these grants go with it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-access`: "Stage 2's read-write identity deploys the sign-in service" covers
  `iac-github-rw` too; "FAST's IaC accounts hold only their key, state places and stages' roles"
  and "The read-write IaC accounts hold their configured roles" allow it these grants.

## Impact

- `tofu/0-org-setup/access.tf`, stage 0's tests and their address list, `docs/design.md`,
  `docs/fast.md`.
- Live: the next Apply of stage 0 adds four grants and changes nothing that exists.
