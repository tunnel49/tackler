## Context

GitHub spreads views over its two APIs (its documentation, 2026-12):

- REST: `POST /orgs/{org}/projectsV2/{number}/views` makes a view with `name`, `layout`, `filter`,
  `group_by` and `vertical_group_by` (field IDs). There is no REST read, update or delete.
- GraphQL: `ProjectV2.views` reads them, `updateProjectV2View` changes the name, layout, filter
  and visible fields but not the grouping, `deleteProjectV2View` deletes one.

GraphQL has no name for the issue `Type` field: a project's `fields` leave it out, and a view
grouped by it shows no grouping. loom's planning takes that for a difference and replaces
`By type` on every run (loom#222). REST's field list has `Type`.

## Decisions

### Decision 1: Make a view through REST, read, change and delete it through GraphQL

Only REST takes the grouping; only GraphQL does the rest. The configuration names fields; the
provider looks their IDs up in REST's list when it makes a view.

### Decision 2: A new layout or grouping replaces the view

No call changes the grouping. A layout change nearly always comes with one (only a board has
columns), so it replaces the view too, which keeps one rule. A view holds no items. What is set by
hand on it and not in the configuration (sort order, visible fields, widths) is lost, and it gets
a new number.

### Decision 3: Destroy deletes

The project, Status options and issue type resources only forget on destroy, since items hang on
them. A view holds nothing, and a replacement that only forgot the old view would leave two of the
same name. So it is deleted, as a label is.

### Decision 4: Keep a recorded grouping only where GitHub can't show it

When GraphQL shows no grouping but the state records one, the provider checks whether the
project's GraphQL `fields` name that field. If they do, the grouping is gone and the plan shows
it. If they don't, GitHub can't show it either way, and the recorded value stays, as for
`github_repository_settings`. Alternative: always trust GitHub's answer, which is loom#222.

An import has no recorded value, so an imported view grouped by `Type` is replaced once.

### Decision 5: Never make a second view of the same name

GitHub may take two views of one name. Before making one, the provider reads the project's views
and fails when the name is there, giving the import id.

## Out of scope

Sort order, visible fields, repositories on the project, built-in workflows, the stage wiring.

## Risks / Trade-offs

- [loom#222 left open whether REST applies a grouping by `Type` or GraphQL only hides it] → listed
  in `docs/owner-review.md`, to look at on the first real run.
- [A change of the grouping by `Type` made in GitHub's UI to no grouping isn't noticed] → accepted:
  GitHub offers no way to see it. A change to a field GitHub names is noticed.
