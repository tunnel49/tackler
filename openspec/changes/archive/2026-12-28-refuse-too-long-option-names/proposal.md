## Why

[An Apply](https://github.com/tunnel49/tackler/actions/runs/52292616296) failed because one of the new options of the
issue field Pillar has a name of 53 characters and GitHub takes 50. Nothing before the Apply says so.

## What Changes

- The option is called "Humans spend their time on problems, not reviewing", which is the principle without its second
  "on".
- A plan fails when an option of an issue field has a name longer than 50 characters, as it does for a description that
  is too long.

## Capabilities

### Modified Capabilities
- `github-issues`: "Stage 2 plans the configured issue types and issue fields" has the limit and the shorter name.

## Impact

- One Apply of stage `2-github`, which adds the four options that the failed Apply left out.
