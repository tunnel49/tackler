# Proposal

## Why

Tackler follows Google's Cloud Foundation Fabric FAST for naming and layout ([tackler#153](https://github.com/tunnel49/tackler/issues/153)), but its Google Cloud configuration is two files of its own shape, `config/gcp/org.yaml` and `config/gcp/units.yaml`, where FAST (release v61.0.0) keeps the same facts in a dataset tree: `defaults.yaml`, `organization/.config.yaml`, `organization/org-policies/<service>.yaml`, `billing-accounts/`, `folders/<folder>/.config.yaml` and `projects/<group>/<project>.yaml`. Issue [tackler#170](https://github.com/tunnel49/tackler/issues/170) moves the data into that layout now, before the stage, service account and state renames (tackler#171 to #177), so each of those later changes edits files that already sit where FAST puts them.

Only where and in what shape the data lives changes: every stage's plan against today's state shows no change.

## What Changes

- **BREAKING** (repository layout only): `config/gcp/org.yaml` and `config/gcp/units.yaml` are gone. The configuration is two datasets under `config/gcp/`, each in the layout of the FAST stage that owns the same data:
  - `config/gcp/org-setup/` (FAST `0-org-setup`): `defaults.yaml` (the approver's GitHub ID, under a `tackler:` key FAST doesn't have), `organization/.config.yaml` (essential contacts; the roles of the admin groups and of `tackler-bootstrap-rw` on the organization, as `iam_by_principals`), `organization/org-policies/<service>.yaml` (today's policies, one file per service, in FAST's `rules:` shape), `billing-accounts/default.yaml` (roles on the billing account), `folders/units/.config.yaml` (the `units` folder and `tackler-resman-rw`'s role there), `projects/core/iac-0.yaml` (the seed project: `tackler-bootstrap-rw`'s roles there) and `projects/core/log-0.yaml` (the logs project's display name and the audit bucket's retention).
  - `config/gcp/project-factory/` (FAST `2-project-factory`): `folders/<unit>/.config.yaml` (one per unit; stage 1's folders) and `projects/<unit>/<name>.yaml` (a unit's projects: `services`, and the classes as the labels `integrity-tier` and `data-class` they already become).
- Principals are written as FAST writes them: groups as `group:<address>`, Tackler's identities as `$iam_principals:service_accounts/iac-0/tackler-<stage>-rw`, the alert contact as `$email_addresses:alerts`. Today's refusals keep their meaning in the new shape (a read-only or unknown identity, a person, an address as a contact).
- New refusals that keep the dataset honest: a file or key a stage doesn't apply (FAST has many Tackler doesn't), an org policy rule other than an enforced on/off rule or an allow list, a unit folder whose `name` or `parent` isn't its own, and a file left directly in `config/gcp/` (the old files) each stop the plan, naming the file and key.
- Every stage's plan of the repository's configuration is the same, object by object, as before the move (checked against plans recorded before it).
- `docs/fast.md`: the configuration row leaves "still to follow"; the kept differences gain the dataset's (two datasets under `config/gcp/`, the `tackler:` key, the classes as labels, the unit as the project's directory, grants additive, no schema validation).

Not in this change: no stage, service account, folder or project is renamed (#171 to #177); no org policy is added, removed or changed (#152); no setting (organization ID, billing account, alert address) moves into the configuration.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `organization-baseline`: modifies "The admin groups get their configured roles, as groups only" (groups as `group:<address>` in the organization and billing account files), "The configured organization policies are in force" (the org policy files), "The logs project is stage 0's, in `foundation`, with billing" and "Audit logs are kept in the bucket `audit-logs`" (`projects/core/log-0.yaml`), "Google's mail goes to the configured contacts" (`$email_addresses:alerts`); adds "Only on/off and allow-list rules are configured".
- `stage-access`: modifies "A read-only identity reaches only its own stage's state and lists the bucket", "Read-write identities keep main's access", "The configuration cannot widen a read-only identity", "Stage 0's read-write identity can manage the organization baseline", "Stage 0's read-write identity can make the image repository", "No read-only identity reaches the sign-in service's objects" and "Stage 2's read-write identity deploys the sign-in service" (the configuration's files and the identities' references).
- `stage-code`: modifies "Kept objects are named from inputs, never anew" and "Stage 0 makes the `units` folder"; adds "The configuration is FAST's dataset and nothing else" and "Moving the configuration changes no planned object".
- `bootstrap-targets`: modifies "The bootstrap set lets Apply run stage 0" (the roles' files).
- `signin-service`: modifies "The service is given its settings and no secret" (the approver from `defaults.yaml`).
- `unit-folders`: modifies "Stage 1 makes a folder for each unit" (a unit is a folder of the project-factory dataset); adds "A unit folder's file names its own folder inside `units`".
- `unit-projects`: modifies "Stage 2 makes each listed project in its unit's folder" (a project is a file `projects/<unit>/<name>.yaml`, its classes its labels; a project directory that is no unit is refused), "A unit stage 1 has not handed on gets no projects, by name" (a unit is a folder of the dataset, with or without projects) and "A project entry that breaks the rules is refused".
- `github-labels`: modifies "Stage 2 is planned without GitHub" (its scenario names `config/gcp/` in place of `units.yaml`).
- `github-repo-settings`: modifies "Stage 2 plans repository settings without GitHub" (likewise).

## Impact

- Stage code: `tofu/0-bootstrap/` (locals, checks, access, organization, seed: what it reads and checks; resource addresses kept), `tofu/1-resman/units.tf`, `tofu/2-workloads/` (main, signin, modules/unit and modules/project descriptions), `tofu/0-bootstrap/bootstrap.targets` unchanged.
- `config/gcp/`: the two datasets replace `org.yaml` and `units.yaml`.
- Tests: `tests/behaviour/stages/` (the harness's per-scenario configuration becomes a per-scenario dataset; every `*.org.yaml`, `*.units.yaml` fixture and the helper modules `set-logs-project`, `set-policies`, `take-lab-out` and stage 2's rewrite helpers move to the new files; recorded plans from before the move), `tofu/0-bootstrap/tests/`, `internal/bootstrap/neworg_test.go` (the new-organization run's copy of `config/`, unchanged behaviour).
- Docs: `CLAUDE.md` (layout), `docs/design.md`, `docs/bootstrap.md`, `docs/fast.md`, `docs/owner-review.md`; the Purpose paragraphs of `organization-baseline`, `unit-folders` and `unit-projects` that name the old files.
- No change in Google Cloud or GitHub. No new dependency.
