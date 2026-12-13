## Why

Tackler's four GitHub Apps are being recreated (their keys were never imported into Cloud KMS). New Apps use the prefix `t49-`, as Google Cloud names do, and two role names were too generic to tell what the App does: `readonly` (the App Plan acts as) and `planning` (issue types and the org Project).

## What Changes

- The Apps are named `t49-tackler-plan` (role `readonly`), `t49-tackler-repos`, `t49-tackler-labels` and `t49-tackler-tracking` (role `planning`), in their manifests `config/github/apps/<role>.json`.
- Apply takes each App's name from its manifest, which must name a `t49-tackler-<name>` App, instead of building `tunnel49-tackler-<role>`.
- The roles themselves (file names, Cloud KMS key labels `tackler-role=app-<role>`, stage 2's module names) are unchanged, so stage 0's keys and stage 2's code are untouched; renaming the roles is left for later.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-apply`: the App names, and Apply reads them from the manifests.

## Impact

`config/github/apps/*.json`, `internal/stage/credentials.go`, tests that name the Apps, `docs/design.md`. The App bootstrap page (tunnel49/tackler-pages) must be regenerated from the new manifests before the Apps are recreated.
