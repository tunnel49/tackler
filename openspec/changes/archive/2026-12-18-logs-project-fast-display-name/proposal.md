## Why

FAST (v61.0.0) names the audit logs project `<prefix>-prod-audit-logs-0` and the seed project
`<prefix>-prod-iac-core-0`; Tackler calls them `t49-logs` and `t49-seed`. Display names can
change at no cost, while IDs stay opaque and random (`docs/fast.md`). Task tackler#177, under
tackler#153.

## What Changes

- The logs project's display name, set in `config/gcp/org-setup/projects/core/log-0.yaml`,
  becomes FAST's `t49-prod-audit-logs-0`. Its ID, labels, folder and billing don't change; the
  plan updates it in place.
- The bootstrap guide asks for the seed project's display name `t49-prod-iac-core-0`.
- Not included: the live seed project's display name. Stage 0 doesn't hold the seed project, so
  it can't set its name; a separate Task under tackler#153 adopts the seed project into stage 0, which then sets its display name.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `organization-baseline`: "The logs project is stage 0's, in `foundation`, with billing" (the
  display name is `t49-prod-audit-logs-0`).
- `stage-code`: "Kept objects are named from inputs, never anew" (scenario "The baseline's
  objects have main's names": the logs project has FAST's display name).

## Impact

- `config/gcp/org-setup/projects/core/log-0.yaml`, stage 0's tests that name the display name.
- `docs/bootstrap.md`, `docs/design.md`, `docs/fast.md` (the display names leave "Differences
  still to follow" once both are done; the seed project's stays there until then).
- Live: the next Plan shows stage 0 updating `google_project.logs` in place (display name only).
