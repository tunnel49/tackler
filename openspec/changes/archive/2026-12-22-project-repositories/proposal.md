## Why

Tackler is to take over the organization's GitHub Project from loom (tackler#168). loom's
`repo-setup` links each repository it sets up to the project, so the project shows in the
repository's Projects tab; it never runs on tackler, which stays unlinked. Tackler's GitHub
provider can't link a repository yet. Issue: tackler#276.

## What Changes

- New resource `github_project_repository`: one repository of the provider's `owner` linked to
  one of its existing GitHub Projects: `project` (its number), `repository` (its name) and `id`
  (the repository's node ID, computed). A new `project` or `repository` replaces the link.
- A repository that is already linked is taken into the state with no write.
- Taking a link out of the configuration unlinks the repository. Other links are left alone.
- A project or repository that can't be seen fails the read and keeps the link in the state.
- An import by `<project number>/<repository>`.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-provider`: adds "A repository is linked to a project as configured", "A project's link
  is read first and made only when missing", "Links the configuration doesn't hold are left
  alone", "A project's link is imported by project and repository" and "GitHub's refusals of a
  project's links say what to check"; replaces the requirement that names the provider's
  resources (eight instead of seven).

## Impact

`internal/githubprovider` (the new resource), `internal/testsupport/githubapi` (a project's linked
repositories in GraphQL, a repository's node ID), `tests/behaviour/github-provider/`,
`docs/design.md`, `docs/owner-review.md`, `CLAUDE.md`. No stage, workflow, Plan/Apply or App
manifest change.
