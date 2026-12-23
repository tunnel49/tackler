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

In the project-factory dataset (`config/gcp/project-factory/`), a unit is a directory
`folders/<unit>/` with a `.config.yaml`, and its projects are files beside it, so each project's
folder comes from where its file is (FAST allows both this and an explicit `parent`). The
unit's folder is named after the directory. A project file holds FAST's `services` and
Tackler's own `integrity_tier` and `data_class`, which become labels.

Stage `2-project-factory`'s read-write identity holds main's four unit roles on `units`
(`projectCreator`, `projectIamAdmin`, `serviceUsageAdmin`, `folderViewer`, inherited by each
unit folder), `cloudkms.admin`, `iam.workloadIdentityPoolAdmin` and `secretmanager.admin` for what a
project file may list, and `billing.user`, not FAST's `roles/owner`, `folderAdmin` and `tagUser` on its teams
folder. Being a project's creator (owner, by Google's default) is not relied on: a stage test
checks that every resource type the stage declares has its role configured.

A project file may also list FAST's `kms.keyrings` (location, keys, a key's `iam`) and
`workload_identity_pools` (template `github`, `attribute_condition`, `attribute_mapping`), with
one difference: a key's `iam` may name a GitHub environment's runs as `$github_environment:<pool>/<owner>/<repo>:<environment>`, which FAST v61.0.0 has no way to
reference yet (a TODO in its `modules/project-factory/projects.tf`). Key ring and key names are
opaque (above); FAST's names for them are the config keys.

A project file may list `secrets` too, for which FAST v61.0.0's project factory has no key. Their
form is that of FAST's own `secret-manager` module, of which Tackler takes `global_replica_locations`
(without a key of our own for a location) and `iam`, with the same way to name a GitHub environment.

### A stage for GitHub and the sign-in service

GitHub labels, repository settings and the sign-in service's Cloud Run service have a stage of
their own. FAST has no GitHub stage. Its name in FAST's pattern is `2-github`, a stage-2 peer of
`2-networking` and `2-security`: an organization-wide area with its own credentials. Its state
place is the managed folder `2-github/` in `iac-stage-state`.

The stage is for the GitHub organization's configuration (labels, repository settings,
rulesets, which Apps exist and where they are installed). The sign-in service is the part FAST
would place elsewhere: by FAST's logic it is an application, a project-factory project with its
own automation accounts and state. It stays in the GitHub stage until it moves out
(tackler#201), so `iac-github-rw` holds what deploys it (push to its image repository, act as
`tackler-web`, two custom Cloud Run roles), grants that go with it when it leaves.

### A stage per application

What an application has outside Google Cloud, such as weave's Temporal Cloud, has a stage of its own,
`3-<application>` (decision [0003](decisions/0003-stage-per-application/adr.md)), with its settings in
`config/<application>/`. FAST has nothing for services outside Google Cloud. Its stage 3 is for
workload infrastructure on top of the organization, one directory per kind, so the number fits.

### No CI/CD service accounts

FAST v61.0.0 has `iac-org-cicd-ro`/`-rw`, which CI/CD impersonates and which in turn act as
`iac-org-ro`/`-rw`. Tackler's GitHub runs act as the IaC accounts directly through workload
identity (the `plan` environment as each `-ro`, approved Apply runs as each `-rw`), so there is
no account in between.

### `iac-github-*` for the GitHub stage

The GitHub and sign-in stage (above), which FAST doesn't have, gets its IaC accounts under the
same pattern, `iac-github-ro`/`-rw`, display names "IaC service account for GitHub (…)." An application's stage gets them too: `iac-weave-ro`/`-rw`.

### Object roles on state places

FAST v61.0.0 gives each stage's `-rw` IaC account `roles/storage.admin` on its state place and on
the bucket for handed-on files, and each `-ro` its custom role `storageViewer`; it doesn't say
why. A state needs only its objects: Tackler gives `-rw` `roles/storage.objectUser` and `-ro`
`roles/storage.objectViewer` on its own place, and no custom role. `storage.admin` would also let
an account change its place's settings and who may reach it, or delete the bucket, and on the
shared bucket for handed-on files overwrite another stage's file. There, a stage reads what it
needs and writes only its own file (who writes which is decided when the files move,
tackler#173).

### `tackler-web`

The sign-in service's runtime identity keeps its name: it is not an IaC identity, and FAST has
no counterpart.

### Handed-on files as JSON

What a stage hands on is a JSON file read by Tackler's own commands. FAST writes
`<stage>.auto.tfvars` and `<stage>-providers.tf` for people to copy. The files' place and
name follow FAST: stage 0's is `tfvars/0-org-setup.auto.tfvars.json` in `iac-outputs`
(tackler#241). Its content keeps Tackler's keys, only what a later stage reads (`units_folder`,
`units`), not FAST's `folder_ids` and the rest of its `org-setup` outputs.

A stage's state place is likewise not a generated `<stage>-providers.tf` in `iac-outputs`: it is
committed beside the stage's code, `tofu/<stage>/state-place.json` (the bucket by its
`tackler-role` label, the prefix and the accounts), so a move is a change a pull request shows
and Plan seals (spec `state-move`). Plan and Apply find the bucket by listing the seed project's
buckets (`tacklerBucketLister`, which FAST's CI doesn't need).

Every state place has a prefix. FAST keeps `0-org-setup`'s state at the root of `iac-org-state`,
with no prefix; Tackler's is under the prefix `0-org-setup` there (tackler#236), so a place is
always a bucket and a prefix, and the object's name says which stage it is.

### Labels, not tags

Classification uses labels (`managed-by`, `tackler-*`). FAST's resource-manager tags come in
when a feature needs scoping, not as a rename.

### Grants under Tackler's own keys

The dataset files under `config/gcp/org-setup/` follow FAST's places and names, but the grants
in them keep Tackler's keys: `groups:` (a Cloud Identity group's address and its roles) and
`stages:` (a stage's read-write identity and its roles). FAST's `iam_by_principals` is
authoritative, a whole policy per principal; Tackler only adds members (spec `object-writes`),
so FAST's key would promise something Tackler doesn't do. The approver's GitHub ID,
`approver_github_id` in `cicd.yaml`, has no FAST counterpart.

### The bootstrap's values in one file

`bootstrap.env` on the branch `environment` is Tackler's own, not part of FAST's dataset. FAST's stage 0
generates the workflow files with these values in them, which ties the code to one organization. Three
of Tackler's workflows need what the bootstrap run
made (the sign-in provider, the seed project, the key ring) before any command runs. So these are in
one file, in the form GitHub's `GITHUB_ENV` takes, on a branch that holds only settings and has `main`'s
protection.

### No drift check for now

This page pins the FAST release compared with. When FAST releases again, compare by hand and
update it.

## Differences still to follow

Planned in [tackler#153](https://github.com/tunnel49/tackler/issues/153); each live change is
proposed on its own with its cost. Until done, they are what Tackler does today.

| Thing | Tackler today | FAST |
|---|---|---|
| Stages 0 and 1 | one stage, `0-org-setup` (stage 1 folded in; its key stays until tackler#176) | one stage, `0-org-setup` |
| Stage 2 | `2-github` | none; the name follows FAST's pattern (above) |
| Stage 3 | `3-weave`, one per application | one per kind of workload, none for services outside Google Cloud |
| IaC service accounts | `iac-org-*`, `iac-pf-*`, `iac-github-*` and `iac-weave-*`, as FAST | `iac-<stage>-rw`/`-ro` (`iac-pf-rw`/`-ro`) |
| State | stage 0 in `iac-org-state` and the later stages in a managed folder each of `iac-stage-state`, as FAST; the old state bucket, whose files delete themselves (tackler#311), stays until tackler#176 | a bucket for stage 0, one for later stages with a managed folder each, one for the handed-on files (opaque names kept) |
