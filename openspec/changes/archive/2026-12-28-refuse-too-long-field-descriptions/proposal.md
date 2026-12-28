## Why

[An Apply](https://github.com/tunnel49/tackler/actions/runs/52201239151) failed because the new description of the issue
field Pillar has 108 characters and GitHub takes 100. Nothing before the Apply says so.

## What Changes

- The description of Pillar fits.
- A plan fails when an issue field's description is longer than 100 characters. The tests plan the repository's own
  configuration, so a pull request shows it too.

## Capabilities

### Modified Capabilities
- `github-issues`: "Stage 2 plans the configured issue types and issue fields" has the limit.

## Impact

- One Apply of stage `2-github`, which also makes the rename that the failed Apply left out.
