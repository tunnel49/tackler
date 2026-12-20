## Why

Stage 0 moves to FAST's place and runs as `iac-org-ro`/`iac-org-rw` (tackler#175). `iac-org-rw`
already holds every role the configuration gives stage 0 and stage 1 (spec `stage-access`, "FAST's
read-write IaC accounts hold their stages' configured roles"), but `tackler-bootstrap-rw` can do
three things that don't come from the configuration:

- update the seed project (custom role `tacklerProjectUpdater`);
- update the logs project, which it owns as the project's creator (the organization roles it
  holds don't include `resourcemanager.projects.update`: the seed project's rename was refused
  for that reason, Apply 50311511887);
- write the object stage 0 hands on, `outputs/0-bootstrap.json`.

Without them, the first change to either project's display name or labels, or to the handed-on
value, after stage 0 runs as `iac-org-rw` would be refused. Task tackler#234.

## What Changes

- Stage 0 grants `iac-org-rw` the seed project's `tacklerProjectUpdater`, and a custom role of
  the logs project holding only `resourcemanager.projects.update` (also named
  `tacklerProjectUpdater`) on the logs project.
- Stage 0 grants `iac-org-rw` `roles/storage.objectUser` limited to `outputs/0-bootstrap.json`
  in the state bucket, as `tackler-bootstrap-rw` has it.
- `tackler-bootstrap-rw` keeps all of its access until the contract step (tackler#176). The
  handed-on value moves to `iac-outputs` in a later change of tackler#175.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-access`: "Stage 0 hands on to stage 1 alone" lets `iac-org-rw` write the handed-on
  object too; "Stage 0's read-write identity can rename the seed project" becomes "Stage 0's
  read-write identities can update the seed and logs projects"; "FAST's IaC accounts hold only
  their key, state places and stages' roles" allows `iac-org-rw` these grants.

## Impact

- `tofu/0-bootstrap/access.tf`, `organization.tf` (the logs project's custom role), stage 0's
  tests and their address list, `docs/design.md` (Access).
- Live: the next Apply of stage 0 adds a custom role in the logs project and three grants, and
  changes nothing that exists.
