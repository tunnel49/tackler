## Why

The environment `approve-task` in loom decides who may approve a Task ([loom#839](https://github.com/tunnel49/loom/issues/839)).
It is made by hand for the trial of signing Tasks. In Tackler's configuration, changing who may approve takes a reviewed
pull request and an Apply.

Task: [tackler#476](https://github.com/tunnel49/tackler/issues/476).

## What Changes

- New file `config/github/environments.yaml`: per repository, its environments by name, each with its reviewers,
  whether people may approve their own run, whether administrators may skip the approval, and its branches. All four
  are written out for each environment.
- Its first entry is loom's `approve-task`: a person as required reviewer, who may approve a run they started, no way
  past it for administrators, and only the branch `main`.
- The live environment is imported as it is, so the Apply writes nothing to GitHub.

The other environments follow in [tackler#324](https://github.com/tunnel49/tackler/issues/324).

## Capabilities

### New Capabilities

- `github-environments`: the environments stage `2-github` manages, and how the live ones are taken over.

### Modified Capabilities

None.

## Impact

- `config/github/environments.yaml`, `tofu/2-github` (the module `repos`, an `import` block and a description), their
  tests, `docs/design.md`, and the row in `docs/settings-by-hand.md`, which goes away.
- It needs the change `repository-environments` first, then an Apply of `2-github`. If the live environment isn't as
  described, that Apply stops before it writes anything.
