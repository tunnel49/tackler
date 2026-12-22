## Why

loom's repo-setup lets only collaborators open pull requests on loom and temple. Tackler is to
take over those settings (tackler#221), and tackler itself, which repo-setup doesn't cover, is
public and lets anyone open one. Stage 2 sets only `delete_branch_on_merge` today. Issue:
tackler#282.

## What Changes

- `github_repository_settings` gets an optional `pull_request_creation_policy`: `all` or
  `collaborators_only`, as GitHub names them.
- A repository whose configuration doesn't set it keeps what it has on GitHub.
- An update writes only the settings that change.
- `config/github/repos.yaml` sets it to `collaborators_only` on tackler, loom and temple.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-provider`: adds "Who may open pull requests is set where configured", "A policy Tackler hasn't
  set is planned without reading it" and "A policy that isn't configured is left as it is"; modifies
  "Repository settings are imported as GitHub has them" and "The provider is Tackler's own and
  offers its seven resources only" (the new attribute).
- `github-repo-settings`: modifies "Stage 2 plans the configured repository settings".

## Impact

`internal/githubprovider`, `internal/testsupport/githubapi`, `tofu/2-workloads/modules/repos`,
`config/github/repos.yaml`, their tests and `docs/design.md`. The repos App already holds the
permission (Administration write). The first Plan after the merge shows three updates in place in
stage 2.
