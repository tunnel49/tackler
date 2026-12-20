## Why

Stage 0 moves to FAST's place and accounts (tackler#175): its state to the bucket
`iac-org-state`, planned as `iac-org-ro` and applied as `iac-org-rw`, through the sealed state
move (spec `state-move`), as the project factory's state moved (tackler#222). `iac-org-rw` can
now do everything stage 0 does (tackler#234). Task tackler#236.

One part of Apply still assumes stage 0 runs as `tackler-bootstrap-rw` with every state in the
state bucket: after stage 0 is applied, it looks for each later stage's state with stage 0's own
access at `<state bucket>/<stage>/`, and starts a missing one there as `tackler-<name>-rw`.
`iac-org-rw` can't read the state bucket, so every stage 0 Apply after the move would stop with
"the state of stage 2-project-factory can't be read"; and the project factory's state is no
longer there.

## What Changes

- `tofu/0-bootstrap/state-place.json`: bucket `iac-org-state`, prefix `0-org-setup` (the
  stage's FAST name, so the rename to `0-org-setup` moves no state), accounts `iac-org`, from
  the state bucket's `0-bootstrap` as `tackler-bootstrap`. FAST keeps 0-org-setup's state at the
  bucket's root, with no prefix; a state place always has one, so this is a kept difference
  (`docs/fast.md`).
- Stage 0's Apply looks for each later stage's state at that stage's own place (its
  `state-place.json`, or the state bucket under its name), as that stage's own read-write
  account, and starts a missing one there, as that account. A stage whose state is still at the
  place it moves from has a state and is left alone.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-apply`: "Stage 0's Apply starts a later stage's missing state" looks for and starts a
  state at the stage's own place, as its own read-write account; a state at its `from` place
  counts.

## Impact

- `internal/stage/apply.go` (`startStates`, `startState`), `tests/behaviour/stage/`,
  `tofu/0-bootstrap/state-place.json`, `docs/design.md`, `docs/fast.md`.
- Live: the next Plan seals stage 0 with the state move only; its Apply copies the state, then
  plans and applies as `iac-org-rw` with no change. The old state stays until tackler#176.
