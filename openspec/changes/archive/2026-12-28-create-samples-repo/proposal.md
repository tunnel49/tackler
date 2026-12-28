## Why

Small sample code bases, each with a well-formed Story and its Tasks as markdown files, need a repository of their own:
they belong to none of the others, and nothing depends on them.

Task: [tackler#470](https://github.com/tunnel49/tackler/issues/470), part of
[tackler#221](https://github.com/tunnel49/tackler/issues/221).

## What Changes

`config/github/repos.yaml` lists `samples` with `create`: public, without a template, with the settings of starling.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-repo-settings`: `samples` is created and has the settings of every other repository.

## Impact

`config/github/repos.yaml`, `tests/behaviour/stages/`, `docs/design.md`. Plan: stage 2 creates the repository and its
settings, and changes nothing else.
