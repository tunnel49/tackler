## Why

ci runs on pull requests and on pushes to `spec-first`, the branch that became `main` on
2026-12-13, so the merged code has not been tested since. Two leftovers from the empty repository
also let ci pass when it finds no Go packages or no `tests/`.

## What Changes

- ci runs on every push to `main` instead of `spec-first`. That run's Go cache is the one every
  pull request can start from; GitHub shares a pull request's own cache with nobody.
- The unit and behaviour test steps lose their "nothing yet" exits, so they fail when there is
  nothing to test.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `state-maintenance`: modifies "A maintenance pull request passes without the build and
  acceptance tests" (when ci runs, and that it fails without tests).

## Impact

`.github/workflows/ci.yaml`, its tests, `docs/design.md`. Nothing a stage plans changes.
