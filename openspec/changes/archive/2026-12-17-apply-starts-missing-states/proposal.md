## Why

Plan refuses a stage that has no state yet, because `tofu init` with the gcs backend would
write one, and Plan creates nothing. Only the bootstrap run starts the later stages' empty
states, once, for a new organization. A stage added later (the project-factory stage,
tackler#171, part of tackler#153) has no way to get its state in the live organization, so
Plan would stop at it forever. Stage 0's Apply makes the new stage's key and accounts, so that
Apply is where its state can start.

## What Changes

- After stage 0 is applied, Apply starts the empty state of each later stage that has none:
  as that stage's own read-write account, with that stage's key, the way the bootstrap run
  starts one (a configuration with no resource, applied with the gcs backend at the stage's
  prefix).
- A state that exists is left alone; whether it exists is read with stage 0's own access.
- An attempt that fails is tried again after a wait (the stage's account and key may be
  minutes old: Google's access changes take time to reach every service); a start that still
  fails stops the run with the upstream message, saying stage 0 was applied.
- The run page says which states were started.
- Apply of any other stage starts nothing. Plan doesn't change.

## Capabilities

### Modified Capabilities

- `stage-apply`: stage 0's Apply starts a later stage's missing state.

## Impact

`internal/stage` (apply), Apply's behaviour tests, `internal/testsupport/fakecli` (a rule that
answers only a number of times, for the retry), `docs/design.md`, `CLAUDE.md`. Refs tackler#171.
