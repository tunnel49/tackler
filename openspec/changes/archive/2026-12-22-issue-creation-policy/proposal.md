## Why

loom's repo-setup lets only collaborators open issues on its public repositories: text from an
issue reaches an agent once the issue is queued. Tackler is to take that setting over
(tackler#221). Issue: tackler#304.

## What Changes

- `github_repository_settings` gets an optional `issue_creation_policy`: `all` or
  `collaborators_only`, as `pull_request_creation_policy` beside it. It follows the same rules.
- `config/github/repos.yaml` sets it to `collaborators_only` on tackler, loom and temple.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-provider`: adds "Who may open issues is set where configured" and "An issue policy Tackler
  doesn't manage is left as it is"; modifies "The provider is Tackler's own and offers its eight
  resources only" (the new attribute).
- `github-repo-settings`: adds "Only collaborators open issues".

## Impact

`internal/githubprovider`, `internal/testsupport/githubapi`, `tofu/2-github/modules/repos`,
`config/github/repos.yaml`, their tests, `docs/design.md` and `CLAUDE.md`. No new App permission.
The first Plan after the merge shows three updates in place in stage 2.
