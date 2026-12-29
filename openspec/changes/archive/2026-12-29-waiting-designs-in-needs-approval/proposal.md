## Why

On 2026-12-29 the board's view `Needs approval` was empty all afternoon, while two designs waited on their issues. The view
lists only pull requests, but a change's design is in its issue now.

Task: [tackler#479](https://github.com/tunnel49/tackler/issues/479).

## What Changes

- The view `Needs approval` also lists the open issues with the label `needs-approval`.
- loom, tackler, weave and dialekt have that label in `config/github/labels.yaml`. loom's and dialekt's live ones are
  imported.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-labels`: tackler and weave have one label more, and loom's and dialekt's are adopted.
- `github-projects`: the filter of the view `Needs approval`.

## Impact

`config/github/`, `tofu/2-github/maintenance.tf` with two descriptions in `imports/`, the tests and `docs/design.md`. Live, one
Apply of `2-github`: two labels imported, two made and one view's filter changed. No view is made again.
