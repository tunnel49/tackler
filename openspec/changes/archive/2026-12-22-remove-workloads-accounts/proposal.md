## Why

Stage `2-github` runs as FAST's `iac-github-*` from its FAST state place (tackler#174), and its
state key has its new label. Stage 0 still makes the accounts it ran as before,
`tackler-workloads-ro` and `-rw`, with their grants, and Plan and Apply still look for the key
under its former label. Nothing uses either. Issue: tackler#303, a step of tackler#176.

## What Changes

- Stage 0 no longer makes `tackler-workloads-ro` and `-rw`, the last of main's stage accounts, nor
  any grant that names them: stage 2's state key, the old state bucket, the sign-in service's
  deploy grants, and who may act as them. No one is granted anything on the old state bucket.
- Plan and Apply find stage `2-github`'s key by `tackler-role=state-2-github` only.
- Grants of FAST's accounts keep their addresses, so no plan touches them.

## Capabilities

### New Capabilities

### Modified Capabilities
- `stage-access`: the requirements on main's accounts go; the others name FAST's accounts only.
- `stage-code`: stage 0 makes none of main's stage accounts.
- `stage-plan`, `stage-apply`: the lookup of stage 2's key under its former label goes.

## Impact

`tofu/0-org-setup/`, `internal/stage/keys.go`, the stage tests, docs. Apply deletes two service
accounts and their grants: a deleted account can be restored for 30 days, not after. Left for the
last step of tackler#176: the old state bucket with the old state objects, and stage 1's state key.
