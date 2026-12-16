# Design

## Context

Stage 0 reads `config/gcp/org.yaml` (approver, logs, policies, groups, contacts, stages' roles),
stage 1 reads `config/gcp/units.yaml` (the units), stage 2 reads both (the approver for the
sign-in service, the units' projects). All three read with `yamldecode(file(...))` from the
repository, never from Google Cloud. Resource addresses are derived from the configuration's
keys (`google_organization_iam_member.groups["<address> <role>"]`,
`google_project_iam_member.stage["bootstrap-rw <role>"]`, `google_org_policy_policy.boolean["<constraint>"]`,
`google_folder.unit["<unit>"]`, `module.unit["<unit>"].module.project["<name>"]`), and
`bootstrap.targets` lists some of them. FAST v61.0.0's datasets, compared from
`fast/stages/0-org-setup/datasets/classic` and `fast/stages/2-project-factory/datasets/classic`
and their `schemas/`, hold the same facts in other files and shapes.

The behaviour tests copy `config/` into a temporary tree; a scenario replaces `org.yaml` or
`units.yaml` with its own (`<scenario>.org.yaml`, `<scenario>.units.yaml`), and helper modules
(`0-bootstrap/set-logs-project`, `0-bootstrap/set-policies`, `1-resman/take-lab-out`, stage 2's
rename helpers) rewrite those files between runs.

## Goals / Non-Goals

**Goals:** every key of `org.yaml` and `units.yaml` in FAST's file and shape; the same planned
objects at the same addresses; every Tackler-specific choice named and recorded in `docs/fast.md`.

**Non-Goals:** renaming any stage, identity, folder, project or display name (#171 to #177);
any org policy content (#152); moving settings (organization ID, billing account, alert address,
locations) from repository variables into the configuration; running FAST's own modules on the
dataset.

## Decisions

### 1. Two datasets under `config/gcp/`, named after the FAST stages that own the data

`config/gcp/org-setup/` holds what FAST's `0-org-setup` dataset holds (organization, policies,
billing account, the top-level `units` folder, the core projects); `config/gcp/project-factory/`
holds what FAST's `2-project-factory` dataset holds (the units' folders and projects). Stage 0
reads `org-setup`; stage 1 reads `project-factory/folders/`; stage 2 reads
`project-factory/projects/` and `org-setup/defaults.yaml` (the approver).

Alternatives:
- *FAST's place, `tofu/<stage>/datasets/classic/`.* Rejected: Tackler's stages don't match
  FAST's yet (0 and 1 are FAST's one `0-org-setup`; 2 holds the project factory and GitHub),
  so the data would sit in the wrong stage and move again with each stage rename; stage 2
  reads stage 0's data; `config/` is already "what to manage, as data", and the test harness
  and the bootstrap program copy it whole.
- *One dataset at `config/gcp/`.* Rejected: FAST's nesting makes unit folders
  `folders/units/<unit>/` beside the core folders, so stage 0 would have to skip stage 1's
  subtree; and when stage 2's projects become FAST's `2-project-factory` stage
  (tackler#153), its data is already its own dataset.

Names: the directory names drop FAST's stage numbers (`org-setup`, `project-factory`), because
Tackler's numbers differ until the stage renames; recorded in `docs/fast.md`.

### 2. Where each key goes

| Today | Now | FAST's slot |
|---|---|---|
| `org.yaml` `approver_github_id` | `org-setup/defaults.yaml` `tackler.approver_github_id` | none (Decision 3) |
| `logs.project` | `org-setup/projects/core/log-0.yaml` `descriptive_name` | FAST's display name key; no `name` (the ID is random) |
| `logs.retention_days` | `log-0.yaml` `log_buckets.audit-logs.retention` | as FAST's `log-0` |
| `policies.enforce` / `policies.allow` | `org-setup/organization/org-policies/<service>.yaml`: `iam`, `compute`, `storage`, `sql`, `gcp`; `<constraint>: { rules: [ { enforce: true } ] }` or `{ rules: [ { allow: { values: [...] } } ] }` | as FAST |
| `groups.organization` | `org-setup/organization/.config.yaml` `iam_by_principals`, keys `group:<address>` | as FAST |
| `groups.billing_account` | `org-setup/billing-accounts/default.yaml` `iam_by_principals` | FAST's classic dataset writes `iam_bindings_additive` here; Tackler uses one shape everywhere (Decision 4) |
| `contacts.alerts` | `organization/.config.yaml` `contacts`, key `$email_addresses:alerts` | as FAST; the value comes from the setting `ALERT_EMAIL`, not FAST's `context` |
| `stages.seed_project.bootstrap-rw` | `org-setup/projects/core/iac-0.yaml` `iam_by_principals` | as FAST's `iac-0`; the file holds no project settings (the seed is made by hand) |
| `stages.organization.bootstrap-rw` | `organization/.config.yaml` `iam_by_principals` | as FAST |
| `stages.units_folder.resman-rw` | `org-setup/folders/units/.config.yaml` `iam_by_principals` (with `name: units`) | as FAST's `folders/teams` |
| `stages.billing_account.*` | `billing-accounts/default.yaml` `iam_by_principals` | see groups |
| `units.yaml` `<unit>` | `project-factory/folders/<unit>/.config.yaml` (`name: <unit>`, `parent: $folder_ids:units`) | as FAST's `team-a` |
| `<unit>.projects.<name>.apis` | `project-factory/projects/<unit>/<name>.yaml` `services` | as FAST |
| `integrity_tier`, `data_class` | the same file's `labels` `integrity-tier`, `data-class` | FAST has no classes; labels are the closest slot, and these are the labels the project already carries |

The identities are written as FAST writes its IaC accounts,
`$iam_principals:service_accounts/iac-0/tackler-<stage>-rw` (`iac-0` is the seed project's
key, `projects/core/iac-0.yaml`), with today's account names; #171 to #177 rename them.

The comments of `org.yaml` move with their keys (for example, why
`iam.disableCrossProjectServiceAccountUsage` is not listed goes into `iam.yaml`). Each FAST file
keeps FAST's `yaml-language-server` comment only if Decision 7's option is taken.

### 3. The approver in `defaults.yaml`, under `tackler:`

FAST's schemas forbid unknown keys everywhere, and none has a place for "the GitHub user whose
own run is approved". Candidates: `cicd.yaml` (FAST's CI/CD workflows; closest in meaning, but
its schema requires provider files, service accounts and a workload identity provider Tackler
doesn't describe there), `defaults.yaml` `context` (only fixed kinds of reference, none a
GitHub user), or a file of Tackler's own. `defaults.yaml` is FAST's dataset-wide settings file
and can't be schema-valid in Tackler anyway (FAST requires `global.billing_account` and
`global.organization.id`, which stay repository variables), so the one Tackler-only key goes
there, under a single `tackler:` key that marks it as not FAST's.

### 4. FAST's `iam_by_principals`, applied additively

FAST's `iam_by_principals` is authoritative per role; Tackler grants only with
`google_*_iam_member` (spec `object-writes`), so the same key is read as additive grants. One
key everywhere is simpler to read and check than FAST's mix (`iam_bindings_additive` on the
billing account, `iam_by_principals` elsewhere). Recorded in `docs/fast.md`.

In each file, a key is either `group:<address>` (organization and billing account only) or one
of the three read-write identities' references; anything else is refused (spec
`organization-baseline`, `stage-access`). This replaces today's split between `groups:` (bare
addresses, a member type refused) and `stages:` (identity keys).

### 5. Addresses are kept

The stage code derives the same `for_each` keys as today from the new shapes: the group's
address without `group:`, the identity as `bootstrap-rw`/`resman-rw`/`workloads-rw`, the
constraint name, the unit and project names. `bootstrap.targets` doesn't change. The spec
requirement "Moving the configuration changes no planned object" checks it against plans
recorded before the move: before the code changes, the apply loop records, for each stage
planned with its test inputs and the repository's configuration (stage 0 also limited to
`bootstrap.targets`), the planned objects' addresses and configured values (values the stand-in
provider makes up are left out) as test fixtures; the test compares the new plan with them.

### 6. A unit is a directory; the files say only what FAST would

Units are the directories `project-factory/folders/<unit>/` holding a `.config.yaml`, as FAST
maps folders; a project's unit is its directory under `projects/` (FAST's project factory keeps
`projects/` flat with a `parent:` key; the issue's `projects/<group>/<project>.yaml` and
Tackler's specs group by unit). Stage 2's units are the folders, so a unit with no projects is
still named when stage 1 hasn't handed it on, and a `projects/<x>/` with no folder `<x>` is
refused rather than waiting forever for a folder no stage makes. The folder files carry FAST's `name` and `parent`, fixed to the
directory and `$folder_ids:units`, so the file can't say something the stage doesn't do.

### 7. What a stage doesn't apply is refused; schema validation is an option, not adopted

A dataset in FAST's layout invites FAST's keys (`iam`, `org_policies` in a project, `deny`
rules, `projects/core/billing-0.yaml`). Ignoring them would show a configuration that isn't in
force, so each stage refuses a file it doesn't read and a key it doesn't apply, naming both
(spec `stage-code`, `organization-baseline`, `unit-folders`, `unit-projects`), and stage 0
refuses a file left directly in `config/gcp/` (the old files).

Option, not adopted: validate each file against FAST's JSON schemas, vendored at v61.0.0
(about a dozen `*.schema.json` files). Cost: the schemas use draft-07 with `$ref`,
`patternProperties` and `oneOf`; Go tools are standard library only, so it needs a hand-written
validator subset or a dependency, plus a vendoring and update step on each FAST release, and an
exception for `defaults.yaml` (Decision 3). Gain over Tackler's own refusals: little, since
Tackler applies a small subset and already refuses the rest. Cheap part that may be taken
separately: the `# yaml-language-server: $schema=<FAST v61.0.0 raw URL>` comment in each
schema-valid file, for editors only.

## Risks / Trade-offs

- [A derived key differs from today's, so a plan replaces grants or policies] → the recorded
  plans (Decision 5) fail the test before merge; the first Plan after merge must show "No
  changes" for all three stages before anything else is applied.
- [The refusals reject a FAST file someone copies in] → intended; the message names the file and
  key, and `docs/fast.md` lists what Tackler applies.
- [Groups now need `group:`; a bare address that was accepted is refused] → the repository's
  configuration is converted in the same change; only a hand edit could hit it, and the
  message names the entry.
- [The test fixtures (about 15 `*.org.yaml`/`*.units.yaml` files and four helper modules)
  move with the code] → they are part of the test list; the harness replaces a dataset
  directory instead of one file.

## Migration Plan

Repository only, one pull request: the datasets, the stage code that reads them, the fixtures
and recorded plans, the docs. Nothing moves in any state. After merge, Plan must show no change
for stages 0, 1 and 2 (the issue's "Done when"). Rollback: revert the pull request; nothing in
Google Cloud depends on where the data lived.
