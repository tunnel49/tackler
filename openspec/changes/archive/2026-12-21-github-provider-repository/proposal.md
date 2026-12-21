## Why

Tackler is to create the repositories it manages, and to adopt the ones that already exist,
but its GitHub provider can only manage labels and settings of a repository that someone made
by hand. Issue: tackler#245.

## What Changes

- A new resource `github_repository`: `id` (the repository's name), `name`, `visibility`
  (`public` or `private`) and `template` (a template repository of the same owner, used only
  at creation).
- A missing repository is created with a README, or generated from its template; a name that
  already exists fails the apply and says to import it.
- Read first, write only differences: visibility is set back in place, a new name renames the
  repository in place.
- Tackler never deletes or re-creates a repository: taking one out of the configuration only
  forgets it, and one that can't be seen fails the read.
- Import by `<name>`, writing nothing.

Out of scope: topics (GitHub sets them only by replacing the whole list, which spec
`object-writes` forbids; a separate change amends it), description, `is_template` and other
settings, stage and config changes, App permissions. No Plan or Apply is run.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-provider`: adds requirements for creating (and refusing to create), reading, renaming, forgetting and
  importing a repository, and its refusals; modifies "The provider is Tackler's own, with the
  label and repository settings resources" to offer `github_repository` too.

## Impact

`internal/githubprovider`, the fake GitHub API (`internal/testsupport/githubapi`: creating and
generating repositories, renames, templates), `tests/behaviour/github-provider/`,
`docs/design.md` (the provider's section), `CLAUDE.md` (the provider's line).
