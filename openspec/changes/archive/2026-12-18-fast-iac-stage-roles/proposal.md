## Why

FAST's read-write IaC accounts (`iac-org-rw`, `iac-pf-rw`, `iac-github-rw`) exist beside the
`tackler-*` ones but hold only their key and state places, so no stage can move to them yet.
Each needs the roles its stage's `tackler-*-rw` identity is configured with. Task tackler#203,
under tackler#172.

## What Changes

- Stage 0 grants each role configured under `stages:` in `config/gcp/org-setup/` also to the
  read-write IaC account that stands for that stage, on the same object (seed project,
  organization, `units` folder, billing account): `iac-org-rw` gets `bootstrap-rw`'s and
  `resman-rw`'s (stage 0 takes in stage 1 as FAST's `0-org-setup`, tackler#175), `iac-pf-rw`
  `project-factory-rw`'s, `iac-github-rw` `workloads-rw`'s (nothing in today's configuration).
- The roles stay in one place, under the `tackler-*` keys; an entry naming an `iac-*` account is
  still refused. The keys are renamed in the contract step (tackler#176). design.md.
- Read-only IaC accounts still get nothing beyond their key and state places.
- Not included: `tackler-workloads-rw`'s hand-written sign-in deploy grants (Artifact Registry
  push, Cloud Run deployer and lister, acting as `tackler-web`); the sign-in service becomes its
  own App (tackler#201).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-access`: adds "FAST's read-write IaC accounts hold their stages' configured roles";
  "FAST's IaC accounts hold only their key and state places" is replaced by "FAST's IaC accounts
  hold only their key, state places and stages' roles" (a read-write account also holds its
  stages' configured roles; scenario "A FAST account has no role beyond its state yet" becomes
  "A FAST account holds nothing else"); "Read-write identities keep main's access" is modified
  (scenario "Configured roles reach the read-write identities" counts the `tackler-*` grants
  only).

## Impact

- `tofu/0-bootstrap/access.tf` (the four `stage` grant resources), stage 0's tests,
  `docs/design.md` (Access), `docs/fast.md`.
- Live: the next Apply of stage 0 adds 23 grants and changes nothing that exists: `iac-org-rw`
  18 (8 on the seed project, 8 on the organization, 1 on the `units` folder, 1 on the billing
  account), `iac-pf-rw` 5 (4 on the `units` folder, 1 on the billing account), `iac-github-rw`
  none.
