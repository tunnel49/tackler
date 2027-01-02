## Why

Small updates of dependencies are to merge in dialekt without a person, once its tests pass
([weave#116](https://github.com/tunnel49/weave/issues/116)). Renovate does that with GitHub's auto-merge, which dialekt
doesn't allow yet.

## What Changes

- dialekt allows auto-merge. A pull request still needs its approval, its checks and resolved threads, and nothing merges
  by itself unless somebody turned auto-merge on for it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-repo-settings`: replaces "Repositories have no wiki and every merge method, and only loom has auto-merge".

## Impact

`config/github/repos.yaml`, its test and `docs/design.md`. Needs an Apply of `2-github`.
