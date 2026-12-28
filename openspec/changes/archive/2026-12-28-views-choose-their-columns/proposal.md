## Why

The views of the Weave project, our board, don't show an issue's labels, though a label now says what holds up the
current work. Which columns a view shows is set by hand today. It is lost whenever the view is made again, as happened to
two views on 2026-12-25.

GitHub's API can set the visible fields of a view and their order, also of a view that exists. Tackler's provider can't.

Task: [tackler#460](https://github.com/tunnel49/tackler/issues/460).

## What Changes

- `github_project_view` takes an optional list of the fields that the view shows, in their order: `visible_fields`.
- A change of the list changes the view in place, so its address and everything else about it stay.
- A view without the list keeps the fields it shows, and the provider says nothing about them.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-provider`: adds the requirements "A project view shows the configured fields" and "Visible fields that GitHub
  can't name stay as recorded".

## Impact

- `internal/githubprovider`, the fake GitHub API in `internal/testsupport/githubapi` and `docs/design.md`. No new
  dependency and no new permission: the credential that changes a view's filter can change its fields too.
- `config/` and `tofu/` don't change here. The columns of our views follow in a pull request by hand, with one Apply.
- The existing scenarios about views hold unchanged, those that count writes too.

GitHub's API, as the provider needs it beside what it calls today:

- Making a view, `POST /orgs/{org}/projectsV2/{number}/views`, takes `visible_fields`: a list of the fields' number IDs, as
  `group_by` does. So a view is still made with one write. GitHub refuses the list for the layout `roadmap`.
- Changing one: `updateProjectV2View(input: { viewId, configuration: { visibleFieldIds: [ID!] } })`. The IDs are node IDs,
  and their order is the order of the columns. The REST list of a project's fields, which the provider reads already when it
  makes a view, gives both the number ID and the node ID of every field, the issue type `Type` too.
- Reading: `configuration { visibleFields(first: 100) { nodes { ... on ProjectV2FieldCommon { name } } } }` on a view gives
  the fields in their order. A field that GraphQL can't name, such as `Type`, comes as an empty node or not at all.
