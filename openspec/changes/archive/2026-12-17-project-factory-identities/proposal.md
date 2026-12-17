## Why

Unit projects get their own stage, `2-project-factory`, FAST's stage for projects (tackler#171,
part of tackler#153). Like every stage, it needs a read-only and a read-write account, a state
key and access to its own state, all made by stage 0. This change makes only those, so their
Apply comes first; the stage itself, its roles on the `units` folder and the billing account,
and the move of the unit projects follow in the next change, once this is applied.

## What Changes

- Stage 0 makes `tackler-project-factory-ro` and `tackler-project-factory-rw`, the state key
  labelled `tackler-role=state-2-project-factory` (named by stage 0's kept random name, since
  no such key is on the ring yet), and the grants every stage's accounts have: the `plan`
  environment acts as the read-only one, approved Apply runs as the read-write one, each uses
  only its own stage's key and its own prefix `2-project-factory/` in the state bucket.
- Nothing else: no role on a folder or the billing account, no read of `outputs/`, no stage
  directory yet, so Plan and Apply don't plan the stage, and no state is started.
- Kept difference from FAST (docs/fast.md): the accounts follow Tackler's naming
  (`tackler-<stage>-<ro|rw>`), as every stage's do today; FAST's `iac-pf-rw`/`-ro` come with
  tackler#172, which adds FAST's account names for every stage beside the old ones.

## Capabilities

### Modified Capabilities

- `stage-access`: four stages' identities, not three.
- `stage-code`: the accounts' names include `project-factory`; only the state keys the inputs
  name take the inputs' names.

## Impact

`tofu/0-bootstrap/` (locals.tf, variables.tf), stage 0's scenarios (the stand-in values of the
new accounts and key, the grants' address lists), `docs/design.md`, `docs/fast.md`,
`CLAUDE.md`. Live: stage 0's Plan adds two service accounts, one key and their grants.
Refs tackler#171.
