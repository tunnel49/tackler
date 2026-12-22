## Why

Tackler is to take over the organization's GitHub Project from loom (tackler#168). Its provider
can manage a project, but no stage uses that yet. This change makes stage 2 manage the live Weave
project's title and short description, the smallest part that shows the planning App's access
works. Issue: tackler#287.

## What Changes

- `config/github/projects.yaml` lists GitHub Projects by a key of Tackler's own (`weave`), each
  with its `number`, `title` and `short_description`.
- Stage 2 gets the module `planning`, with its own GitHub provider configuration and token
  (`token_planning`, which Plan and Apply already hand on): one `github_project` per listed
  project.
- The live Weave project (number 2) is adopted: an `import` block in
  `tofu/2-workloads/maintenance.tf` and its description. Nothing on GitHub changes.

Not here: the Status options, views, linked repositories and issue types (later Tasks of
tackler#168). loom's `planning` keeps setting the same values until those have moved.

## Capabilities

### New Capabilities
- `github-projects`: adds "Stage 2 plans the configured projects", "A changed project is
  corrected in place", "A project taken out of the configuration is left as it is", "Stage 2
  plans projects without GitHub" and "The live Weave project is adopted unchanged".

### Modified Capabilities
- `github-labels`: "Stage 2 is planned without GitHub" lists the projects among what a first plan
  creates.
- `stage-code`: "Each GitHub module holds only its own credential" also names the module
  `planning`.

## Impact

`config/github/projects.yaml`, `tofu/2-workloads/` (the module, its provider configuration and
input, `maintenance.tf`, `imports/`), `tests/behaviour/stages/`, `docs/design.md`,
`docs/owner-review.md`, `CLAUDE.md`. No change to the provider, Plan, Apply or an App manifest.
After the merge: one Plan and Apply of stage 2, an import only.
