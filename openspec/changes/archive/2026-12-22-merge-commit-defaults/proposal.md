## Why

loom's repo-setup makes a squash or merge commit take the pull request's title and description on
loom and temple. Tackler is to take those settings over (tackler#221). tackler itself isn't
covered: its squash commits take the list of commit messages. Issue: tackler#289.

## What Changes

- `github_repository_settings` gets four optional settings, named and valued as GitHub does:
  `squash_merge_commit_title`, `squash_merge_commit_message`, `merge_commit_title` and
  `merge_commit_message`. They follow the same rules as `pull_request_creation_policy`.
- A message that changes is written together with its title: GitHub refuses a message sent alone.
- `config/github/repos.yaml` sets them on tackler, loom and temple to the pull request's title and
  description.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-provider`: adds "Merge commits' title and message are set where configured" and "Merge
  commit settings Tackler doesn't manage are left as they are"; modifies "The provider is
  Tackler's own and offers its eight resources only" (the new attributes).
- `github-repo-settings`: adds "Merge commits take the pull request's title and description".

## Impact

`internal/githubprovider`, `internal/testsupport/githubapi`, `tofu/2-workloads/modules/repos`,
`config/github/repos.yaml`, their tests, `docs/design.md` and `CLAUDE.md`. No new App permission.
The first Plan after the merge shows three updates in place in stage 2.
