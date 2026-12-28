## Why

A label says what holds up the current focus, but the views of the Weave project, our board, don't show labels. Which
fields a view shows was set by hand, and got lost whenever a view was made again.

Task: [tackler#466](https://github.com/tunnel49/tackler/issues/466).

## What Changes

- `config/github/projects.yaml` can say which fields a view shows, in their order (`visible_fields`).
- All five views of the Weave project show the labels right after the title.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-projects`: views are planned with their visible fields, and those of the Weave project are listed.

## Impact

`config/github/projects.yaml`, `tofu/2-github/modules/planning`, the tests and the documentation. Live, one Apply of `2-github`:
five views changed in place. They keep their addresses.
