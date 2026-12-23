## Why

A workflow's secret lives in Google Secret Manager, declared by Tackler, its value entered by hand
(tunnel49/weave, decision 0012). Loom needs two: Temporal's API key for its builds
(tunnel49/loom#206) and the agents' Claude token (tunnel49/loom#210). A unit project's file can't
list secrets yet. Task tackler#358.

## What Changes

- A unit project's file in `config/gcp/project-factory/` may list `secrets.<name>`, in the form of
  FAST's `secret-manager` module (`global_replica_locations`, `iam`). FAST's project factory has no
  key for secrets in the release Tackler follows (v61.0.0).
- Stage 2-project-factory makes each secret without a value, never destroyed by a plan, and grants
  its roles to the listed members, GitHub environments included, as for keys.
- `folders/weave/loom.yaml` lists `temporal-api-key`, read by Loom's environment `build`, and
  `claude-token`, read by `act`. The organization's admin group may see both and add a version;
  the two roles don't include reading a value.
- The project factory's read-write identity gets `roles/secretmanager.admin` on the folder `units`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `unit-projects`: adds "Stage 2 makes a project's listed secrets, without a value", "A secret's
  grants go to the listed members and GitHub environments" and "Loom's project holds Loom's secrets".

`stage-access`'s "Stage 2-project-factory's read-write identity holds a role for everything its code
makes" already asks for the new role.

## Impact

- `tofu/2-project-factory/` (modules/unit, modules/project), its stage tests and fixtures.
- `config/gcp/project-factory/folders/weave/loom.yaml`, `config/gcp/org-setup/folders/units/.config.yaml`.
- `docs/fast.md`, `docs/design.md`.
- Live, two Applies: stage 0 (one grant), then 2-project-factory (one API, two secrets, six grants).
