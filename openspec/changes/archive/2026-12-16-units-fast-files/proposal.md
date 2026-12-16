## Why

Tackler follows Fabric FAST's layout (tackler#153). After the organization's configuration
(`config/gcp/org-setup/`), the units are the last configuration not in FAST's form:
`config/gcp/units.yaml`. This small move puts them in FAST's project-factory dataset, with the
same content and no rule changes.

## What Changes

- `config/gcp/units.yaml` becomes `config/gcp/project-factory/` (FAST v61.0.0,
  `stages/2-project-factory/datasets`): a directory `folders/<unit>/` with a `.config.yaml` is
  a unit, and each other `folders/<unit>/<name>.yaml` is one of its projects (FAST's
  folder-hierarchy form: the project's folder is where its file is).
- A project's `apis` is now FAST's `services`; `integrity_tier` and `data_class` stay as they
  are (`docs/fast.md`).
- Stage 1 reads its units and stage 2 its projects from there. Same units, same projects, same
  addresses: the next Plan shows no change.

## Capabilities

### Modified Capabilities

- `unit-folders`, `unit-projects`, `github-labels`, `github-repo-settings`: requirements naming
  `config/gcp/units.yaml` name `config/gcp/project-factory/`.

## Impact

`config/gcp/`, `tofu/1-resman/units.tf`, `tofu/2-workloads/main.tf` and `modules/unit`, the
stage test harness (a scenario brings its own `project-factory/` directory), the scenarios'
fixtures and helper modules, docs.
