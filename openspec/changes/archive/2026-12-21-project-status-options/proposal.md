## Why

Tackler is to take over the organization's GitHub Project from loom's `planning` flow
(tackler#168). The flow sets the options of the project's Status field, which carry the names of
GitHub's issue statuses so that an issue's status and its Status on the project stay in sync.
Tackler's GitHub provider sets the project's title and description only. Issue: tackler#270.

## What Changes

- New resource `github_project_status_options`: the options of the Status field of an existing
  GitHub Project of the provider's `owner`, named by its number: `project` (a new number replaces
  the resource), `options` (in order, each with `name`, `color` and `description`, default `""`)
  and `id` (the field's node ID, computed).
- It never creates or deletes a project or its Status field; taking it out of the configuration
  writes nothing.
- GitHub has no call for one option: a write sends the field's whole list. It carries the ID of
  every option that stays, so the items that have it keep their Status.
- An option on GitHub that the plan didn't show is never removed: the apply fails, naming it.
- An import by the project's number reads the options as GitHub has them and writes nothing.
- `object-writes` names this list as the one a GitHub Project field is written whole.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-provider`: adds "Status options are set on the project's existing Status field", "Items
  keep their Status when options change", "Status options are read first and written only when they
  differ", "Taking Status options out of the configuration changes nothing on GitHub", "Status
  options are imported by the project's number" and "GitHub's refusals of Status options say what
  to check"; replaces the requirement that names the provider's resources (six instead of five).
- `object-writes`: adds "A Status field's options are written as one list that keeps their IDs".

## Impact

`internal/githubprovider` (the new resource), `internal/testsupport/githubapi` (project fields and
GraphQL's `updateProjectV2Field`), `tests/behaviour/github-provider/`, `docs/design.md`,
`docs/owner-review.md`, `CLAUDE.md`. No stage, workflow, Plan/Apply or App manifest change.
