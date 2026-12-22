## Why

Tackler is taking the organization's GitHub Project over from loom (tackler#168). Stage 2 manages
the Weave project's title so far; its Status options and views, which shape the board, still
follow loom's `planning`. Issue: tackler#299.

## What Changes

- A project in `config/github/projects.yaml` may list its `status_options`, in order, and its
  `views`, each by a key of Tackler's own.
- Stage 2's module `planning` plans one `github_project_status_options` for each project that
  lists options and one `github_project_view` for each listed view.
- The live Weave project's Status options and its views `Board` (number 3) and `By type` (number
  14) are adopted with `import` blocks and descriptions. The options and `Board` don't change.
  `By type` is replaced once: GitHub doesn't show Tackler what it is grouped by.

Not here: the linked repositories, the issue types, and stopping loom's `planning` from setting the
same things.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `github-projects`: adds "Stage 2 plans the configured Status options and views", "Taking Status
  options or a view out of the configuration" and "The By type view is replaced once"; "The live
  Weave project is adopted unchanged" covers its Status options and `Board`.
- `github-labels`: "Stage 2 is planned without GitHub" lists the projects' Status options and views
  among what a first plan creates.

## Impact

`config/github/projects.yaml`, `tofu/2-workloads/` (module `planning`, `maintenance.tf`,
`imports/`), `tests/behaviour/stages/`, `docs/design.md`, `docs/owner-review.md`. No change to the
provider, Plan, Apply or an App manifest. After the merge: one Plan and Apply of stage 2.
