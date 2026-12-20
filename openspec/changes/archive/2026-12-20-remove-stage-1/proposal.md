## Why

Stage 0 holds the unit folders (tackler#225) and the project factory reads them from stage 0
(tackler#230), so nothing reads stage 1 (`1-resman`) any more. FAST's `0-org-setup` takes in
both of its old stages; Tackler's code follows by dropping stage 1 (tackler#175). Task
tackler#232.

## What Changes

- `tofu/1-resman/` and its stage tests go.
- Plan plans `0-bootstrap`, `2-project-factory` and `2-workloads`; a directory `tofu/1-resman/`
  is not planned. A sealed plan of `1-resman` is refused, and `1-resman` is not a stage to
  untaint in (Plan's form loses the choice).
- Stage 0 is still given stage 1's state key name while stage 0 makes that key, so the key is
  not renamed. Unchanged here, for tackler#176 (contract): stage 1's identities, key, state,
  `outputs/1-resman.json` and stage 0's grants around them, and the bootstrap program's parts
  that deal with them (the access sweep, the new organization's empty stage 1 state).
- Specs and tests that used `1-resman` as their example stage use `2-project-factory`, which
  reads stage 0's handed-on object as `1-resman` did. Wording only: `stage plan <stage>` and
  `stage apply <stage>` work on any stage directory, so no behaviour changes with it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `plan-run`: modifies "Stages are planned in order and the run stops at the first with
  changes" (no `1-resman`).
- `plan-id`: adds "A sealed plan is of one of the stages" (`1-resman` refused).
- `stage-plan`: removes "Stage 1 is not planned before stage 0 has handed on".
- `stage-untaint`: modifies "The untaint inputs are checked before anything is called" and "The
  Plan workflow passes the untaint inputs through the environment" (no `1-resman`).
- `stage-code`: modifies "A stage reads only its inputs and what an earlier stage hands on while
  it is planned" and "A stage's access is tested without Google Cloud" (no stage 1 scenarios).
- `unit-folders`: removes "Stage 1 hands the unit folders on to stage 2", "Stage 1 grants
  nothing" and "Stage 1 makes no folder and lets its folders go".

## Impact

- Code: `tofu/1-resman/` removed; `internal/stage` (stages planned, hand-on, keys given to
  stage 0), `internal/planid`, `.github/workflows/plan.yaml`; tests; docs (CLAUDE.md,
  docs/design.md).
- Live: none. Plan stops planning stage 1, whose plan has shown no change since tackler#225.
  Its state, key and accounts stay until tackler#176.
