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

## Differences still open

Each of these is proposed on its own with its reason and cost, and the owner decides
([tackler#153](https://github.com/tunnel49/tackler/issues/153)). Until then they are what
Tackler does today, not kept differences.

| Thing | Tackler | FAST |
|---|---|---|
| Stages 0 and 1 | `0-bootstrap`, `1-resman` | one stage, `0-org-setup` |
| Stage 2 | `2-workloads` (unit projects, GitHub labels, sign-in service) | `2-project-factory` (projects); FAST has no GitHub stage |
| Configuration | `config/gcp/org.yaml`, `config/gcp/units.yaml` | a dataset tree (`defaults.yaml`, `organization/org-policies/<service>.yaml`, `folders/`, `projects/`) |
| IaC service accounts | `tackler-<stage>-rw`/`-ro`, `tackler-web` | `iac-<stage>-rw`/`-ro` |
| State | one bucket, a prefix per stage | one bucket for stage 0, one for later stages with a managed folder each, one for the files handed on |
| Handed-on files | `outputs/<stage>.json`, read by Tackler's commands | `<stage>.auto.tfvars` and `<stage>-providers.tf`, copied by people |
| Folders | `foundation` (seed and logs projects; no grants or policies of its own), `units` | core projects at the organization root by default (a folder `parent` is allowed); `Networking`, `Security`, `Teams` |
| Display names | `t49-seed`, `t49-logs` | `prod-iac-core-0`, `prod-audit-logs-0` |
| Classification | labels `managed-by`, `tackler-*` | resource-manager tags for scope |
| First run | stage 0 limited to `bootstrap.targets` | the whole stage 0 ([tackler#155](https://github.com/tunnel49/tackler/issues/155)) |
