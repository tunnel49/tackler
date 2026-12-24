## Why

Issues that belong to no single repository move to weave
([loom#111](https://github.com/tunnel49/loom/issues/111)). GitHub drops a label from a moved issue
unless the new repository has one of the same name, and weave has neither `idea` nor `outdated`.

Task: [#361](https://github.com/tunnel49/tackler/issues/361).

## What Changes

- Stage 2 gives weave the labels `idea` and `outdated`, the same as in loom.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-labels`: adds "Weave has loom's labels for ideas and outdated issues". Two scenarios no
  longer assume that every configured label is tackler's.

## Impact

- `config/github/labels.yaml`. One stage 2 Apply creates two labels.
