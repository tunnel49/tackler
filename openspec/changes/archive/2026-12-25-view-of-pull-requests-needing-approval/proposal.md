## Why

The column In review of the Weave project's view `Pull requests` holds every open pull request that isn't a draft. The
ones that wait for an approval are there among those that are approved and only wait to be merged, so what a person has
to do is hard to pick out. A push also removes an approval, and then the pull request waits for a person again.

Task: [tackler#410](https://github.com/tunnel49/tackler/issues/410).

## What Changes

- The Weave project gets a view `Needs approval`: a table of the open pull requests that are In review and not
  approved. GitHub keeps the review state itself, so no field has to be set, and nothing can lag behind.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-projects`: modifies "Stage 2 plans the configured Status options and views" (the scenario that lists the Weave
  project's views) and "The By type view is replaced once" (its plan now creates the new view too).

## Impact

`config/github/projects.yaml`, the tests of the projects and `docs/design.md`. Plan shows one view to create in `2-github`.
