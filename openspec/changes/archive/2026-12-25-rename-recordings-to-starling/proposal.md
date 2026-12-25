## Why

The repository that holds the pages that read designs aloud gets a name of its own, `starling`, after a bird that copies
any voice it hears. The name is part of every page's address, and the site's old addresses stop working after a rename.
So it changes now, while only one test page is there.

Task: [tackler#405](https://github.com/tunnel49/tackler/issues/405), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- `config/github/repos.yaml` lists `starling` in place of `recordings`, with the same settings.
- `tofu/2-github/maintenance.tf` has a `moved` block for the repository and one for its settings. So OpenTofu renames the
  live repository, and doesn't make a second one.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-repo-settings`: a listed repository is renamed in place, and `recordings` is now `starling`.

## Impact

Plan: stage 2 updates the repository in place, and replaces its settings. The provider writes nothing when settings are
taken out, so the replacement only sends them again under the new name. GitHub keeps the history, the pull requests and
the Pages source, and forwards the old repository's address, but not the site's.
