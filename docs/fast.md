# Tackler and Fabric FAST

Tackler follows Google's [Cloud Foundation Fabric FAST](https://github.com/GoogleCloudPlatform/cloud-foundation-fabric/tree/master/fast)
for naming and layout (`CLAUDE.md`), except where this page says it keeps its own way. Read
this page before proposing a FAST name or layout: a kept difference is a design choice, not
drift to fix.

Compared with FAST release **v61.0.0** (commit
[`f806fa5`](https://github.com/GoogleCloudPlatform/cloud-foundation-fabric/tree/v61.0.0/fast)).
When FAST releases again, compare once more and update the release here. The plan for the
differences still to follow: [tackler#153](https://github.com/tunnel49/tackler/issues/153).

## Kept differences

### Opaque, random IDs for anything global and permanent

Project IDs, the state bucket, the key ring and its keys are named `t49-` and six random
lowercase letters or digits (the bucket `t49-tackler-state-` and six), chosen once and kept for
the object's life. What an object is for goes in its display name, its labels and its key in
`config/`, never in its ID.

Why: these IDs are global, can never change, and stay taken after deletion (30 days for a
project), so a meaningful ID would be wrong for good once the object's purpose changed.

FAST does the opposite (`<prefix>-prod-iac-core-0`, buckets `<prefix>-…-iac-org-state`), so
FAST's names apply only to what can carry them: display names, labels and config keys.

Specs: `unit-projects` (requirement "A project's ID is random and kept for its life"),
`organization-baseline` ("The logs project's ID is random and kept for its life"),
`bootstrap-program` ("The new-organization run picks opaque names once and keeps them"). The
seed project, made by hand before the bootstrap run, gets an ID chosen the same way
(`docs/bootstrap.md`).

### The `foundation` folder

The seed and logs projects sit in a folder `foundation` under the organization. FAST's default
puts its core projects at the organization root, but it allows a folder `parent`, so this is a
setting FAST supports. `foundation` has no grants or policies of its own; it keeps the shared
projects apart from `units`.

### Units, not teams

The folder `units` and one folder per unit inside it (FAST: `Teams`). Tackler's units are
isolation boundaries with an integrity tier, not teams; the term is used throughout the specs.

### A stage for GitHub and the sign-in service

GitHub labels and the sign-in service's Cloud Run service have a stage of their own. FAST has
no GitHub stage; the stage's name is chosen when it moves (tackler#153).

### `tackler-web`

The sign-in service's runtime identity keeps its name: it is not an IaC identity, and FAST has
no counterpart.

### Handed-on files as JSON

What a stage hands on is a JSON file read by Tackler's own commands. FAST writes
`<stage>.auto.tfvars` and `<stage>-providers.tf` for people to copy. Only the files' place
follows FAST: the bucket for handed-on files.

### Labels, not tags

Classification uses labels (`managed-by`, `tackler-*`). FAST's resource-manager tags come in
when a feature needs scoping, not as a rename.

### The configuration: FAST's datasets, with Tackler's differences

The configuration follows FAST's dataset layout in two datasets, `config/gcp/org-setup/` (what
FAST's `0-org-setup` reads) and `config/gcp/project-factory/` (the units' folders and projects),
with these differences:

- **Place and names:** under `config/gcp/`, named without FAST's stage numbers, so the data
  doesn't move when Tackler's stages are renamed (FAST keeps a dataset under its stage).
- **`tackler:` in `defaults.yaml`:** the approver's GitHub ID, which no FAST file has a place
  for. The organization ID, billing account and alert address stay repository variables, not
  `defaults.yaml` keys.
- **`iam_by_principals` everywhere, granted additively:** FAST's key is authoritative per role
  and FAST writes `iam_bindings_additive` on the billing account; Tackler grants one member at a
  time (spec `object-writes`) and uses one key in every file.
- **Classes as labels:** a project's `integrity-tier` and `data-class` are its `labels`; FAST
  has no classes.
- **A project's unit is its directory** (`projects/<unit>/<name>.yaml`); FAST keeps
  `projects/` flat with a `parent:` key. The directory must be a unit (`folders/<unit>/`).
- **No `name` for core projects:** their IDs are random, so the files hold only
  `descriptive_name`.
- **No schema validation:** the files aren't checked against FAST's JSON schemas. Instead each
  stage refuses, by name, a file or key it doesn't apply.

### No drift check for now

This page pins the FAST release compared with. When FAST releases again, compare by hand and
update it.

## Differences still to follow

Planned in [tackler#153](https://github.com/tunnel49/tackler/issues/153); each live change is
proposed on its own with its cost. Until done, they are what Tackler does today.

| Thing | Tackler today | FAST |
|---|---|---|
| Stages 0 and 1 | `0-bootstrap`, `1-resman` | one stage, `0-org-setup` |
| Unit projects | in `2-workloads` | their own stage, `2-project-factory` |
| IaC service accounts | `tackler-<stage>-rw`/`-ro` | `iac-<stage>-rw`/`-ro` |
| State | one bucket, a prefix per stage | a bucket for stage 0, one for later stages with a managed folder each, one for the handed-on files (opaque names kept) |
| Display names | `t49-seed`, `t49-logs` | `t49-prod-iac-core-0`, `t49-prod-audit-logs-0` |
| First run | stage 0 limited to `bootstrap.targets` | the whole stage 0 ([tackler#155](https://github.com/tunnel49/tackler/issues/155)) |
