## Why

loom's repo-setup, which wrote the repositories' own rulesets, is no longer run, so they can only
be changed by hand. Stage 2 is to manage them; loom-e2e's `loom-main` goes first, since no real
work depends on that repository. Issue: tackler#325.

## What Changes

- `config/github/rulesets.yaml` lists repositories' own rulesets by repository and name, with
  their branches and required checks. It holds loom-e2e's `loom-main`: `ci` and
  `pr-title / pr-title`.
- Stage 2's `repos` module manages them (`github_repository_ruleset`).
- An `import` block and a description take the live `loom-main` into the state. The same Apply
  removes from it the rules that the organization's `default-branch` ruleset holds too: deletion,
  force pushes, linear history and pull requests.

## Capabilities

### New Capabilities
- `github-rulesets`: which repositories' own rulesets stage 2 manages, and how the live ones are
  taken over.

### Modified Capabilities

## Impact

`config/github/rulesets.yaml`, `tofu/2-github/` (main, maintenance, imports, `modules/repos`),
`tests/behaviour/stages/`, `docs/design.md`, `CLAUDE.md`. No new App permission: the `repos` App
holds Administration write. It has to be installed on loom-e2e, as the read-only App. The first
Plan shows one import with an update.
