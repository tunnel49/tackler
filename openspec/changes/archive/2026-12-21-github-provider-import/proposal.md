## Why

Tackler is to take over objects that already exist on GitHub (tackler#221, tackler#168), and
the sealed import flow that adopts live objects is on main (spec `stage-import`). Its last
missing piece is the provider: Tackler's GitHub provider refuses every import, so no existing
label can be adopted, and a label that already exists can't be created either. Issue: tackler#240.

## What Changes

- `github_label` can be imported by the id `<repository>/<name>`: the import reads the label as
  GitHub has it and writes nothing. A label that doesn't exist, a repository the token can't
  see and an id not of that form fail the import, naming what was wrong.
- `github_repository_settings` can be imported by the id `<repository>`: the import reads the
  repository's settings and writes nothing. A setting GitHub doesn't show to the token fails
  the import, naming the setting, rather than importing a value Tackler didn't read.
- **BREAKING** (spec only): the requirement "The provider adopts nothing" is removed.

No stage, workflow or Plan/Apply change: the stages adopt objects through `stage-import` as
they do today, now with a provider that can.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-provider`: adds requirements for importing a label and repository settings; removes
  "The provider adopts nothing".

## Impact

`internal/githubprovider` (label and settings resources), `tests/behaviour/github-provider/`,
`docs/design.md` (the provider's section), `CLAUDE.md` (the provider's line),
`docs/owner-review.md` (the old "No import" entry).
