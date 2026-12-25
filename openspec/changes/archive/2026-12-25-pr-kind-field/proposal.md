## Why

On the Weave board, a pull request that records a decision, one that proposes what to build and one that
builds it look the same, though they ask for different kinds of review. Only the title tells them apart.

Task: [tackler#397](https://github.com/tunnel49/tackler/issues/397), part of
[loom#622](https://github.com/tunnel49/loom/issues/622).

## What Changes

- `config/github/projects.yaml` can list single-select fields for a project (`fields`), which stage 2 makes and keeps.
- The Weave project gets the field `PR kind`: Decision, Design, Code or Other.
- Its views `Pull requests` and `Needs approval` are grouped by that field.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-projects`: fields are planned, and one taken out stays on GitHub; the two views are grouped by `PR kind`.
- `github-labels`: what a plan without GitHub proposes includes the fields.

## Impact

- `config/github/projects.yaml`, `tofu/2-github/modules/planning` and `docs/design.md`.
- Live, one Apply of `2-github`: one field made and two views made again, since GitHub can't change what a view is
  grouped by. Both views get new addresses.
- The field stays empty until loom's intake sets it ([loom#623](https://github.com/tunnel49/loom/issues/623)).
