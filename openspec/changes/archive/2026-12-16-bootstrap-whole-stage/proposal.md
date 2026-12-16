## Why

Fabric FAST's first run applies the whole of stage 0 (`0-org-setup`) from an admin's shell, then
hands over to CI/CD. Tackler's bootstrap program runs stage 0's own code too, but limited to the
addresses in `tofu/0-bootstrap/bootstrap.targets`, so a new organization needs a second path:
the first Plan and Apply create the rest. That split costs upkeep (a list to keep in step with
stage 0, a spec, targeted scenarios and a harness marker) for a program that runs once per
organization. tackler#155, part of tackler#153.

## What Changes

- The new-organization run plans and applies the whole of stage 0, with no target list. Its
  preview shows that whole plan.
- It needs one more setting, `ALERT_EMAIL` (the essential contacts' address, as Plan and Apply
  get it from `GCP_ALERT_EMAIL`), passed to stage 0 as an input and never printed.
- **BREAKING** for the program's operator only: `ALERT_EMAIL` must be set before a run.
- `tofu/0-bootstrap/bootstrap.targets`, the `bootstrap-targets` spec, its scenarios and the
  stage harness's marker for limited plans are removed.
- Nothing changes for the live organization: stage 0's code is unchanged, so Plan shows no change.

## Capabilities

### Modified Capabilities

- `bootstrap-program`: the new-organization run needs `ALERT_EMAIL` and applies the whole of
  stage 0; the preview and a picked-up run plan the whole stage.
- `bootstrap-targets`: removed.

## Impact

`internal/bootstrap` (settings, plan arguments, inputs), `cmd/gcp-bootstrap`,
`tofu/0-bootstrap/bootstrap.targets` (removed) and comments, the gcp-bootstrap behaviour tests,
the stage test harness and stage 0's bootstrap scenarios, `docs/bootstrap.md`,
`docs/design.md`, `docs/fast.md`.
