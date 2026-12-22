## Why

Taking the live Weave project's Status options and views into stage 2 (tackler#168) needs a
description of each, `id` included (spec `stage-import`). Their `id` is GitHub's internal node ID,
which GitHub shows nowhere and no log holds, so the descriptions can't be written. Issue:
tackler#295.

## What Changes

- The `id` of a `github_project_status_options` is its project's number, for example `2`.
- The `id` of a `github_project_view` is `<project number>/<view number>`, for example `2/3`, as
  in the view's address on GitHub.
- Both are the id the object is imported by. The provider asks GitHub for the node ID when it
  writes.

Not here: stage 2's Status options and views, which come next.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `github-provider`: "Status options are set on the project's existing Status field", "Status
  options are imported by the project's number", "A project view is created as configured", "A
  project view is read first and only differences are written" and "A project view is imported by
  its number" say what `id` holds.

## Impact

`internal/githubprovider/`, `tests/behaviour/github-provider/`, `docs/design.md`. No stage uses
either resource yet, so no state holds an old `id`, and no plan changes.
