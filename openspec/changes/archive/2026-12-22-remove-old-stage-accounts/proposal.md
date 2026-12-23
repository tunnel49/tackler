## Why

Stages `0-org-setup` and `2-project-factory` run as FAST's accounts (`iac-org-*`, `iac-pf-*`)
from FAST's state places, and stage 1 is gone. Stage 0 still makes main's accounts for them
(`tackler-bootstrap-*`, `tackler-resman-*`, `tackler-project-factory-*`), with their
organization-wide roles, and still hands on `outputs/0-bootstrap.json` in the old state bucket.
Nothing uses them. Issue: tackler#280, a step of tackler#176.

## What Changes

- Stage 0 makes only `tackler-workloads-ro` and `-rw` of main's accounts, which stage
  `2-workloads` runs as until tackler#174. The other six go with every grant that names them.
- The configuration's `stages:` keys take the names of FAST's read-write accounts (`iac-org-rw`,
  `iac-pf-rw`, `iac-github-rw`). Their live grants keep their addresses, so no plan touches them.
- Stage 0 no longer writes `outputs/0-bootstrap.json`, and no one gets access under `outputs/` in
  the old state bucket. `tfvars/0-org-setup.auto.tfvars.json` in `iac-outputs` is what it hands on.
- `state-place.json` of the two stages no longer names the place their state came from.

## Capabilities

### New Capabilities

### Modified Capabilities
- `stage-access`: the requirements on the removed accounts go; those on what stage 0's
  read-write account may do name `iac-org-rw`.
- `stage-code`: stage 0 makes two of main's accounts and hands on one object.
- `signin-service`: the image repository waits for `iac-org-rw`'s role.

## Impact

`tofu/0-org-setup/`, `tofu/2-project-factory/state-place.json`, `config/gcp/`, the stage tests,
docs. Apply deletes six service accounts, their grants and one object: a deleted account can be
restored for 30 days, not after. Left for later steps of tackler#176: `tackler-workloads-*`, the
old state objects, `outputs/1-resman.json` and stage 1's state key.
