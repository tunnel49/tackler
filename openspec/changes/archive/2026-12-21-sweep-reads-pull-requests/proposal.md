## Why

The first sweep after tackler#243 merged stopped before deleting anything: GitHub answered the
pull request listing with 403 "Resource not accessible by integration"
(https://github.com/tunnel49/tackler/actions/runs/50792707073). The job's token held
`contents: write` alone, and listing pull requests needs `pull-requests: read`.

## What Changes

- The sweep job's token also holds `pull-requests: read`.

## Capabilities

### New Capabilities
(none)

### Modified Capabilities
- `branch-sweep`: "The sweep workflow runs after every merge and only runs the command" gives the
  job `pull-requests: read` besides `contents: write`.

## Impact

- `.github/workflows/sweep-branches.yaml`, its workflow test, `docs/design.md`, `CLAUDE.md`.
