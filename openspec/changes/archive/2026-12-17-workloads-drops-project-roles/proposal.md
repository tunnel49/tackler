## Why

The unit projects moved to stage `2-project-factory` (tackler#171), whose read-write identity
holds the project roles on the folder `units` and the billing account and reads what stage 1
hands on. Stage `2-workloads`' identities still hold the same access from before the move:
access nothing uses any more (expand first, contract now).

## What Changes

- Stage 1 no longer grants `tackler-workloads-rw` the four unit roles on each unit folder; it
  grants nothing, and no longer needs the input `seed_project`.
- Stage 0 no longer gives `tackler-workloads-rw` `roles/billing.user` on the billing account
  (`config/gcp/org-setup/billing-accounts/default.yaml`), nor `tackler-workloads-ro`/`-rw` the
  read of `outputs/` in the state bucket.

## Capabilities

### Modified Capabilities

- `stage-access`: only stage `2-project-factory`'s identities read the handed-on values.
- `unit-folders`: stage 1 grants nothing.

## Impact

- `tofu/0-bootstrap/access.tf`, `config/gcp/org-setup/billing-accounts/default.yaml`,
  `tofu/1-resman/`, the stage tests.
- Live: stage 0 removes three grants (one Apply), then stage 1 removes four grants on the unit
  folder `weave` (the next Apply). No unit project exists, so nothing loses access it uses.
