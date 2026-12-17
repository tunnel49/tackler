## Why

Stage 0 makes every stage's state key, but takes each key's name from the key ring's listing:
Plan and Apply find the key labelled `tackler-role=state-<stage>` and hand its name to stage 0.
A stage added after the bootstrap run has no key on the ring yet, so Plan stops (`no key
labelled tackler-role=state-<stage>`) and stage 0 can never make it. The project-factory stage
(tackler#171, part of tackler#153) is the first such stage. Key names are opaque and random by
design (spec `bootstrap-program`, docs/fast.md), so stage 0 has to pick the name itself.

## What Changes

- Stage 0 keeps a random name, `t49-` and six lowercase letters or digits, in its state for each
  stage's state key. A key the inputs name keeps that name; a key they don't name takes the
  random one. Nothing else is named anew.
- Plan and Apply hand stage 0 the state keys they find on the ring and leave out a later
  stage's key that isn't there yet, instead of stopping. Stage 0's own key and the App keys
  stay required; a doubled key still stops them.
- `state_keys` may leave out any stage but `0-bootstrap`.
- Live effect: stage 0's next Plan adds the three random names to its state (one per existing
  stage, unused while their keys exist). No Google Cloud object changes.

## Capabilities

### Modified Capabilities

- `stage-code`: stage 0 names a state key the inputs don't name with a kept random name.
- `stage-plan`: stage 0 is given the state keys found; a later stage's missing key is left out.
- `plan-run`: a later stage's key may be missing until stage 0 makes it; the run stops on reaching that stage without it.

## Impact

`tofu/0-bootstrap/` (seed.tf, variables.tf), `internal/stage` (key finding), stage 0 scenarios
and the stage text checks, `docs/design.md`, `CLAUDE.md`. Refs tackler#171.
