## Why

Tackler's stages keep their state in the old bucket, under a prefix per stage, read and written
by the `tackler-<stage>-ro`/`-rw` accounts. FAST's places (`iac-org-state`, the managed folders
in `iac-stage-state`) and the `iac-*` accounts are live (tackler#172) but unused: nothing can
move a stage's state there. Plan and Apply need a sealed move, so no state is moved by hand.
tackler#173, under tackler#153.

## What Changes

- A stage may name its state place in a committed file `tofu/<stage>/state-place.json`: the
  bucket (by its `tackler-role` label in the seed project), the prefix and the accounts, and the
  place its state moves from. Without the file a stage keeps today's place.
- Plan of a stage whose state is still at the old place plans from there, as today, and seals
  the move (from, to, the old state's generation); the move alone makes the stage one to apply,
  and the run page says where the state moves.
- Apply of a sealed move, before its new plan, checks the old state hasn't changed, copies it
  unchanged (still encrypted with the stage's key) to the new place without overwriting, then
  plans and applies as the new place's accounts. A failed copy applies nothing and leaves the
  old state as it was. The old state is kept for the contract step (tackler#176).
- No stage gets a `state-place.json` here: no live effect.

Out of scope: folding stage 1 into stage 0 (tackler#175), renaming stage 2 (tackler#174), the
stage 0 grant that lets the plan and apply environments list the seed project's buckets (a
separate small change, needed before a stage moves), the `iac-*-ro` accounts' read roles, and
the bootstrap program.

## Capabilities

### New Capabilities

- `state-move`: "A stage names its state place", "Plan seals a move of the state", "Apply moves
  the state before it plans", "A move that can't be done safely applies nothing".

### Modified Capabilities

None. (The move's reads, the buckets' names and labels, are in `state-move`.)

## Impact

- `internal/stage` (Plan and Apply), `internal/planid` (the record holds the move), their tests,
  `tests/behaviour/stage/`.
- `CLAUDE.md`, `docs/design.md`.
- Live: none until a stage names a new place.
