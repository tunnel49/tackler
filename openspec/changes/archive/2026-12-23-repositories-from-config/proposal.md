## Why

loom's repo-create workflow creates new repositories by hand-started runs. Tackler is to take that
over, so a new repository and its settings come from the configuration through Plan and Apply. The
provider can create a repository already; no stage uses it. Issue: tackler#335.

## What Changes

- A repository in `config/github/repos.yaml` may have `create`: its `visibility` and, optionally,
  the `template` to copy. Stage 2's `repos` module then creates it (`github_repository`), before
  its settings and rulesets, in the same Apply.
- A repository without `create` is given its settings only, as today.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-repo-settings`: stage 2 creates the repositories configured to be created.

## Impact

`tofu/2-github/modules/repos`, the comment of `config/github/repos.yaml`,
`tests/behaviour/stages/`, `docs/design.md`. No Plan change: no listed repository has `create`.
Generating from a template needs Contents read on the `repos` App (tackler#249). Labels and
project links are in modules that don't wait for the repository, so for a new one they go in a
later pull request; making those modules wait would leave them out whenever the `repos` App isn't
ready.
