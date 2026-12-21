## Why

The first stage 0 Apply as `iac-org-rw` (Apply 50689285079, after the state move of tackler#236)
stopped at its new plan: `Error 403: You don't have permission to get the role at
projects/t49-rpov94/roles/tacklerProjectUpdater`. Refreshing the logs project's custom role
(tackler#234) needs `iam.roles.get` there. `tackler-bootstrap-rw` has it as the project's owner
(its creator); `iac-org-rw`'s organization roles don't include it. Nothing was changed.

The owner chose a time-bound manual grant to unblock the Apply: `iac-org-rw` holds
`roles/iam.roleViewer` on the logs project. This change puts that grant in stage 0's code.
Task tackler#238.

## What Changes

- Stage 0 grants `iac-org-rw` `roles/iam.roleViewer` (read the project's roles, nothing else)
  on the logs project. The grant already exists live, by hand; the Apply that creates it changes
  nothing and from then on it is managed.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-access`: "Stage 0's read-write identity can rename the seed project" also gives
  `iac-org-rw` the read of the logs project's roles; "A FAST account holds nothing else" allows
  it.

## Impact

- `tofu/0-bootstrap/access.tf`, stage 0's tests and their address list, `docs/design.md`.
- Live: stage 0 adds one grant that is already there.
