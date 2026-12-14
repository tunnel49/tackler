## Why

Merged branches pile up on `tackler`, where GitHub's "Automatically delete head branches" is
off; `loom` and `temple` have it on only because loom's repo-setup script set it. Tackler should
own this setting for every repository, as code (Closes #125, part of #124, relates #118).

## What Changes

- Tackler's provider gets a second resource, `github_repository_settings` (`id` computed, the
  repository's name; `repository`, required, a change replaces it; `delete_branch_on_merge`,
  required). It never creates or deletes a repository: creating it writes only the configured
  setting on the existing repository, one write holding that field alone; a read compares it with
  GitHub and drift is corrected in place with one such write; destroying it writes nothing and
  only forgets it. A missing or hidden repository fails naming it, keeping GitHub's message; a
  refused token or permission says which, as for labels. Like labels, it can't be imported.
- New `config/github/repos.yaml`: `tackler`, `loom` and `temple`, each
  `delete_branch_on_merge: true`.
- Stage 2 gets a `repos` module with its own provider configuration `github.repos` and the
  ephemeral input `token_repos` (the stage command already passes it and gives the repos App a
  credential). It plans exactly one `github_repository_settings` per listed repository, without
  calling GitHub; a repository taken out plans a destroy that leaves GitHub untouched.

## Capabilities

### New Capabilities

- `github-repo-settings`: stage 2's repository settings from `config/github/repos.yaml`.

### Modified Capabilities

- `github-provider`: requirement "The provider is Tackler's own, with the label resource only"
  is removed and replaced by the added "The provider is Tackler's own, with the label and
  repository settings resources" (exactly `github_label` and `github_repository_settings`, no
  data source); "The provider adopts nothing" is modified to cover both resources; also added: "Repository settings are set on an existing repository
  only", "Repository settings are read first and only differences are written", "Taking
  repository settings out of the configuration changes nothing on GitHub", "GitHub's refusals of
  repository settings say what to check".
- `github-labels`: "Stage 2 is planned without GitHub" now also proposes the repository settings
  and takes the `repos` module's placeholder token.
- `stage-code`: "Each GitHub module holds only its own credential" gains the scenario "The repos
  module holds only the repos credential".

## Impact

- `internal/githubprovider` (new resource), `internal/testsupport/githubapi` (a repository's
  `delete_branch_on_merge`, read and patched).
- `tofu/2-workloads/` (providers, variables, main, `modules/repos`), `config/github/repos.yaml`,
  stage tests in `tests/behaviour/stages/` and provider tests in
  `tests/behaviour/github-provider/`.
- After the first Apply, `tackler` deletes merged branches; `loom` and `temple` are unchanged
  on GitHub (already on), now owned by Tackler's state. Needs the repos App installed on all
  three repositories with `administration: write` (its manifest already asks for it).
- Docs: `CLAUDE.md`, `docs/design.md`.
