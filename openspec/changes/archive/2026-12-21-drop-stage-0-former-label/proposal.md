## Why

Stage 0's Apply has relabelled its state key `tackler-role=state-0-org-setup`, so no key carries
the former label `tackler-role=state-0-bootstrap` any more. Plan and Apply still look for it
(tackler#268, first step of tackler#176).

## What Changes

- Plan and Apply find stage 0's key by `tackler-role=state-0-org-setup` only, as every other
  stage's key by its own label. With no such key they stop, as for any stage.

## Capabilities

### New Capabilities
(none)

### Modified Capabilities
- `stage-plan`: removes "Stage 0's key is found under its former label until it is relabelled".
- `stage-apply`: removes "Apply finds stage 0's key under its former label until it is
  relabelled".

## Impact

- `internal/stage/keys.go` and its behaviour tests. Nothing live changes.
- The old accounts, grants, state prefixes and `outputs/0-bootstrap.json` stay for tackler#176's
  later steps.
