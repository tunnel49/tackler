## Why

Stage 0 holds the unit folders and hands their IDs on in `outputs/0-bootstrap.json`
(tackler#225). The project factory stage still reads them from stage 1's
`outputs/1-resman.json`, the last thing that needs stage 1. Reading them from stage 0 lets
stage 1 go next, as FAST's `0-org-setup` takes it in (tackler#175). Task tackler#230.

## What Changes

- Stage `2-project-factory` reads the unit folders' IDs from `outputs/0-bootstrap.json`
  (`units`); its warning for a unit not handed on names stage 0.
- `stage plan 2-project-factory` checks `outputs/0-bootstrap.json` before planning, with the
  stage's read-only access, and no longer reads `outputs/1-resman.json`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-plan`: removes "Stage 2 is not planned before stage 1 has handed on"; adds "Stage 2 is
  not planned before stage 0 has handed on"; modifies "The plan reads nothing but its own
  stage's state and the names of the keys" (stage 2's other object read).
- `unit-projects`: removes "A unit stage 1 has not handed on gets no projects, by name"; adds
  "A unit stage 0 has not handed on gets no projects, by name"; modifies "Stage 2 makes exactly
  the listed projects, each in its unit's folder" (handed on by stage 0).
- `stage-code`: "A stage reads only its inputs and handed-on values while it is planned" becomes
  "A stage reads only its inputs and what an earlier stage hands on while it is planned" (stage
  2 reads `outputs/0-bootstrap.json`).

## Impact

- `tofu/2-project-factory/` (main.tf, variables.tf), `internal/stage` (what stage 2 reads
  first), their tests; `docs/design.md`.
- Live: none. The project factory's identities already read everything under `outputs/`
  (tackler#219), and the IDs are the same, so Plan shows no change.
