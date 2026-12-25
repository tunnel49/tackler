## Why

A design gets a page that reads it aloud, with the sound inside. These pages would fill loom's pull requests and
history, so they get a repository of their own, `recordings`, whose GitHub Pages site shows them.

Task: [tackler#401](https://github.com/tunnel49/tackler/issues/401), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- `config/github/repos.yaml` lists `recordings` with `create`: public, without a template, so it starts with a README.
  Its settings are those of weave.
- It has no topic. The topic `loom` marks the repositories that Loom's agents and setup work on.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-repo-settings`: `recordings` is created and has the settings of every other repository.

## Impact

`config/github/repos.yaml`, `tests/behaviour/stages/`, `docs/design.md`. Plan: stage 2 creates the repository and its
settings, two objects, and changes nothing else. It has no ruleset of its own: the organization's ruleset protects every
default branch. Tackler has no setting for GitHub Pages, so its source is chosen once by hand.
