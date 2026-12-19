## Why

Apply 50494261166 (plan 50490817339:8a338714a36852dc, PR 218) made Loom's project, its APIs, key
ring and key, then stopped: `Permission 'iam.workloadIdentityPools.create' denied on
resource '//iam.googleapis.com/projects/t49-ja2hvq/locations/global'`. Stage 2-project-factory's
read-write identity owns the projects it creates, which covered Cloud KMS, but not workload
identity pools. The stage tests run against a stand-in Google that allows everything, and
nothing compared what the stage makes with the roles its identity holds. Refs tackler#213.

## What Changes

- A stage test reads every resource type in `tofu/2-project-factory/` and checks, against a
  table of the role each type needs, that `project-factory-rw`'s configured roles hold it. A
  type missing from the table fails the test, so a new type needs its role stated.
- `config/gcp/org-setup/folders/units/.config.yaml` gives `project-factory-rw` (and so
  `iac-pf-rw`, which mirrors it) `roles/iam.workloadIdentityPoolAdmin` and
  `roles/cloudkms.admin` on the folder `units`, inherited by each unit project: explicit roles
  instead of the creator's ownership.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-access`: adds "Stage 2-project-factory's read-write identity holds a role for
  everything its code makes".

## Impact

- `config/gcp/org-setup/folders/units/.config.yaml`, a stage 0 test, `docs/fast.md`,
  `docs/design.md`.
- Live: the next Plan stops at stage 0 with four grants (two roles each for `tackler-project-factory-rw`
  and `iac-pf-rw`); after its Apply, a Plan of 2-project-factory adds the pool, provider and the
  key's three grants that the failed Apply didn't reach.
