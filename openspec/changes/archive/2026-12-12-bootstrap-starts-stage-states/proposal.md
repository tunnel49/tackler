# Proposal

## Why

Plan plans a stage only when its state exists (spec `stage-plan`, "A stage with no state is not
planned"), and the read-only identities can't write a first state (spec `stage-access`). After the
new-organization run, only stage 0 has a state, so stages 1 and 2 could never be planned. The
owner decided: "the bootstrap stage should only create, then leave them alone to self manage."

## What Changes

- The new-organization run of `gcp-bootstrap` also makes sure stages `1-resman` and
  `2-workloads` each have a state in the state bucket, under the stage's own prefix and encrypted
  with that stage's own state key, readable the way Plan reads it. It needs neither stage's code
  (`tofu/1-*` and `tofu/2-*` don't exist yet): the states are empty.
- It creates a stage's state only when it is missing and never touches one that exists, on a
  first run, a picked-up run or a run after it finished; from then on each stage manages its own
  state through Plan and Apply.
- The preview says which of those states a run would create, and creates none.
- Docs: `docs/bootstrap.md`, `docs/design.md`, `CLAUDE.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `bootstrap-program`:
  - Added: "The new-organization run starts the other stages' states", "A stage's state is
    never touched once it exists", "A stage's state that can't be started stops the run".
  - Modified: "The new-organization preview shows the run and changes nothing" (it lists the
    states a run would start) and "The bootstrap program changes one grant at a time" (the
    new-organization run changes objects only through OpenTofu: stage 0's code and the empty
    states).

## Impact

- Code: `internal/bootstrap` (and `cmd/gcp-bootstrap` only if its output changes there).
- Tests: `tests/behaviour/gcp-bootstrap/`, with the fakes already there.
- Not touched: `tofu/0-bootstrap/`, `cmd/stage`, the workflows, the specs `stage-plan`,
  `stage-apply`, `stage-access`. Nothing is planned or applied for real.
