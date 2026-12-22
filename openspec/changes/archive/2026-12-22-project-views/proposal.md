## Why

Tackler is to take over the organization's GitHub Project from loom's `planning` flow
(tackler#168). The flow makes the project's views, `By type` and `Board`. Tackler's GitHub
provider sets the project's title, description and Status options only. Issue: tackler#273.

## What Changes

- New resource `github_project_view`: one view of an existing GitHub Project of the provider's
  `owner`: `project` (its number), `name`, `layout` (`table`, `board` or `roadmap`), `filter`
  (default `""`), `group_by` (a field's name, optional), `vertical_group_by` (the field a board's
  columns come from; required for a board, refused for another layout) and `id` (the view's node
  ID, computed).
- A new `name` or `filter` changes the view in place. A new `project`, `layout` or grouping makes
  the view again, since GitHub has no call that changes a view's grouping.
- Taking a view out of the configuration deletes it. Other views are left alone.
- A view of the same name that isn't in the state fails the apply, with the id to import it by.
- A grouping GitHub doesn't show (by the issue `Type` field) keeps its recorded value.
- An import by `<project number>/<view number>`, as in the view's address on GitHub.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-provider`: adds "A project view is created as configured", "A project view is read first
  and only differences are written", "A grouping GitHub doesn't show keeps its recorded value",
  "Views the configuration doesn't hold are left alone", "A project view is imported by its
  number" and "GitHub's refusals of project views say what to check"; replaces the requirement
  that names the provider's resources (seven instead of six).

## Impact

`internal/githubprovider` (the new resource), `internal/testsupport/githubapi` (project views in
REST and GraphQL), `tests/behaviour/github-provider/`, `docs/design.md`, `docs/owner-review.md`,
`CLAUDE.md`. No stage, workflow, Plan/Apply or App manifest change.
