## Why

Tackler is to take over the organization's issue types from loom's `planning` flow (tackler#168),
adopting the live types rather than recreating them. Tackler's GitHub provider has no resource
for them: it offers `github_label` and `github_repository_settings` only, both with import
(PR 242, tackler#240). Issue: tackler#247.

## What Changes

- New resource `github_issue_type`: one issue type of the provider's `owner` organization, with
  `id` (GitHub's node ID of the type, computed), `name`, `description` (default `""`), `color`
  (one of GitHub's colours `gray`, `blue`, `green`, `yellow`, `orange`, `red`, `pink`, `purple`)
  and `enabled` (default `true`), as loom's `config/planning.json` describes the types today.
- A missing type is created; one that differs is updated in place, writing only what differs,
  one type per request and never a `PUT` (spec `object-writes`); a new name renames it in place,
  so issues keep their type.
- Taking a type out of the configuration writes nothing: only the state forgets it.
- An import by the type's name reads it as GitHub has it and writes nothing; a name the
  organization doesn't have fails the import, naming it.
- Refusals say whether the token or a permission was refused, with GitHub's own message.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-provider`: adds "A missing issue type is created as configured", "An issue type is
  read first and only differences are written", "Issue types the configuration doesn't hold are
  left alone", "Taking an issue type out of the configuration changes nothing on GitHub", "An
  issue type is imported by its name as GitHub has it" and "GitHub's refusals of issue types say
  what to check" and "The provider is Tackler's own, with the label, repository settings and
  issue type resources" (three resource types), which replaces the removed "The provider is
  Tackler's own, with the label and repository settings resources" (OpenSpec can't rename its
  scenario "The provider offers labels and repository settings only" within a MODIFIED block,
  so it is removed and added, as `repo-delete-merged-branches` did).

## Impact

`internal/githubprovider` (the new resource), `internal/testsupport/githubapi` (issue types,
and GraphQL's `updateIssueType`), `tests/behaviour/github-provider/`, `docs/design.md` (the
provider's section), `CLAUDE.md` (the provider's line), `docs/owner-review.md`. No stage,
workflow, Plan/Apply or App manifest change: the Apps' organization permission "Issue types" is a
separate Task, and so is the stage that declares the types.
