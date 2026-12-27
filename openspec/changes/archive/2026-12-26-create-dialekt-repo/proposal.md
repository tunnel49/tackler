## Why

dialekt is a language for executable specifications that knows no domain. Its first goal is to run its own
specification, and loom and others are to be tested with it. If it lived in loom, loom's tests would depend on code
from the repository they test, and dialekt would change with loom. So it gets a repository of its own from the start.

Task: [tackler#432](https://github.com/tunnel49/tackler/issues/432), part of
[loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

- `config/github/repos.yaml` lists `dialekt` with `create`: public, without a template, so it starts with a README.
  Its settings are those of weave.
- `config/github/rulesets.yaml` gives it the ruleset `loom-main` with the checks of loom-e2e: `ci` and the title check.
  Its first pull request brings both workflows.
- It has no topic. The topic `loom` marks the repositories that loom's own setup takes. Loom lists it by name instead,
  as it does tackler and weave.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-repo-settings`: `dialekt` is created and has the settings of every other repository.
- `github-rulesets`: `dialekt`'s default branch requires `ci` and the title check.

## Impact

`config/github/repos.yaml`, `config/github/rulesets.yaml`, `tests/behaviour/stages/`, `docs/design.md`. Plan: stage 2
creates the repository, its settings and its ruleset, three objects, and changes nothing else.
