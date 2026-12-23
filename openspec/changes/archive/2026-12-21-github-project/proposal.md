## Why

Tackler is to take over the organization's GitHub Project, the Weave project (number 2), from
loom's `planning` flow, which sets its title today (tackler#168). The project was renamed in
GitHub's UI and that broke loom's intake (loom#192): a rename should be a change to Tackler's
configuration, shown in Plan before Apply. Tackler's GitHub provider has no resource for a
project. Issue: tackler#257.

## What Changes

- New resource `github_project`: an existing GitHub Project (v2) of the provider's `owner`
  organization, named by its number, with `id` (GitHub's node ID of the project, computed),
  `number` (a new number replaces the resource), `title` and `short_description` (default `""`).
- The resource never creates a project: creating it sets the configured title and description
  on the existing project, and a number the organization doesn't have fails, naming it.
- A title or description that differs is set back, writing only what differs, one project per
  request and never a `PUT` (spec `object-writes`).
- Taking the project out of the configuration writes nothing: only the state forgets it.
- An import by the project's number reads it as GitHub has it and writes nothing.
- Refusals say whether the token or a permission was refused, with GitHub's own message.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-provider`: adds "A project's title and description are set on the existing project
  only", "A project is read first and only differences are written", "Projects the
  configuration doesn't hold are left alone", "Taking a project out of the configuration changes
  nothing on GitHub", "A project is imported by its number as GitHub has it", "GitHub's refusals
  of projects say what to check" and "The provider is Tackler's own, with the label, repository
  settings, issue type and project resources" (four resource types), which replaces the removed
  "The provider is Tackler's own, with the label, repository settings and issue type resources"
  (its schema scenario is renamed, so it is removed and added, as `github-issue-types` did).

## Impact

`internal/githubprovider` (the new resource), `internal/testsupport/githubapi` (projects, and
GraphQL's `updateProjectV2`), `tests/behaviour/github-provider/`, `docs/design.md` (the
provider's section), `CLAUDE.md` (the provider's line), `docs/owner-review.md`. No stage,
workflow, Plan/Apply or App manifest change: the Apps' organization permission "Projects:
write" is a separate Task, and so are the stage that declares the project and handing its number
on to loom.
