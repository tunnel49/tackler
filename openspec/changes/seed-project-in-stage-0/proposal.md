## Why

FAST (v61.0.0) names the seed project `<prefix>-prod-iac-core-0`; Tackler's live seed project
is still `t49-seed`. It is made by hand and no stage holds it, so nothing in code can set its
display name. Task tackler#208, under tackler#177.

## What Changes

- Stage 0 holds the seed project (the project the inputs name): display name from
  `config/gcp/org-setup/projects/core/iac-0.yaml` (`name: t49-prod-iac-core-0`, FAST's) and the
  labels `tackler-role=seed`, `integrity-tier=control`, `data-class=confidential` beside the
  provider's `managed-by` and `tackler-stage`. It can't be destroyed by a plan.
- Stage 0 never moves the seed project or changes its billing: they stay as they were made
  (design.md). Moving it into `foundation` is a separate decision.
- The live organization's seed project is adopted with an `import` block in
  `tofu/0-bootstrap/maintenance.tf` and its description (spec `stage-import`), in this change.
- A new organization's bootstrap run takes its own seed project into stage 0 the same way, and
  leaves out the live organization's state maintenance (`maintenance.tf`, `imports/`), which
  never applies to a new state.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-code`: adds "Stage 0 holds the seed project and gives it FAST's display name";
  "Permanent objects can't be destroyed by a plan" also covers the seed project.
- `bootstrap-program`: "The new-organization run applies the whole of stage 0's own code" (it
  takes the seed project into stage 0 and leaves out the clone's state maintenance).

## Impact

- `tofu/0-bootstrap/` (seed.tf, maintenance.tf, imports/), `config/gcp/org-setup/projects/core/iac-0.yaml`,
  stage 0's tests, `internal/bootstrap` and its tests.
- `docs/bootstrap.md`, `docs/design.md`, `docs/fast.md` (the seed project's display name leaves
  "Differences still to follow").
- Live: the next Plan imports the seed project into stage 0 and updates its display name and
  labels in place; nothing else changes.
