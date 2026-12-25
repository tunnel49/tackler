## Why

On loom, whoever opened a pull request waits for its approval and then puts it in the merge queue. For one that can go
straight in, GitHub can do that at the approval, if auto-merge has been turned on for the pull request. GitHub's API
refuses that as long as the repository doesn't allow auto-merge, also on a branch with a merge queue (tried on
2026-12-25: `Auto merge is not allowed for this repository`).

Task: [tackler#399](https://github.com/tunnel49/tackler/issues/399), part of
[loom#560](https://github.com/tunnel49/loom/issues/560).

## What Changes

- loom allows auto-merge. A pull request still needs its approval and its checks, and nothing merges by itself unless
  someone turned auto-merge on for that pull request.
- tackler, temple and weave keep it off. A pull request on tackler often needs an Apply right after the merge, and the
  others have no merge queue.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-repo-settings`: replaces "Repositories have no wiki, every merge method and no auto-merge".

## Impact

`config/github/repos.yaml`, its test and `docs/design.md`. Plan shows one setting of loom to update in `2-github`.
