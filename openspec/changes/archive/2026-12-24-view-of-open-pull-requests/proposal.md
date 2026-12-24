## Why

Open pull requests are on the Weave board since 2026-12-24, put there by loom's intake. The view Board shows them among
all issues, and a pull request and its Task are often both In review. So what waits for a review is hard to pick out.

Task: [tackler#390](https://github.com/tunnel49/tackler/issues/390), part of
[loom#82](https://github.com/tunnel49/loom/issues/82).

## What Changes

- The Weave project gets a view `Pull requests`: a board of the open pull requests, with a column per Status. Its column
  In review holds what waits for a review.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-projects`: modifies "Stage 2 plans the configured Status options and views" (the scenario that lists the Weave
  project's views) and "The By type view is replaced once" (its plan now creates the new view too).

## Impact

`config/github/projects.yaml`, the tests of the projects and `docs/design.md`. Plan shows one view to create in `2-github`.
