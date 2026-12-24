## Why

`cancel-plans` and `requeue-plans` exist because every merge started a Plan on `main` that held the
concurrency group Apply needs. Since [#350](https://github.com/tunnel49/tackler/issues/350) a merge
starts no Plan, so only a Plan started by hand on `main` can be in the way, and Apply can wait for it.
Apply's first job checks out the code and installs the toolchain only to look for Plans to cancel.

Task: [#351](https://github.com/tunnel49/tackler/issues/351).

## What Changes

- Apply has one job. It no longer cancels Plans when it starts, or runs late ones again.
- Apply waits for a Plan of `main` that is running: they still share the group `tackler-state`.
- Apply's token may only read Actions.
- The commands `cancel-plans` and `requeue-plans` are gone.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-apply`: "The Apply workflow only runs the commands"; the two requirements on cancelling and
  re-running Plans are removed.
- `cancel-plans`, `requeue-plans`: removed.

## Impact

- `.github/workflows/apply.yaml`, `cmd/`, `internal/`, the fake GitHub API's workflow run lists, `docs/design.md`.
