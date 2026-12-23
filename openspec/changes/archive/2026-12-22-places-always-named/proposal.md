## Why

Every stage names its state place in `state-place.json`, and none is in the old state bucket. The
code still falls back to that bucket for a stage with no such file, as the accounts
`tackler-<name>-ro`/`-rw`, which are gone. Issue: tackler#316, a step of tackler#176.

## What Changes

- A stage with no `state-place.json` stops Plan and Apply before any call, with a message that
  names the file; the bootstrap program stops before it changes anything.
- A place's bucket is always found by its `tackler-role` label; no label stands for `STATE_BUCKET`.

`STATE_BUCKET` stays a setting only because stage 0 still declares the bucket (`state_bucket`); it
goes with the bucket (tackler#317).

## Capabilities

### New Capabilities

### Modified Capabilities
- `state-move`: every stage names its state place.
- `bootstrap-program`: the other stages' states start only at places they name.
- `plan-run`, `stage-plan`, `stage-apply`: the account a stage is planned or applied as is the one
  its place names, not one made from the stage's name.

## Impact

`internal/stage`, `internal/bootstrap`, their tests' stages (each now names its place), docs.
Nothing live changes: all three stages name their places. No Apply.
