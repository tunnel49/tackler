## Why

loom's repo-setup turns the wiki off, allows every merge method and keeps auto-merge off on loom
and temple. Tackler is to take those settings over (tackler#221). They are the last on/off settings
repo-setup sets on them. Issue: tackler#301.

## What Changes

- `github_repository_settings` gets five optional settings, named as GitHub does: `has_wiki`,
  `allow_squash_merge`, `allow_merge_commit`, `allow_rebase_merge` and `allow_auto_merge`. They
  follow the same rules as `pull_request_creation_policy`.
- `config/github/repos.yaml` sets them on tackler, loom and temple to the values they have today:
  no wiki, every merge method, no auto-merge. What the default branch takes stays with the
  organization's ruleset.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-provider`: adds "The wiki, merge methods and auto-merge are set where configured" and
  "On/off settings Tackler doesn't manage are left as they are"; modifies "The provider is
  Tackler's own and offers its eight resources only" (the new attributes).
- `github-repo-settings`: adds "Repositories have no wiki, every merge method and no auto-merge".

## Impact

`internal/githubprovider`, `internal/testsupport/githubapi`, `tofu/2-github/modules/repos`,
`config/github/repos.yaml`, their tests, `docs/design.md` and `CLAUDE.md`. No new App permission.
The first Plan after the merge shows three updates in place in stage 2, which change nothing on
GitHub.
