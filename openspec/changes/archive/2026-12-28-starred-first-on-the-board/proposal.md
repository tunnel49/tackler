## Why

On 2026-12-27 about 60 pull requests were open, and many waited for an approval. A few of them hold up the current focus
([loom#453](https://github.com/tunnel49/loom/issues/453)), and nothing on the board says which. The label `⭐focus` marks
them in loom since 2026-12-28, made by hand, but no view shows what carries it.

Task: [tackler#458](https://github.com/tunnel49/tackler/issues/458).

## What Changes

- The Weave project gets a view `Starred`: a table of the open issues and pull requests with the label `⭐focus`.
- loom, tackler and weave have that label in `config/github/labels.yaml`. loom's live one is imported.

GitHub refuses a label whose name is only an emoji, and can't group a view by labels.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-labels`: tackler and weave have one label more, and loom's is adopted.
- `github-projects`: the scenarios that list the Weave project's views have one more.

## Impact

`config/github/`, `tofu/2-github/maintenance.tf` with a description in `imports/`, the tests and `docs/design.md`. Live, one
Apply of `2-github`: one label imported, two labels and one view made. No view is made again.
