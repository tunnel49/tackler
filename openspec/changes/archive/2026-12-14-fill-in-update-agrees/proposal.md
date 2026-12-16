## Why

Stage 2's Cloud Run service `tackler` was created by an Apply that failed to read it back, so its
state lacks every value Google fills in. Plan reads only the state, so it seals an update that
only fills those values in ("known after apply"). Apply plans against the live service, sees
they are already there and proposes no change, so the plans never agree and nothing ever writes
the read-back values into the state (Apply run 49326594359, Plan run 49327904827). This is a
production failure (tackler#128, #136).

## What Changes

- Apply's comparison counts an update that changes nothing but values known only after apply
  as no change. Apply then applies its own plan, which writes the values it read into the state.
- An update that also changes a value the code sets still counts as a change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-apply`: adds requirement "An update that only fills in computed values is no change".

## Impact

`internal/stage/compare.go`, its tests, `tests/behaviour/stage/apply_test.go`. Plan's access is
unchanged: it still reads only the state.
