## Why

An issue that is still being written or checked looks like any other on the boards. GitHub has had the issue status
`Draft` since 2026-12-21, but the Weave project has no Status option of that name, so it can't show or filter it.

Story: [weave#154](https://github.com/tunnel49/weave/issues/154).

## What Changes

- The Weave project's Status field has the option `Draft`, first.
- The views `Board` and `Starred` leave drafts out. `By type` keeps them, so they can all be found.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-projects`: one Status option more, and the filters of two views.

## Impact

`config/github/projects.yaml`, the tests and `docs/design.md`. Live, one Apply of `2-github`: the Status options set, each
existing one by its ID, and two filters changed. No view is made again and no issue loses its Status.
