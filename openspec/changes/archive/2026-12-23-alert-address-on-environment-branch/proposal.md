## Why

The alert address is the last of Tackler's settings outside the branch `environment`: Plan and Apply
read it from the repository variable `GCP_ALERT_EMAIL`. On the branch a change goes through an
approved pull request and has a history (weave/ADR-0011). The address is already public.

## What Changes

- Plan and Apply take `ALERT_EMAIL` from `bootstrap.env` with the other settings, and no workflow
  reads a repository variable any more.
- The bootstrap program prints `ALERT_EMAIL` with the settings to commit, and nowhere else.

`alert_email` stays a sensitive input, so no plan text shows it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `plan-run`, `stage-apply`: where the workflows take their settings from.
- `bootstrap-program`: the settings it prints, and that the alert address is among them.

## Impact

`plan.yaml`, `apply.yaml`, `internal/bootstrap`, `docs/bootstrap.md`, `docs/design.md`. The line must
be on the branch `environment` before this merges. No stage changes.
