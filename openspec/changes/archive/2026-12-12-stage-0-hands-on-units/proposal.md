## Why

Stage 1 (request 7) needs the ID of the folder `units`, which stage 0 now makes (PR 55), so the
ID exists only after stage 0's first Apply. Plan may not look it up (it reads nothing live), and
main's way, a person copying the ID into a repository variable, is a manual step. So stage 0
hands the ID on through the state bucket, the way stage 1 hands unit folders on to stage 2.

This widens a rule the owner accepted in review ("stage 1's read-only identity does not read the
handed-on values"; spec `stage-access`, "Earlier read-only identities don't read the handed-on
values"). It was accepted while the folder ID was a setting. **Owner to decide now**; the
recommended option is this change (one small non-secret object, no manual step). The other
option is main's repository variable.

## What Changes

- Stage 0, when applied, writes one non-secret object to the state bucket,
  `outputs/0-bootstrap.json` (named as main names stage 1's `outputs/1-resman.json`), holding
  the `units` folder's ID.
- `tackler-bootstrap-rw` may write that object and nothing else under `outputs/`.
- `tackler-resman-ro` may read that object and nothing else under `outputs/` (not what stage 1
  hands on, never another stage's state). Grants one member at a time, tested with stand-in
  providers.
- `stage plan 1-resman` stops, saying so, when stage 0 has handed nothing on yet; it reads that
  object besides its own state.
- Not in the bootstrap set: the folder `units` isn't either, so the first Plan and Apply of
  stage 0 after the bootstrap write it. Stage 1 itself (its folders, its own hand-on to stage 2)
  is the rest of request 7.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-access`: modifies "A read-only identity reaches only its own stage's state" and "Only
  stage 2's read-only identity reads the values stage 1 hands on"; adds "Stage 0 hands on to
  stage 1 alone".
- `stage-code`: adds "Stage 0 hands on the `units` folder's ID".
- `stage-plan`: modifies "The plan reads nothing but its own stage's state and the names of the
  keys"; adds "Stage 1 is not planned before stage 0 has handed on".

## Impact

- `tofu/0-bootstrap/` (one bucket object, two conditioned bucket grants) and the stage tests'
  list of grant addresses; `internal/stage` (the check before stage 1's plan) and its fakes.
- On an organization where stage 0 was applied before this change, stage 0 shows a change first;
  a Plan run stops there, and stage 1 is planned in the run after its Apply.
- `docs/design.md`, `docs/bootstrap.md`, `CLAUDE.md`.
