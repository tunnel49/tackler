## Why

Some decisions bind more than one repository, so no repository is their home. They get one of their
own, `weave`, which loom#111 planned. Issue: tackler#344.

## What Changes

- `config/github/repos.yaml` lists `weave` with `create`: public, without a template, so it starts
  with a README. Its settings are those of loom and temple.
- It has no topic. The topic `loom` marks the repositories Loom's agents, setup and audit work on.

## Capabilities

### New Capabilities

### Modified Capabilities
- `github-repo-settings`: `weave` is created and has the settings of every other repository.
- `github-labels`: the plan without GitHub also holds the repositories to create.

## Impact

`config/github/repos.yaml`, `tests/behaviour/stages/`, `docs/design.md`. Plan: stage 2 creates the
repository and its settings, two objects, and changes nothing else. No ruleset of its own: the
organization's ruleset protects every default branch. Labels and the link to the Weave Project are
not part of this change.
