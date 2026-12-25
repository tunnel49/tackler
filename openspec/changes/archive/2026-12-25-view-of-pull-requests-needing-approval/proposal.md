## Why

The column In review of the Weave project's view `Pull requests` holds every open pull request that isn't a draft. The
ones that wait for an approval are there among those that are approved and only wait to be merged, so what a person has
to do is hard to pick out. A push also removes an approval, and then the pull request waits for a person again.

The project's views also show columns that are never used. The view `Board` mixes issues with pull requests, though an
issue is never In review, and a pull request is never Backlog or Todo.

Task: [tackler#410](https://github.com/tunnel49/tackler/issues/410).

## What Changes

- The Weave project gets a view `Needs approval`: a table of the open pull requests that are In review and not
  approved. GitHub keeps the review state itself, so no field has to be set, and nothing can lag behind.
- The view `Board` shows only issues, without the columns In review, Not planned and Duplicate.
- The view `Pull requests` shows only the columns In progress, In review and Done. Done holds the pull requests merged or
  closed that changed today or yesterday, so that the most recent work can be seen too.

GitHub has no setting in its API for a board's columns. A board
[hides the columns its filter leaves out](https://github.blog/changelog/2022-09-02-the-new-github-issues-september-2nd-update/),
so the filters do it, and both views keep their addresses.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-projects`: modifies "The live Weave project is adopted unchanged" (the filter of `Board` changes), "Stage 2
  plans the configured Status options and views" (the scenario that lists the Weave
  project's views) and "The By type view is replaced once" (its plan also has the new view and the changed filter).

## Impact

`config/github/projects.yaml`, the tests of the projects and `docs/design.md`. Plan shows one view to create
and two to change in `2-github`.
