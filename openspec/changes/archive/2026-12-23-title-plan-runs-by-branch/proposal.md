## Why

Setup · Plan runs on every push to a branch, and GitHub titles such a run with the branch's last
commit, which is often "Merge main into …". The run list then doesn't say what was planned.

Task: [#329](https://github.com/tunnel49/tackler/issues/329), part of
[loom#374](https://github.com/tunnel49/loom/issues/374).

## What Changes

- A Plan run of a branch is titled with the branch's name. A run of `main` keeps GitHub's title, the
  commit's, which holds the pull request's number.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `plan-run`: adds "A branch's Plan run is titled with the branch".

## Impact

- `.github/workflows/plan.yaml`.
