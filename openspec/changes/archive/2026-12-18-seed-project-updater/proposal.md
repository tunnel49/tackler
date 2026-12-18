## Why

The Apply of change `seed-project-in-stage-0` imported the seed project but failed to rename it:
Google answered 403 to `tackler-bootstrap-rw`'s update of the project. It owns the logs project
because it created it, but holds nothing on the seed project that allows an update. Task
tackler#211, under tackler#177.

## What Changes

- Stage 0 makes a custom role on the seed project, `tacklerProjectUpdater`, with only
  `resourcemanager.projects.update`, and grants it to `tackler-bootstrap-rw` on the seed project.
- The seed project's update waits for that grant.
- `iac-org-rw` doesn't get it yet; it does when it takes over stage 0 (tackler#176).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-access`: adds "Stage 0's read-write identity can rename the seed project".

## Impact

- `tofu/0-bootstrap/` (seed.tf, access.tf), stage 0's tests (the grant address list).
- Live: the next Plan adds the role and the grant and renames the seed project (and adds its
  `tackler-stage` label).
