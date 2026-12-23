## Why

The bootstrap program still puts a new organization's states where they were before the move to
FAST's places, which only the `tackler-*` accounts can read, so tackler#176 can't remove those
accounts yet (tackler#272). It is also broken since stage 0's backend prefix became
`0-org-setup`: the program moves the state there and looks for it at `0-bootstrap/`, so a real
run stops at the read-back.

## What Changes

- The new-organization run puts each stage's state at the place the stage names
  (`tofu/<stage>/state-place.json`; none: the state bucket, under the stage's name), so the
  first Plan moves nothing: stage 0's in the bucket labelled `iac-org-state` under
  `0-org-setup/`, the project factory's in `iac-stage-state`, stage 2's still in the state bucket
  until tackler#174.
- It finds those buckets by label once stage 0 is applied (their names are picked by stage 0), so
  a new organization's preview names them by label.
- It starts no state for `1-resman`, which folded into stage 0. That stage's key is still
  named, since stage 0 still makes it.

## Capabilities

### New Capabilities
(none)

### Modified Capabilities
- `bootstrap-program`: the states' places in "The new-organization preview shows the run and
  changes nothing", "The state moves into the bucket under stage 0's key", "The new-organization
  run starts the other stages' states", "A stage's state is never touched once it exists" and "A
  stage's state that can't be started stops the run".

## Impact

- `internal/bootstrap` (the new-organization run only; the access sweep is unchanged), its tests,
  `docs/bootstrap.md`, `docs/design.md`, `CLAUDE.md`. Nothing live changes.
