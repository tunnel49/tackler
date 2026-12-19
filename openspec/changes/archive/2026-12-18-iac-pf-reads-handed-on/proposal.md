## Why

The project factory stage reads what stage 1 hands on, `outputs/1-resman.json` in the state
bucket: Plan checks it is there and the stage's data source reads it, as the stage's read-only
account, and Apply's new plan reads it as the read-write one. Only the
`tackler-project-factory-*` accounts may read `outputs/`. Once the stage's state moves to its
FAST place (spec `state-move`), it runs as `iac-pf-ro` and `iac-pf-rw`, which can't read it,
so its Plan would fail. Task tackler#219, under tackler#173.

Nothing else is missing for FAST's read-only accounts: read-only accounts hold their state only
(Plan never refreshes), and the `iac-*-ro` ones already match the `tackler-*-ro` ones there.

## What Changes

- Stage 0 gives `iac-pf-ro` and `iac-pf-rw` `roles/storage.objectViewer` on the objects under
  `outputs/` in the state bucket, with the same condition as the `tackler-project-factory-*`
  accounts' grant. No other IaC account gets a grant on the state bucket.
- When stage 1 folds into stage 0 (tackler#175) the handed-on value moves to `iac-outputs`, and
  the contract step (tackler#176) drops these grants with the old bucket.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-access`: "Only stage 2's read-only identity reads the values stage 1 hands on" also
  names `iac-pf-ro` (and `iac-pf-rw`); "FAST's IaC accounts hold only their key, state places and
  stages' roles" allows the project factory's accounts their read of `outputs/` in the state
  bucket (scenario "A FAST account holds nothing else").

## Impact

- `tofu/0-bootstrap/access.tf` (the `outputs` grant), stage 0's tests, `docs/design.md` (Access).
- Live: the next Apply of stage 0 adds 2 grants and changes nothing that exists.
