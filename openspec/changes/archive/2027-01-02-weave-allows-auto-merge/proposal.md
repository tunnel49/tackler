## Why

Renovate's own small updates are to merge in weave without a person, once the tests of it pass
([weave#168](https://github.com/tunnel49/weave/issues/168)). Renovate does that with GitHub's auto-merge, which weave
doesn't allow yet.

## What Changes

- weave allows auto-merge. A pull request still needs its approval, its checks and resolved threads, and nothing merges
  by itself unless somebody turned auto-merge on for it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-repo-settings`: replaces "Repositories have no wiki and every merge method, and only loom and dialekt have auto-merge".

## Impact

`config/github/repos.yaml`, its test and `docs/design.md`. Needs an Apply of `2-github`.
