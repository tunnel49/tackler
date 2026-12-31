# tackler — design

How Tackler fits together. Behaviour is specified in `openspec/specs/`; this file explains
the shape and the reasons and points at the specs instead of repeating them. It grows with each
change.

## Stages

The setup is split into numbered stages, `tofu/<n>-<name>/` (`0-org-setup`,
`2-project-factory`, `2-github`, `3-weave`; FAST's names, tackler#153; stage 1, `1-resman`, folded into
stage 0). Each has its own state, its own state key in Cloud KMS, and its own read-only and read-write
service accounts in the seed project: FAST's `iac-org-*`, `iac-pf-*` and, for `2-github`,
`iac-github-*` and, for `3-weave`, `iac-weave-*`. Stage 0 makes a stage's accounts, key and access to its own state
before the stage's directory exists; a stage added later gets its key's name from stage 0's kept
`random_string.state_key`, and stage 0's Apply starts its empty state.

Every stage names its state place in `tofu/<stage>/state-place.json` (spec `state-move`,
changes `stage-state-move` and `places-always-named`; without the file Plan and Apply stop before any call; `2-project-factory` names its FAST place, the managed folder
`2-project-factory/` in `iac-stage-state`, tackler#222; `0-org-setup` the bucket `iac-org-state`
under the prefix `0-org-setup`, accounts `iac-org`, tackler#236; `2-github` the managed folder
`2-github/` in `iac-stage-state`, accounts `iac-github`, tackler#293; `3-weave` the managed folder
`3-weave/` there, accounts `iac-weave`): a bucket of the seed project by its `tackler-role` label,
a prefix, the accounts' stem (`iac-pf` for `iac-pf-ro`/`-rw`) and, while it
moves, the place it moves `from`. Plan and Apply find the buckets in one listing with the job's
own sign-in. When the named place holds no state and `from` does, Plan plans from the old place
as its `-ro` and seals the move (`move`: `from`, `to` in the record; `plan-id open` hands them on
as `move-from`/`move-to`, Apply's `MOVE_FROM`/`MOVE_TO`). Apply checks the old state's generation
as the old `-rw`, reads that generation (`gcloud storage cat <object>#<generation>`) and writes
the bytes, still encrypted under the same key, as the new `-rw` with `--if-generation-match=0`,
then `tofu init -reconfigure` at the new place before its new plan. Nothing deletes the old
state (the contract step, tackler#176). A finished move's `from` is taken out.

## Access (spec: `stage-access`)

Who may do what in Google Cloud is stage 0's code (`tofu/0-org-setup/access.tf`), and every
grant there is one of a fixed set of resource addresses that the stage tests read (see "Tests").
Additive grants (`*_iam_member`) only: what exists outside stage 0's state is left alone.

- **Main's stage accounts are gone** (tackler#280, tackler#303): stage 0 makes only FAST's IaC
  accounts and `tackler-web`, and grants no one anything on the old state bucket,
  which empties itself: a file goes after 7 days and its older versions 30 days later (tackler#311).
- **The `plan` environment** (`principalSet://…/attribute.repo_env/<repo>:plan`) may act as the
  read-only identities (FAST's `iac-*-ro`) and list the key ring's keys with their labels and their versions'
  states (custom role `tacklerKeyLister`, only `cloudkms.cryptoKeys.list` and
  `cloudkms.cryptoKeyVersions.list`, on the ring; Plan finds each stage's key by label, and at
  stage 2 whether each App key has an enabled version), and, as approved Apply runs may too, list
  the seed project's buckets with their labels (custom role `tacklerBucketLister`, only
  `storage.buckets.list`, on the seed project; a stage's state place is found by label, spec
  `state-move`), and nothing else: no key material, no use of any key, no App key (the read-only
  App's included), no Gandi secret. Until stage 0's first apply by the rebuild creates and grants
  `tacklerKeyLister`, Plan lists the keys with main's `roles/cloudkms.viewer` on the ring;
  that role may still be granted (tackler#94).
- **Plan and approved Apply runs** hold `roles/secretmanager.viewer` on
  `temporal-admin-key`, `grafana-admin-key` and `claude-thread-key`: they see which versions each has, never a value (see "Keys made by hand").
- **Approved runs** (`…/attribute.approved/<repo>:<environment>`): the identity provider marks a
  run approved only when it is the approver's own (`approver_github_id` in
  `config/gcp/org-setup/cicd.yaml`) first attempt of a manual run, on `refs/heads/main`, of the workflow
  named after its environment, and not a reusable workflow it calls; every other run is `none`.
  The provider accepts only tokens of the repository, its ID and its owner's ID, on main, or in
  the `plan` environment on any branch (tackler#307; never a tag or a pull request's merge ref).
  So whoever can push a branch can run code that reads every stage's state, before any review.
  Approved `apply` runs may act as the read-write identities (FAST's `iac-*-rw`), list the key ring, sign with
  the four App keys and read `gandi-read`, `gandi-write`, `temporal-admin-key`, `grafana-admin-key` and `claude-thread-key`. Approved `app-import` runs may list
  the ring, use import jobs on it (custom role `tacklerImportJobs`), add versions to the four
  App keys (`tacklerKeyImporter`) and add versions to the secret `github-app-signin`
  (`roles/secretmanager.secretVersionAdder`, which reads none); never a state key, another
  secret or an identity.
- **FAST's IaC accounts** (`iac-org-ro`/`-rw` for stage 0, `iac-pf-ro`/`-rw` for
  `2-project-factory`, `iac-github-ro`/`-rw` for the GitHub and sign-in stage, `iac-weave-ro`/`-rw` for `3-weave`; FAST v61.0.0's
  display names): the `plan` environment may act as each `-ro` and approved Apply runs as each
  `-rw`, and each encrypts and decrypts with its stage's state key (`iac-org-*` with stage 0's).
  Their state places' objects (object roles, not FAST's `storage.admin`; `docs/fast.md`):
  `roles/storage.objectUser` to `iac-org-rw` on `iac-org-state` and to `iac-pf-rw` on the
  managed folder `2-project-factory/` , to `iac-github-rw` on `2-github/` and to `iac-weave-rw` on `3-weave/`, all in
  `iac-stage-state`, `roles/storage.objectViewer` to each stage's `-ro` there; on `iac-outputs`, `objectUser` to `iac-org-rw` (it writes what stage 0
  hands on) and `objectViewer` to `iac-org-ro`, `iac-pf-ro` and `iac-pf-rw`, no one else
  (`google_storage_bucket_iam_member.iac`, `google_storage_managed_folder_iam_member.iac`).
  Each `-rw` also holds the roles `config/gcp/org-setup/` gives it under `stages:` (in
  `projects/core/iac-0.yaml`, the seed project; `organization/.config.yaml`;
  `folders/units/.config.yaml`, roles on the folder `units` stage 0 makes;
  `billing-accounts/default.yaml`); `-ro` holds nothing beyond its state. Outside the
  configuration `iac-org-rw`, which applies stage 0 and owns neither project, holds the seed
  project's `tacklerProjectUpdater`, and on the logs project that project's own
  `tacklerProjectUpdater` with `roles/iam.roleViewer` to read that role (Apply 50689285079 got
  403 without it, tackler#238), and `iac-github-rw` the four grants
  it deploys the sign-in service with (see "The sign-in service").
- **The configuration can't widen a read-only identity:** an entry under `stages:` for a
  read-only identity, or for any name that is not one of FAST's read-write IaC accounts, fails
  the plan before anything is planned (`checks.tf`, a precondition on `terraform_data.config`),
  with a message naming the entry.

Not carried over from main: the `-ro` entries of `roots:` (viewer roles on the seed project,
organization, `units` folder and billing account, `storage.bucketViewer`), the `-ro` grants for
a first state and the lock, the `plan` environment's key ring viewer role (only listing the keys
is kept, through `tacklerKeyLister`), its signer role on
the read-only App's key and its `gandi-read` access.
Grants main made stay in Google Cloud until removed: those of the `-ro` identities go with
the accounts (tackler#280, tackler#303), those of the `plan` environment are tackler#94's, the rest the owner's
(`docs/owner-review.md`, Changes 5a and 5c).

## Stage 0 (spec: `stage-code`)

`tofu/0-org-setup/` holds only what says who may do what: FAST's six `iac-*` service accounts, the
identity pool `github` and its provider `tackler`, the key ring with the five state keys and
the four App keys (import-only RSA 2048 signing keys), the state bucket, the secrets
`gandi-read` and `gandi-write`, the secret `github-app-signin` (the sign-in App's client ID
and secret; never a version in stage code, so no value is in a plan or state), the secrets
`temporal-admin-key`, `grafana-admin-key` and `claude-thread-key` (Tackler's own keys for Temporal Cloud and Grafana Cloud, and Grafana's for Claude, likewise), the two custom roles app-import uses, the custom role
`tacklerKeyLister` the `plan` environment lists the keys with, every grant above, the seed
project's APIs those objects use, the folder `units` under the organization with a folder for
each unit inside it, and the object it hands on in `iac-outputs`; and the organization baseline (spec
`organization-baseline`, below).

- **FAST's state buckets:** beside the state bucket, `google_storage_bucket.fast` makes FAST's
  `iac-org-state`, `iac-stage-state` and `iac-outputs` (FAST v61.0.0) with the state bucket's
  settings and `prevent_destroy`, each named `t49-` and six random characters
  (`random_string.bucket`, kept in this state) and labelled `tackler-role=<FAST's name>`. Every
  stage names its state place there (`state-place.json`). In
  `iac-stage-state`, `google_storage_managed_folder.stage` makes a managed folder per later
  stage, keyed by stage directory: `2-project-factory/`, `2-github/` (the GitHub and sign-in
  stage's name in FAST's pattern, docs/fast.md) and `3-weave/`.
- **APIs:** `google_project_service.seed` turns on, one object per API, `iam`,
  `iamcredentials`, `sts`, `cloudkms`, `storage`, `secretmanager`, `cloudresourcemanager`,
  `cloudbilling` and `serviceusage` (`.googleapis.com`), with `disable_on_destroy` and
  `disable_dependent_services` false: no plan turns an API off. Every resource in the seed
  project has `depends_on` on them, so a run on a new seed project turns them on first
  (checked by `tofu/0-org-setup/tests/apis.tftest.hcl`). The baseline adds main's `orgpolicy`,
  `logging` and `essentialcontacts` to the same set, so the first run turns them on too
  (turning an API on creates nothing). `billingbudgets` and `monitoring` are for the budget.
- **Folder `units`** (`organization.tf`): made directly under `organizations/<org_id>`;
  the roles configured on it are granted on it by reference. Folders take no labels.
- **Unit folders** (`organization.tf`, spec `unit-folders`; from stage 1, change
  `unit-folders-in-stage-0`, tackler#225): one `google_folder.unit` per unit in
  `config/gcp/project-factory/` (`folders/<unit>/.config.yaml`, read with `fileset()`), directly
  inside `units`, the unit's name as display name, `prevent_destroy`: a unit taken out of the
  configuration fails the plan, naming it; removing one is by hand. The live `weave` was
  imported (`maintenance.tf`, `imports/`) and forgotten by stage 1.
- **What stage 0 hands on** (`organization.tf`, `google_storage_bucket_object.tfvars`): the JSON
  object `tfvars/0-org-setup.auto.tfvars.json` in `iac-outputs` (FAST's name and place),
  `{"units":{"<unit>":"<folder id>",…},"units_folder":"<id>"}`, the unit folders' and the
  `units` folder's numeric IDs, and nothing else (nothing secret). The project factory needs the
  IDs, which exist only after stage 0's Apply and which Plan may not look up.
- **First run:** the bootstrap program's new-organization run applies the whole of stage 0
  (below; `docs/bootstrap.md`), as Fabric FAST's first run applies `0-org-setup`; Plan and
  Apply take over from the next change (change `bootstrap-whole-stage`, tackler#155).
- **Organization baseline** (`organization.tf`, from `config/gcp/org-setup/`; main's names and
  resource addresses, so the cut-over carries main's state entries over): folder `foundation`
  under the organization (`prevent_destroy`); the admin groups' roles on the organization and
  the billing account (`groups:`, bare group addresses only, granted as `group:<address>`); the
  organization policies (`config/gcp/org-setup/organization/org-policies/<service>.yaml`, in
  FAST's form, constraint → `rules`; one `google_org_policy_policy` per rule: `enforce: true`
  on/off rules, `allow` list rules; a rule taken out is lifted); a rule of our own that a Cloud Run
  service has one instance at most and takes ten calls at a time at most, as a dry run: what breaks
  it shows in the audit logs, and nothing is refused; the logs project in `foundation`,
  linked to the billing account, with `logging` and `bigquery` on and never off; its log bucket
  `audit-logs` (`logs.retention_days`, 365) and the organization sink `audit-logs` sending every
  project's audit logs there (data-access logs stay off), whose identity holds
  `roles/logging.bucketWriter` on the logs project (main's grant); the dataset `billing_export`
  (EU, no access entries, so its ACL is Google's default and never written whole); and the
  essential contacts (`contacts:` takes only `alerts`, the address from the input
  `alert_email`). `iac-org-rw` holds every role this needs.
- **The seed project:** made by hand before the bootstrap run and taken into stage 0's state
  (the bootstrap run imports it; the live organization's import is in `maintenance.tf` with its
  description in `imports/`). `google_project.seed` sets only its display name (`name` in
  `projects/core/iac-0.yaml`, FAST's `t49-prod-iac-core-0`) and labels (`tackler-role=seed`,
  `integrity-tier=control`, `data-class=internal`); it ignores `folder_id`, `org_id`,
  `billing_account` and `auto_create_network`, so a plan never moves it or changes its billing.
  `prevent_destroy` and `deletion_policy = "PREVENT"`. `iac-org-rw` didn't create it, so
  it isn't its owner: it holds stage 0's custom role
  `tacklerProjectUpdater` (only `resourcemanager.projects.update`) on it, and the project's
  update waits for that grant (tackler#211, after Apply 50311511887 got 403).
- **Budget:** `google_billing_budget.all` covers the whole billing account, $10 a month. It warns by mail and stops
  nothing. The mail goes to the billing account's administrators and users, and through a mail channel in the seed
  project (`google_monitoring_notification_channel.alerts`) to the alert address, since Cloud Identity Free has no
  mailboxes.
- **Request logs:** the seed project stores no log line for a call to a Cloud Run service
  (`google_logging_project_exclusion.requests`), so that calls can't run up a bill. What a service writes itself is kept.
- **The logs project's random ID:** a project ID can't change and stays taken after deletion,
  so it is opaque, `t49-` and six random characters (`random_string.logs`, `hashicorp/random`
  3.9.1), made at the first apply and kept in the state; the display name (`name` in `projects/core/log-0.yaml`, FAST's `t49-prod-audit-logs-0`) and labels (`tackler-role=audit-logs`,
  `integrity-tier=control`, `data-class=confidential`) say what it is. `prevent_destroy` and
  `deletion_policy = "PREVENT"`.
- **State keys' kept names:** stage 0's other `random_` resource, `random_string.state_key`, one
  per stage, made at the first apply and kept: a state key the inputs don't name (a stage added
  after the bootstrap run, whose key isn't on the ring yet) is named `t49-<that string>`; a key
  the inputs name keeps the inputs' name, so the strings stay unused for the stages the
  bootstrap run named. `state_keys` must name stage 0's own key.
- **The alert address:** `alert_email` is sensitive and has a null default; the contact's
  precondition refuses a plan without it. So a plan without it fails naming it; `stage plan`,
  `stage apply` and the bootstrap program stop without `ALERT_EMAIL` before that, as for every
  setting they need. Sensitive, not ephemeral: the
  contact keeps the address in the state, but no plan text shows it.
- **Still by hand:** the seed project as a project, the Cloud Identity groups and their
  members, the billing export switch (a Console click, `docs/bootstrap.md`), the GitHub Apps
  (created from their manifests on the sign-in page's `/setup`; their keys go into Cloud KMS, and
  the sign-in App's client ID and secret into `github-app-signin`, through Setup · Import an
  App key, `cmd/app-import`; see "App import"), and on a new organization the three policies Google
  sets itself and `foundation` holding the seed project (`docs/owner-review.md`). Every setting
  made by hand, here and at GitHub, is listed with its value in `docs/settings-by-hand.md`.

- **Inputs, no lookup:** the stage has no data source; what it needs about existing objects
  comes from its inputs (`variables.tf`): `seed_project`, `seed_project_number` (the pool is
  named by it), `state_bucket`, `kms_key_ring`, `state_keys` and `app_keys` (maps of opaque key
  names, `t49-<6>`, by stage and by App), `repo`, `repo_id`, `owner_id`, `org_id`,
  `billing_account`, `alert_email`, `location`. Each input's form is checked before anything is
  planned, the message naming the input. A grant names the service accounts, keys, key ring,
  bucket, secrets and custom roles of stage 0 by reference to those resources (`.email`, `.name`,
  `.id`, as main did), so until request 6 adopts them a real plan shows those members and
  objects as known after apply; objects outside stage 0 (seed project, organization, `units`
  folder, billing account) and the pool's principals (built from `seed_project_number`) come
  from inputs. The `units` folder is stage 0's own (no input names it).
- **Grants per member:** every grant is a `google_*_iam_member` (one member, one role, one
  object); no stage uses `_iam_policy`, `_iam_binding`, `_iam_audit_config`, the
  `google_iam_policy` data source or a whole-ACL resource, because those replace whatever someone
  or something else granted on the object (see "Object writes").
- **Kept names:** every object's name comes from an input or is main's fixed name, but the logs
  project's random ID (above). Keys, the ring and the bucket have `prevent_destroy`, so a plan that would
  destroy or replace one fails.
- **Marked as stage 0's:** the provider's `default_labels` are `managed-by=tackler`,
  `tackler-stage=0-org-setup`; keys and the bucket also carry `tackler-role`.
- **Versions:** OpenTofu `~> 1.13`, `hashicorp/google` (8.12.0) and `hashicorp/random` (3.9.1)
  pinned exactly, with the lock
  file committed; `backend "gcs"` with prefix `0-org-setup`; enforced encryption of state and
  plan, the key and method coming from `TF_ENCRYPTION` (set by `stage`).
- **Built and tested only:** nothing is imported. Every input but `repo` and `location` (which
  keep their defaults) reaches OpenTofu through the stage command at Plan and Apply: `state_keys`
  and `app_keys` from the key ring's listing, the others from the settings the stage declares
  (see "Plan"). It is applied to nothing, and must not be planned or applied against the live
  organization or main's stage 0 state, until request 6 adopts the existing objects. Applying it would not remove what main granted beyond it (additive grants); those
  removals are cut-over items.

## Stage 1 (gone)

Stage 1, `1-resman`, folded into stage 0 as in FAST's `0-org-setup` (tackler#175): stage 0
makes and hands on the unit folders, and `tofu/1-resman/` is gone (change `remove-stage-1`).
Plan plans no stage 1, a sealed plan of it is refused, and it is no stage to untaint in. What
stage 0 still makes for it stays until tackler#176 (contract): its
state key (stage 0 is still given that key's name in `state_keys`, so it is not renamed; the
command's `keyStages`), and the old state bucket, whose files (its state at `1-resman/` and `outputs/1-resman.json` among
them) delete themselves (tackler#311).

## Stage 2-project-factory

`tofu/2-project-factory/`, FAST's stage for projects (tackler#171), makes each unit's Google
projects (`modules/unit`, one per unit, calling `modules/project` once per project); they moved
here from stage `2-github` (change `unit-projects-own-stage`) before any existed. Plan plans it
after `0-org-setup` and before `2-github`; its state was started by stage 0's Apply (Apply). Its
read-write identity's roles are configuration: main's four unit roles, `cloudkms.admin`,
`iam.workloadIdentityPoolAdmin` and `secretmanager.admin` on the folder `units`
(`config/gcp/org-setup/folders/units/.config.yaml`, inherited by every unit folder) and
`billing.user` on the billing account (`billing-accounts/default.yaml`). Stage `2-github`'s
identities hold none of this any more, nor the read of `outputs/` (change
`workloads-drops-project-roles`).

- **Projects:** for each project a unit lists in `config/gcp/project-factory/` (`folders/<unit>/<name>.yaml`:
  `services`, `integrity_tier`, `data_class`), one `google_project` in the unit's folder, linked to
  `var.billing_account`; display name `t49-<unit>-<name>` (at most 30 characters); labels
  `managed-by=tackler`, `tackler-stage=2-project-factory`, `tackler-unit`, `tackler-role` (the name),
  `integrity-tier`, `data-class`. Main's classes only (integrity tier `control`, `product`,
  `sandbox`; data class `public`, `internal`, `confidential`, `restricted`); a missing or other
  class, or a name that isn't lowercase letters, digits and dashes starting with a letter, is
  refused by `modules/unit`'s input validation, naming unit and project; a display name over 30
  characters by the Google provider's own check of `google_project`. Main's units list one
  project, `weave`'s `loom` (`t49-weave-loom`, Loom's sandbox key; tackler#213).
- **A random ID, kept:** `t49-` and main's `random_string` (six lowercase letters or digits,
  `hashicorp/random`), made at the first apply and kept in the stage's state for the project's
  life; what a project is for goes in its display name and labels. Redoing the stage's state
  would lose the IDs: from the first real project on, that needs the adopt mode (tackler#48).
- **APIs:** one `google_project_service` per listed API, with `disable_on_destroy` and
  `disable_dependent_services` false: taking one out never turns it off.
- **No deletes:** projects have `prevent_destroy`, as stage 1's unit folders, so a plan that
  would destroy or replace one (taken out of `config/gcp/project-factory/`, or renamed without its `moved`
  block) fails, naming it. A rename takes one `moved` block for the entry
  (`module.unit["<unit>"].module.project["<old>"]` → `["<new>"]`, example in `maintenance.tf`),
  which moves the ID, the project and its APIs together.
- **Keys:** a project file may list FAST's `kms.keyrings.<ring>` (`location`) and its
  `keys.<key>`: one `google_kms_key_ring` per ring and one symmetric `ENCRYPT_DECRYPT` key per
  key, both named `t49-` and six random characters (`random_string`, kept), the key labelled
  `managed-by`, `tackler-stage` and `tackler-role=<ring>-<key>`; both `prevent_destroy`. A key's
  `iam` (role → members) becomes one `google_kms_crypto_key_iam_member` per member.
- **Secrets:** a project file may list `secrets.<name>` (FAST's `secret-manager` module's form:
  `global_replica_locations`, `iam`): one `google_secret_manager_secret` of that name each, labelled
  `tackler-role=<name>`, `prevent_destroy`, and one `google_secret_manager_secret_iam_member` per
  role and member, members as for a key. No version is declared or read, so no value is in code,
  plan or state. Loom's are `temporal-api-key` (its environment `build`; stage `3-weave` adds the value),
  `claude-token` (`act`; added by hand in Google Cloud's console) and `grafana-write-key` (`build`; stage `3-weave` again). Loom's project
  also holds weave's one secret, `renovate-grafana-key` (weave's environment `renovate-log`; stage `3-weave`).
- **GitHub identities:** a project file may list FAST's `workload_identity_pools.<pool>.providers.<provider>`
  with `identity_provider.oidc.template: github`: the pool and an OIDC provider for
  `https://token.actions.githubusercontent.com` with the provider's `attribute_condition` as
  written and FAST's GitHub mapping merged with its `attribute_mapping` (Loom's maps
  `attribute.repo_env` to `<owner>/<repo>:<environment>` as stage 0's own provider does). Loom's project has two: `weave`
  admits only weave's environment `renovate-log` on `main`, and `loom` loom's `main`. The condition of `loom` also
  keeps every step of its factory in a Temporal flow: the sandbox's environments (`prepare`, `act`,
  `finalize`) get in only from the first attempt of a run that a workflow started with its own token, as
  `build.yaml` does, or from a push to `main`, which runs only the step `trial`. A step that a person or a
  session starts fails in its first job. It doesn't stop a workflow of loom's made to start the sandbox. A key
  member `$github_environment:<pool>/<owner>/<repo>:<environment>` is the pool's principal set
  for that environment (`principalSet://iam.googleapis.com/projects/<number>/locations/global/workloadIdentityPools/<pool>/attribute.repo_env/<owner>/<repo>:<environment>`):
  direct workload identity federation, no service account in between. The read-write identity
  makes all of these with its roles on `units`, not as the project's creator (change
  `project-factory-pool-admin`: Apply 50494261166 was refused the pool).
- **The hand-on:** the unit folders' IDs come only from `tfvars/0-org-setup.auto.tfvars.json`
  in `iac-outputs` (`units`), read by a data source (`google_storage_bucket_object_content`, the
  stage's only one; changes `project-factory-reads-stage-0`, `project-factory-reads-iac-outputs`). A unit not handed on yet gets no projects,
  and a `check` names it in the plan's output ("stage 0 has not handed on yet: <units>"), a
  warning, not a failure: the rest of the stage still plans and applies, and the unit's
  projects come in the run after stage 0's Apply. A missing object stops `stage plan` before OpenTofu (see "Plan").
- **Access:** `iac-pf-ro` and `iac-pf-rw` read `iac-outputs`, and `iac-pf-rw` has its roles
  on the folder `units` (inherited by each unit folder) and the billing account, as
  configuration. The stage has no GitHub provider, so no GitHub credential.
- **Inputs:** `outputs_bucket` (iac-outputs' name, found by its label, below) and
  `billing_account`.
- **Versions and state:** OpenTofu `~> 1.13`, `hashicorp/google` 8.12.0 and `hashicorp/random`
  3.9.1 with the OpenTofu registry's hashes in the committed lock, `backend "gcs"` with prefix
  `2-project-factory`, enforced encryption as the other stages.

## Stage 2 (specs: `github-labels`, `github-repo-settings`, `github-projects`, `stage-code`)

`tofu/2-github/` manages GitHub through Tackler's own provider (see "GitHub provider"), one
module per kind of object (so far `modules/labels`, `modules/repos` and `modules/planning`), and the sign-in service
in Google (see "Sign-in service"); it reads no handed-on value. DNS at Gandi was
dropped before it managed anything (change `drop-gandi-dns`): Gandi tokens can only be made by
hand, so DNS comes back in Cloud DNS under workload identity when it is needed (tackler#101).

- **Labels:** `config/github/labels.yaml` (repository → label name → `color`, `description`),
  read with `file()`; the module keys each label `<repository>/<name>` (main's key) and plans
  only from the state (no data source). Main's one label, `tackler:smoke` on tackler, stays.
  Taking a label out deletes it; a rename needs a `moved` block in the same change
  (`tofu/2-github/maintenance.tf` holds the commented example, `labels.yaml` says so), or the
  label is deleted and created again and comes off every issue. Existing labels (Loom's) are
  not adopted: that waits for the adopt mode (tackler#48); main's `imports.tf` is not brought
  over.
- **Repository settings:** for each repository `config/github/repos.yaml` lists, one
  `github_repository_settings` with its `delete_branch_on_merge` and, where listed, its
  `pull_request_creation_policy` (`modules/repos`, keyed by repository): today tackler, loom,
  temple, weave, starling, dialekt and samples, all with the first on, so GitHub deletes a PR's branch
  once it merges (tackler#125), and
  all `collaborators_only`, so only collaborators open pull requests (tackler#282), and all with
  squash and merge commits that take the pull request's title and description (tackler#289), no
  wiki and every merge method allowed (tackler#301; the organization's ruleset
  decides what the default branch takes), auto-merge on loom only, whose `main` has a merge queue
  (tackler#399), and issues from
  collaborators only (tackler#304). A
  repository taken out is only forgotten: its settings stay on GitHub.
- **New repositories:** a repository listed there with `create` (visibility, optional template) is
  also a `github_repository`, made before its settings and rulesets in the same apply
  (tackler#335); today weave (tackler#344), starling (tackler#401), dialekt (tackler#432) and samples
  (tackler#470) are,
  public with a README only. A rename takes `moved` blocks for the repository and its settings
  (tackler#405). A new one's
  labels and project link go in a later pull request: their modules don't wait for it, since `-exclude` of `module.repos` would then leave them out too.
- **Rulesets** (spec `github-rulesets`): for each ruleset `config/github/rulesets.yaml` lists, by
  repository and name, one `github_repository_ruleset` (`modules/repos`, keyed
  `<repository>/<name>`) with its branches, required checks, merge queue and rules (`deletion`,
  `update`); the
  other rules for default branches are the organization's `protected-branches` ruleset's, set by hand
  (tackler#118). Today: `main` of
  tackler, which requires `ci`, `plan` and `pr-title` on a branch that holds the latest `main`; `main` of weave, which
  requires `pr-title`; `loom-main` of loom-e2e, loom and temple, and
  loom's and temple's `backup` (nobody updates or deletes a `backup/*` branch), all but
  tackler's and weave's imported (`maintenance.tf`, `imports/`; tackler#325, tackler#332). loom's `loom-main` also has
  GitHub's merge queue, as the first try of it (tackler#392). One taken out is deleted.
- **Environments** (spec `github-environments`): for each environment `config/github/environments.yaml` lists, by
  repository and name, one `github_repository_environment` (`modules/repos`, keyed `<repository>/<name>`) with its
  reviewers, its two switches and its branches, all four written out. Today: `plan`, `apply` and `app-import` of
  tackler, and `repo-setup`, `planning`, `readonly`, `github-pages`, `prepare`, `act`, `finalize` and `build` of loom, all
  imported (`maintenance.tf`, `imports/`). Only `main` may use them, but for tackler's `plan`. One taken out is only forgotten.
- **GitHub Projects:** for each project `config/github/projects.yaml` lists (by Tackler's own name
  for it, today `weave`, number 2), one `github_project` with its title and short description
  (`modules/planning`). The project must exist; one taken out is only forgotten. Where it lists
  them, also one `github_project_status_options` (`status_options`; taken out, the options stay as
  they are), one `github_project_field` per field (`fields`; taken out, the field stays on GitHub) and
  one `github_project_view` per view (`views`, by Tackler's own name, in the address
  as `weave/board`; taken out, the view is deleted). The live Weave project, its Status options and
  its views are imported (`maintenance.tf`, `imports/`; tackler#299), `By type` with one
  replacement, since GitHub doesn't show its grouping by the issue type. The views `Pull requests`
  and `Needs approval` are made by stage 2, after the field `PR kind` that both are grouped by. loom's
  intake is to set it on each pull request (loom#623). A board hides the columns its filter leaves out, and GitHub's
  API has no other setting for them. Each view of the Weave project lists the fields it shows (`visible_fields`), the labels early. The view `Starred` shows what carries the label `⭐focus`, which Claude sessions set. The Status `Draft` is GitHub's issue status of that name, for an issue that is still being written or checked: `Board` and `Starred` leave it out, `By type` shows it. `Needs approval` also shows the issues with the label `needs-approval`, whose design waits. Its linked repositories are still
  loom's `planning` flow's (tackler#168).
- **Issue types and issue fields** (spec `github-issues`): for each type and field that
  `config/github/issues.yaml` lists, one `github_issue_type` or `github_issue_field`
  (`modules/planning/issues.tf`, with the planning module's credential). One taken out stays on
  GitHub; a type is retired by turning it off. The seven types that existed are imported
  (`maintenance.tf`, `imports/`; tackler#436), while a field is taken over by its name, so Plan shows
  the existing Capture kind as one to create.
- **One credential per module:** no default `github` provider configuration; the
  labels module gets `github.labels`, whose token is `var.token_labels`, the repos module
  `github.repos`, whose token is `var.token_repos`, and the planning module `github.planning`,
  whose token is `var.token_planning`, ephemeral inputs
  (`none` at Plan; at Apply the module's App's token). A text
  check fails code where a module would borrow another's provider or token.
- **Inputs:** `owner` (from `GITHUB_REPOSITORY_OWNER`, see "Plan"), `seed_project`, `seed_project_number`, `signin_image` (the sign-in
  service, see "Sign-in service"), `location` (stage 0's default) and the module tokens
  (`token_labels`, `token_repos`, `token_planning`).
- **Versions and state:** OpenTofu `~> 1.13`, `tunnel49.local/tackler/github` at the version in
  `versions.tf` (its one source) and `hashicorp/google` 8.12.0, `backend "gcs"` with prefix `2-github`,
  enforced encryption as the other stages. The committed lock pins Tackler's provider's version
  with no hashes (a hash is of one build, and `tofu init` records the build at hand's, which the
  sealed plan carries), and google with the OpenTofu registry's hashes (from its
  metadata, never HashiCorp's); Plan fetches it from the registry.
- **The provider for Plan and Apply:** a step runs `go run ./cmd/build-provider` (standard
  library only, logic in `internal/providerbuild`) after install-toolchain and before the
  Google sign-in, so no credential is in the job while Go modules are fetched. It builds the
  provider from the checked-out code (`go build -trimpath -buildvcs=false`, so the same commit
  builds the same bytes, as Apply's rebuild must) into a packed mirror (a zip) under
  `RUNNER_TEMP`, and appends `TF_CLI_CONFIG_FILE` to `GITHUB_ENV`: a CLI configuration that
  installs `tunnel49.local/*/*` from there only. Packed, so `tofu init` puts the provider in
  `.terraform/` as a regular file. Apply builds and installs its own the same way.

## Stage 3-weave (specs: `temporal-cloud`, `grafana-cloud`)

`tofu/3-weave/` sets up what the application weave has outside Google Cloud and GitHub, today at
Temporal Cloud and Grafana Cloud. An application gets a stage of its own (decision 0003). It is planned last, so nothing
waits for it.

- **Temporal Cloud:** `config/weave/temporal.yaml` lists the namespaces (`region`, `retention_days`,
  `service_accounts`). Each is one `temporalcloud_namespace` (API key sign-in, Temporal's delete
  protection, `prevent_destroy`), and each account one `temporalcloud_service_account` scoped to that
  namespace (decision 0002).
- **Its accounts' keys:** `tofu/3-weave/modules/key` runs `cmd/temporal-key` (`internal/temporalkey`), which checks that
  the secret can be written, makes the key through Temporal's API, adds it to the secret `key_secret` names and
  deletes it again if that fails. The key is in no plan, state or log. A plan shows a new key each year from
  2 July. A key lasts 18 months, so there is half a year to apply it, and the old one works until it expires.
- **The project:** the namespaces are in Temporal's project `weave`, by the ID in `project_id`. It is made by
  hand, since making one takes a higher role on the account. A plan without the ID fails.
- **Tackler's own key** belongs to the service account `tackler-weave`, Read-Only on the account and Project Admin
  of that project, made in Temporal's console, and is a version of the secret `temporal-admin-key` in the seed project, added by hand. Apply
  reads the newest one, for a stage that declares the input `token_temporal`, and stops before it plans
  when there is none. A new key is pasted as a new version before the old one expires. Plan gives
  `none`, so it warns once, while a namespace is new, that it couldn't check the region.
- **Grafana Cloud:** `config/weave/grafana.yaml` names our one stack, made by hand, and lists the access policies (`scopes`,
  `key_secret`). Each is one `grafana_cloud_access_policy` for that stack alone (decision 0010). `tofu/3-weave/modules/grafana-key`
  makes its key with `cmd/grafana-key`, which lasts and is renewed as Temporal's are.
- **Our Grafana's dashboards:** `config/weave/grafana.yaml` lists the repositories they are read from (`dashboards`, today weave's folder
  `grafana/`). `tofu/3-weave/modules/grafana-repository` sets each up with `cmd/grafana-repository`, and again when its settings change. Grafana
  then reads it by itself, so a new dashboard needs no Apply (decision 0011). An entry taken out stays at Grafana until a person deletes it.
- **Access:** `iac-weave-ro`/`-rw` reach the stage's state and its key. `iac-weave-rw` may also add versions to the
  secrets in the units' projects, and read none.
- **Versions and state:** OpenTofu `~> 1.13`, `temporalio/temporalcloud` 1.13.0 and `grafana/grafana` 5.3.0 with the OpenTofu
  registry's hashes in the committed lock, `backend "gcs"` with prefix `3-weave`, enforced encryption as
  the other stages.

## Keys at Grafana Cloud (spec: `grafana-cloud`)

`cmd/grafana-key` (`internal/grafanakey`) makes a key for an access policy at Grafana Cloud, as `cmd/temporal-key` does at
Temporal; what the two share is in `internal/keymaker`. Its flags are `-policy`, `-region`, `-name`, `-secret` and `-days`, and it takes
Tackler's key from `TF_VAR_token_grafana` and Google's from `GOOGLE_OAUTH_ACCESS_TOKEN`. It checks that the secret can be
written, makes the key (`POST tokens?region=` at `https://www.grafana.com/api/v1/`, `GRAFANA_CLOUD_API_URL` in tests), adds it as the
secret's newest version and deletes it again (`DELETE tokens/<id>`) if that fails. A key's name at Grafana is unique, so the time in UTC,
to the second, is added to `-name`; an older key is left to expire. The key is in no plan, state or log.

A stage that declares the input `token_grafana` gets Tackler's own key, the newest version of the secret `grafana-admin-key` in the
seed project, at Apply, and `none` at Plan, as `token_temporal` works. Stage `3-weave` declares it.

## Dashboards at our Grafana (spec: `grafana-cloud`)

The dashboards are files in weave's repository, so that a change of one is reviewed and can be taken back. `cmd/grafana-repository`
(`internal/grafanarepository`) tells a stack's Grafana to read them from a folder and branch of a public GitHub repository, once a
minute, with no GitHub key and no right to write (`workflows` is empty). Grafana's own pages insist on a GitHub token and leave nothing
written down, but its API takes the setting without one. Its flags are `-stack`, `-stack-id`, `-name`, `-title`, `-url`, `-branch` and `-path`;
Tackler's key comes from `TF_VAR_token_grafana`, and `none` (Plan) fails before anything is called.

It signs in with a service account it makes for itself (`POST instances/<stack>/api/serviceaccounts`, role `Admin`, named with the time in
UTC, and a token of 600 seconds) at `https://www.grafana.com/api/` (`GRAFANA_CLOUD_API_URL` in tests, without the `v1/` of `grafana-key`), and deletes it
before it ends, also after a failure; if that fails, the message holds the account's ID. The repository is an object at
`https://<stack>.grafana.net` (`GRAFANA_URL` in tests) under `/apis/provisioning.grafana.app/v0alpha1/namespaces/stacks-<stack ID>/repositories`:
`POST` makes it and, on a 409, `PATCH` with `application/merge-patch+json` changes it, never a `PUT`. The program then asks `GET <name>` until
`status.observedGeneration` equals `metadata.generation`, for two minutes at most. An unhealthy repository, or a sync that ends as `warning` or
`error`, fails the program with Grafana's own messages.

## Alerts at our Grafana (spec: `grafana-cloud`)

Grafana reads dashboards from weave's repository by itself but can't read alerts that way, and its OpenTofu provider needs a lasting token
that Tackler doesn't keep. `cmd/grafana-alerts` (`internal/grafanaalerts`) sets up one receiver and alerts in a stack's Grafana instead.
Its flags are `-stack`, `-stack-id`, `-receiver`, `-url`, `-headers` (a JSON object, may be left out) and `-alerts` (a JSON list of objects
with `name`, `title`, `query` and `interval`); the receiver's key is `RECEIVER_KEY` and Tackler's `TF_VAR_token_grafana`. Everything is checked
before anything is called. The sign-in is the one of `grafana-repository` (`internal/grafanasignin`), with accounts named `tackler-alerts-<time>`.

At `https://<stack>.grafana.net/apis/<apiVersion>/namespaces/stacks-<stack ID>/` it sets up, in this order, the folder `tackler-alerts`
(`folder.grafana.app/v1beta1/.../folders`), the receiver (`notifications.alerting.grafana.app/v1beta1/.../receivers`, a webhook that `POST`s
with the key as bearer token) and the alerts (`rules.alerting.grafana.app/v1beta1/.../alertrules`). Each is asked for with `GET <name>`;
on a 404 `POST` makes it, otherwise `PATCH` with `application/merge-patch+json` changes it (the folder is left as it is). A 409 isn't relied
on, and there is never a `PUT`. A merge patch replaces a list as a whole, so the receiver's patch holds its integration and key each time.
The receiver's key and both tokens are taken out of everything the program writes, also as JSON writes them.

An alert holds when its query on `grafanacloud-logs` over the last ten minutes answers more than 0; no data counts as not holding. A failed
query (`execErrState` `Error`) raises Grafana's own `DatasourceError`, which goes to the same receiver. `KeepLast` would hide a query that
never works. Notifications are grouped by `alertname` and wait `groupWait` 5 minutes, repeating after 5 days.

- **Each alert calls the address five minutes late**, since `groupWait` holds the first call back: a failure of Grafana's log store that is
  over by then, and an alert that is, call nothing.
- **An `interval` should be under five minutes**, so that one failed query is followed by a good one in time. Asked every five minutes or
  less often, an alert can call the address after a single failure. The program doesn't refuse such an interval.
- **A query should count over ten minutes** (`[10m]` in the query), which keeps the alert up for long enough after a single log line. The
  program doesn't check it.
- **An alert that is no longer given stays** at Grafana until a person deletes it; only the service account is deleted.

Stage `3-weave` runs the program (`modules/grafana-alerts`) with `receiver` and `alerts` in `config/weave/grafana.yaml`, when anything there
changes. The receiver is Claude's address for the scheduled task "Look into a Grafana alert", which starts a thread. Its key is made by hand
(`config/keys/claude-thread-key.md`) and reaches the stage as `token_claude`, as `token_grafana` does. OpenTofu can't see that a key has
changed, so `key_since` holds the day it was made: a new day runs the program again. The call holds the alert's text, but Claude's address
ignores it, so the thread finds out for itself what is wrong.

## Keys made by hand (spec: `hand-made-keys`)

Some keys can only be made by a person, in another service's console. Each has one file,
`config/keys/<name>.md`: which secret holds it, how many days it lasts (left out for a key that never expires), the stage that reads it if one does,
and the steps to make and renew it. That file is the documentation, and the runs show it. `{seed}` in it is the seed
project, `{versions}` the console's page where a value is added.

- **Plan** lists each secret's versions with gcloud and reads no value. A key without an enabled version, or
  within 30 days of its lifetime, is shown on the run page with its steps, and so in the pull request's comment. A plan that
  needs a missing key keeps its plan ID, with a line to make the key first. A secret that doesn't exist yet
  is passed over. When a run can't tell, one line says so, gcloud's message is in the log, and nothing stops.
- **Apply** shows the steps when it stops because it can't read the key, and after a stage is applied it
  shows the keys that are still missing.
- **The lifetime is counted** from when the version was added: Google doesn't know when another service's key expires.
- **A new key** needs its file, and that role on its secret for the two environments.

## Plan (spec: `stage-plan`)

`stage plan <stage>` (`cmd/stage`, logic in `internal/stage`) shows what a stage's code would
change compared with the stage's state as last applied. It is run from the repository root, in a
job signed in once as environment `plan`, which may impersonate each stage's `-ro` account (the
bindings stage 0 makes; see "Access"). Every Google call for the stage acts as its `-ro` account by
impersonation; the job's sign-in itself is left as it is.

- **Settings:** `SEED_PROJECT`, `STATE_BUCKET`, `KEYRING` (the key ring,
  `projects/<p>/locations/<l>/keyRings/<r>`), `GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY`. All are
  checked before anything is called, and every problem is reported in one message. `STATE_KEY`
  and `STATE_KEY_<N>_<NAME>` (main's state key settings) are not read and have no effect.
- **The stage's key, by label:** the stage's state key is the one key on `KEYRING` labelled
  `tackler-role=state-<stage>` (stage 0 labels them). For stage `0-org-setup`, OpenTofu also gets
  its inputs `state_keys` and `app_keys` (`TF_VAR_state_keys`, `TF_VAR_app_keys`: HCL object
  literals of the short key names, found by `tackler-role=state-<stage>` and
  `tackler-role=app-<role>`), replacing a caller's; other stages get neither. A later stage's
  state key that isn't on the ring is left out of `state_keys` (stage 0 then names it); stage
  0's own key or an App key missing, or any key doubled, stops.
- **The settings a stage declares:** for each input of this table that the stage's code declares
  (`variable` blocks in its code files, read as the `import` blocks are, before any call),
  OpenTofu gets `TF_VAR_<input>` from the setting beside it: `seed_project` ← `SEED_PROJECT`,
  `seed_project_number` ← `SEED_PROJECT_NUMBER`, `state_bucket` ← `STATE_BUCKET`, `kms_key_ring`
  ← `KEYRING`, `org_id` ← `ORG_ID`, `billing_account` ← `BILLING_ACCOUNT`, `alert_email` ← `ALERT_EMAIL`, `repo_id` ←
  `GITHUB_REPOSITORY_ID`, `owner_id` ← `GITHUB_REPOSITORY_OWNER_ID`, `owner` ←
  `GITHUB_REPOSITORY_OWNER` (the last three are the runner's own, which a workflow can't
  override; `owner` is stage 2's, the owner Apply makes App tokens on), `signin_image` ←
  `SIGNIN_IMAGE` (stage 2's, which the image build hands on; see "Sign-in service"). An input the stage doesn't declare gets
  nothing, and a caller's own `TF_VAR_` value for any input of the table never reaches OpenTofu.
  One input is found, not set: `outputs_bucket` gets the name of the seed project's one bucket
  labelled `tackler-role=iac-outputs`, from the same listing that finds a state place's bucket
  (`foundInputs`, `withFound`; not exactly one such bucket stops before `tofu`); a caller's own
  value never reaches OpenTofu.
  A declared setting that is missing or empty stops before any call, every such setting named in
  one message; one the stage doesn't declare may be missing. The values' form is checked by the
  stage's own input validations (a malformed one fails `tofu plan`). Apply does the same.
- **The code's `import` blocks, before any call:** Plan reads the stage's own code files
  (the regular files directly in `tofu/<stage>/` named `*.tf`, `*.tf.json`, `*.tofu`,
  `*.tofu.json`, skipping what OpenTofu skips, `X.tofu` taking `X.tf`'s place;
  `internal/stage/imports.go`) and lists their top-level `import` blocks, skipping comments,
  strings and heredocs. A block with `for_each`, or whose `to` is not one literal resource
  address, stops Plan ("has an import block Plan can't check (<file> line <n>); write each
  object to adopt in its own import block"), and so does a code file it can't read ("can't read
  the code of stage <stage>: <file>"), both before any `gcloud` or `tofu` call.
- **External calls, in order:** `gcloud kms keys list --keyring=<r> --location=<l>
  --project=<p> --format=json(name,labels)` with the job's own sign-in (no impersonation), after
  the `import`-block check, then, when a place, the handed-on object or a found input names a
  labelled bucket, one `gcloud storage buckets list --project=<seed> --format=json(name,labels)`
  with the job's own sign-in, then `gcloud auth print-access-token
  --impersonate-service-account=<-ro account>` (masked at once), one `gcloud storage objects
  describe` of the stage's state object (its generation), impersonating the same account, for
  stage `2-project-factory` one `gcloud storage objects describe` of
  `gs://<iac-outputs>/tfvars/0-org-setup.auto.tfvars.json` (what stage 0 hands on: the unit
  folders; `handedOn`), impersonating the same account, then
  in `tofu/<stage>/` `tofu init`, `tofu state pull` (only when the code has `import` blocks or
  the stage is the one to untaint; never shown), `tofu providers schema -json` (only with a
  description of an object not in the state), then either `tofu plan -refresh=false
  -lock=false` or, with objects to untaint or import, the scratch copy's `init`, `state push`
  and `plan` (see "Untaint" and "Import"), and `tofu show -json plan.tfplan` when there are
  changes. Nothing else. `gcloud` gets the job's environment without
  any `STATE_KEY*` setting.
- **Adoption:** an `import` block is paired by its `to` with a description in
  `tofu/<stage>/imports/` (see "Import"), as text before any call. A block with no description
  whose `to` is not among the state's managed resource addresses stops Plan before `tofu plan`:
  "stage <stage> would adopt <addr>, … (not in its state yet) with no description: describe
  each object to import in its own file of tofu/<stage>/imports/ …", the addresses sorted, once
  each. A block for an object already in the state is inert, as OpenTofu treats it. The state's
  addresses are read only from the state, through the backend, with no lock. A described object
  not in the state is planned from a seeded copy of the state (see "Import"), so the plan never
  imports. As a backstop, a saved plan whose `tofu show -json` has any change with a non-null
  `importing` stops Plan ("would adopt"), and the saved plan is removed.
- **OpenTofu's environment:** the access token as `GOOGLE_OAUTH_ACCESS_TOKEN`, an enforced
  AES-GCM `TF_ENCRYPTION` with the stage key for state and plan; every other `GOOGLE_*`,
  `CLOUDSDK_*`, `ACTIONS_ID_TOKEN_REQUEST_*`, `TF_CLI_ARGS*`, `STATE_KEY*` and a caller's
  `TF_ENCRYPTION`, `TF_VAR_state_keys` and `TF_VAR_app_keys` are removed (stage 0 then gets the
  last two from the listing). Plan holds no GitHub or Gandi credential: every `TF_VAR_token_*`,
  `GANDI_*`, `GITHUB_TOKEN` and `GH_TOKEN` is removed, then `TF_VAR_token_repos`,
  `TF_VAR_token_labels` and `TF_VAR_token_planning` are set to `none`.
- **Stage 2's Apps** (change `missing-app-blocks-only-its-modules`): planning `2-github`, after
  the ring's listing and before the `-ro` access, the command checks each App (`readonly`,
  `repos`, `labels`, `planning`) as far as it can without signing: its manifest and client ID in
  `config/github/apps/`, exactly one key labelled `tackler-role=app-<role>` in the listing, and
  that key's versions (`gcloud kms keys versions list --key=<id> … --format=value(state)`, the
  job's own sign-in) holding one `ENABLED`. A module with a credential whose own App or the
  read-only App isn't ready is left out with OpenTofu's `-exclude=module.<name>` (Decision 1 of
  that change: nothing in it is planned or touched, its objects stay in the state as they are;
  `count = 0` would destroy them, `-target` would need every other address); the rest is planned.
  A version listing that fails stops the plan with gcloud's reason, never leaves a module out.
  Plan can't see whether an App is installed: Apply still finds that.
- **Results:** `changes`, `modules` (top-level modules the plan changes) and `state-generation` in
  `GITHUB_OUTPUT`; a `## Stage <stage>` section with the plan's text on the run page, and for
  stage 2, when it left modules out, a section "## Stage 2-github: modules left out" with a
  line per module: the App, what is missing and what to do (the sign-in page's
  `/setup?app=<App>`, `/setup` when the manifest can't be read, for a manifest or client ID;
  `Setup · Import an App key` with the string that page shows for a key). The sign-in page's
  address is the callback of `config/github/apps/signin.json` without its path, read only when a
  module is left out (it can't be read: the plan stops naming the file). The saved plan is
  `tofu/<stage>/plan.tfplan`, kept only when there are changes. `stage plan-run`, when it planned
  stage 2, also leaves `manual-steps.json` in its working directory (the modules left out with
  their reasons, `[]` when none; removed at the start and on every stop, so it exists only when
  this run planned stage 2) for the steps issue (below).
- **Stops** (exit 1, one `::error::` line, no results, no saved plan): bad settings, unknown stage,
  a code file that can't be read, an `import` block Plan can't check, the key ring can't be
  listed ("can't list the keys of <ring>; check that stage 0 lets this job's environment list
  them: …"), a key the stage needs missing or doubled ("no key labelled tackler-role=<x> on key
  ring <ring>", "<n> keys labelled …: <names>"), all before the `-ro` access; the `-ro` account
  can't be impersonated, no state yet, a state that can't be read, for stage
  `2-project-factory` nothing handed on by the stage before yet ("stage <n> has handed nothing on yet
  (<object>); apply stage <n> first", when gcloud says the object matched no objects) or the
  handed-on object can't be read for any other reason ("can't read <object>: <error>"), an
  object to adopt (in the code or the saved plan), OpenTofu failing. The hand-on check is the
  command's, before OpenTofu, so a missing object is named as the cause rather than surfacing as
  a provider error from the stage's code.

What Plan never does, and why: it never reads the objects Tackler manages (refresh is always off
and nothing can turn it on), lists the ring's keys (names and labels) and, at stage 2, the App
keys' versions (states only), nothing more of the ring,
never reads the bucket's settings, and creates
nothing, not even a lock or a first state. It never adopts an object: an `import` block for an
object not in the state would make `tofu plan` read the live object even with refresh off, so
Plan either stops before OpenTofu plans (no description) or plans a copy of the state that
already holds the described object (see "Import"). A stage without state needs an approved run
that reads the live objects, which isn't built yet. The `-ro` accounts can therefore stay limited to
their own state and what is handed on to their stage.

Decided: each stage acts as its `-ro` account by impersonation, as main does; keys are found on
the key ring by label (owner's review, replacing the state key settings; repository variables
`GCP_STATE_KEY_*` are no longer read; the owner deletes them at the cut-over). Proposed and
awaiting the owner: the no-state stop (`openspec/changes/archive/*-plan-one-stage/design.md`
and `*-plan-stops-at-first-changed-stage/design.md`, Open Questions).

## Plan run (spec: `plan-run`)

`stage plan-run` is the whole Plan run: it plans `0-org-setup`, `2-project-factory`, `2-github`,
`3-weave` in that order, each exactly as `stage plan` does, and stops at the first stage with changes. So at
most one stage is reported to apply, and a later stage is planned only against an earlier one
that is already applied. Every decision (which stage is next, where to stop, what is reported)
is in the command, where behaviour tests reach it; `.github/workflows/plan.yaml` ("Setup · Plan",
by hand or on a push to any branch but `main`, environment `plan`, on `main` in concurrency group
`tackler-state`) only builds
Tackler's provider and the sign-in image (before the sign-in; see "Stage 2" and "Sign-in
service"; the image is pushed nowhere), signs in once and runs it, with no conditions and no
inputs but the two optional untaint inputs when started by hand (see "Untaint").

A second job, `comment`, keeps one comment with a branch's plan on its open pull request: the run
page's text and plan ID, or that the Plan failed. It is shell and the runner's `gh`, checks out
nothing, and its token alone may write to pull requests. It comments only when the planned commit is
still the pull request's newest, so an older run never replaces a newer plan. A Plan that finished
before the pull request was opened comments nowhere; the next push does, or the job run again.
`gh` edits the last comment `github-actions[bot]` wrote there, so no other workflow may comment on
pull requests with the job's own token.

- **Settings:** `SEED_PROJECT`, `STATE_BUCKET`, `KEYRING`, `GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY`, and the run's number
  `GITHUB_RUN_ID` (set by GitHub Actions in every job; checked even when nothing will be
  applied), all checked first; then the checkout's git tree is read, before any stage is used. No state key setting. The workflow also
  passes `SEED_PROJECT_NUMBER`, `ORG_ID`, `BILLING_ACCOUNT` and `ALERT_EMAIL`. They come
  from `bootstrap.env` on the branch `environment`, which holds what the bootstrap run printed: before
  the sign-in one step checks that branch out into `environment/` and the next hands the file to the
  later ones through `GITHUB_ENV`, in Plan, Apply and App import alike. The branch is orphan, holds only
  this organization's settings and has `main`'s protection (the organization's ruleset). A change on it
  starts no Plan and isn't covered by a plan ID's git tree: Apply's own plan differs if it matters. No workflow
  reads a repository variable ([weave/ADR-0011](https://github.com/tunnel49/weave/blob/main/docs/decisions/0011-settings-on-environment-branch/adr.md)).
  Each stage gets those it declares, checked on reaching it, so a later stage's missing setting stops the run only when it is reached. It sets
  none of `GITHUB_REPOSITORY_ID`, `GITHUB_REPOSITORY_OWNER_ID` and `GITHUB_REPOSITORY_OWNER`:
  the runner's own reach it.
- **Keys:** each stage lists the ring once, as `stage plan` does. Stage 0, reached first, needs
  every state and App key (its inputs name them all), so a key missing or doubled anywhere stops
  the run before any stage is planned.
- **A later stage is not used before it is reached:** its directory, state, `-ro` account and
  OpenTofu's use of its key wait until then. While bootstrapping, stage 0 has changes and the
  later stages need not exist yet.
- **Results:** `stage`, `changes`, `modules`, `state-generation` in `GITHUB_OUTPUT`, for the stage
  to apply or empty when none. The run page has each planned stage's section, then "Stage to
  apply" with, for `2-github`, the modules that need write access at Apply, then the stages not
  planned (the next run plans them, after it is applied), then the plan ID with how to
  apply it (see "Seal and plan ID"): the ID alone in its own fenced code block, so github.com
  shows a copy button on it, and right after it a link to Setup · Apply's workflow page, from
  `GITHUB_SERVER_URL` and `GITHUB_REPOSITORY` (GitHub can't fill a dispatch input from a URL, so
  the ID is pasted there); or "Nothing to apply". When stage 2 left modules out, that
  last section also says "Left out until their Apps are ready: <modules>", whether or not there
  is a stage to apply; leaving every module with a credential out is a valid run. Only the stopping stage keeps its
  saved plan. The plan ID is shown once, on the run page, and is not an output.
- **Stops:** any stage that can't be planned fails the run, with no results, no saved plan and
  no `sealed-plan/`, even when an earlier stage was planned. That includes a reached stage whose
  code would adopt an object with no description or whose saved plan imports one, so no plan
  that imports is ever sealed. Every stage's descriptions are read as text before the run's
  first call, so a wrong description in a later stage stops the run at once; anything else in a
  stage the run doesn't reach waits until the run reaches it.

Not carried over from main: choosing stages by hand, the refresh setting, planning stages after
one with changes, read-only App tokens and the Gandi read token in Plan.

## Seal and plan ID (specs: `plan-run`, `plan-id`)

The approval of an apply is the approver starting Apply with a plan ID, after reading the plan
on the Plan run's page. The ID names exactly what was read: the saved plan, the provider
binaries that made it, the files it was planned from (the git tree) and the state generation.

- **What `stage plan-run` seals, and when:** only when a stage has changes, after the last stage
  is planned and before the results are written, it writes `sealed-plan/` afresh:
  `plan-meta.json` (the record: `run_id`, `tree_sha`, `stage`, `state_generation`, `modules`,
  `untaint` (the objects Apply untaints, always present, empty when none; see "Untaint"),
  `imports` (the objects Apply imports, always present, empty when none: `to`, `id`,
  `description` (the file's path) and `sha256` of its bytes, sorted by address; see "Import"),
  as JSON with two-space indent) and, under `<stage>/`, a copy of that stage's `plan.tfplan`
  (no provider and no dependency lock: Apply fetches its own), and for
  `2-github`, when it left modules out, `left-out.json` (each module left out with the reason
  its run page gave; Decision 3 of `missing-app-blocks-only-its-modules`), written straight into
  the seal, so the plan ID covers it and `plan-id open` lays it over `tofu/2-github/`. Nothing
  of an earlier stage. `sealed-plan/` is removed at the start of every run and on every stop, so with
  nothing to apply, or after a stop, there is none. The decision is the command's
  (`internal/stage` calling `internal/planid`), not a workflow condition.
- **A plan made on a branch** (tackler#205): Plan runs on every push to a branch other than `main`, so a pull request shows its
  plan beside ci, and Apply takes that plan ID once `main` has the same files. When the branch was
  behind `main`, or an Apply changed the stage's state since, Apply refuses it: start Setup · Plan
  by hand on `main` and use its plan ID. The merge starts no Plan (tackler#350): it would repeat the
  branch's and hold up the Apply. The branch's run is a `push` run, since a
  `pull_request` run's workflow and files come from a merge commit GitHub's record of the run
  doesn't name. The run is titled with the branch's name (`run-name`), since the last commit is often
  a merge of `main`. Plan restores no GitHub Actions cache: an earlier push to the branch could have
  filled it. `tofu init` runs with `-lockfile=readonly`, so a provider the committed lock doesn't
  name stops Plan, as it would stop Apply.
- **Kept seven days,** to outlast a review: `.github/workflows/plan.yaml` uploads `sealed-plan/`
  as the artifact `plan`, retention seven days, in one step with no `if:` and
  `if-no-files-found: ignore`; it needs no extra permission.
- **The plan ID:** `<branch>:<run number>:<16 hex digits>`. The branch (the name of the run's ref)
  is there for Apply's run title, `Apply <plan ID>`, which can only show what the run was given;
  git allows no colon in it. Colons, not dashes: chat tools join digits across a dash and redact
  the ID as a card number (change `plan-id-colon`). The digits are the start of a SHA-256 over
  the sealed files sorted by path, one line `<path>\x00<sha256 of the content>\n` each. Paths
  and contents are in it; modes, times and the branch are not. A plan ID is read as people type it:
  white space around it and upper-case digits are forgiven; anything else is refused with a one-line
  message that says what a plan ID looks like (the value quoted and cut, so it can't start a
  workflow command).
- **`plan-id check-run`** (`cmd/plan-id`, logic in `internal/planid`), settings `PLAN_ID`,
  `GITHUB_REPOSITORY`, `GITHUB_API_URL`, `GITHUB_TOKEN`, `GITHUB_OUTPUT`: before
  Apply uses any other credential or fetches anything, reads that one run from the GitHub REST
  API with the job's token (no redirect followed, 30-second timeout) and refuses, each with its
  own message, a run that is not found, of another repository, not of `plan.yaml`,
  not started by a push or by hand, of another branch than the plan ID names (so that Apply's title
  can't name a wrong one), not finished, not successful, or of other files
  than Apply's checkout holds ("main has other files … run Setup · Plan again"): the tree GitHub
  names for the run's commit (`head_commit.tree_id`) isn't the checkout's. The run may be on any branch (tackler#308): its workflow and code are in
  the tree. A `pull_request` run is refused, since its workflow comes from a merge commit with the
  pull request's base, which GitHub's record of the run doesn't name. Accepted: `run=<n>` in
  `GITHUB_OUTPUT`.
- **`plan-id open <dir>`**, settings `PLAN_ID`, `GITHUB_OUTPUT`: after the run's
  artifact was fetched into `<dir>`, refuses an empty or missing directory; anything that is not
  a sealed regular file of the record's stage (a file of another stage, another file of the
  stage, a symbolic link, a directory outside the stage); files that don't hash to the ID; a
  malformed record; a record of another run or git tree. Only then does it lay the stage's files
  over `tofu/<stage>/` (provider binaries executable) and write `stage`, `state-generation`,
  `modules`, `untaint` and `imports` (each the addresses separated by single spaces, empty when
  none) to `GITHUB_OUTPUT`. A malformed record includes an untaint list that is missing, not a
  list of strings, or holds anything but distinct literal resource addresses without white
  space, and an imports list that is missing or not well formed. Each recorded description must
  be in the checkout, in the stage's `imports/`, and hash to the record (defence in depth: the
  tree check already makes the checkout the planned one). A refusal writes nothing, places nothing and never shows the
  record's generation or modules.
- **Files, not commits** (change `bind-plan-to-tree`, tackler#206): both sides read
  `git rev-parse --verify HEAD^{tree}` in their checkout (`planid.Tree`). Equal trees are
  identical files, so the same build and plan, whichever commit holds them; a squash merge makes a
  new commit with the branch's tree. `check-run` relies on GitHub's word for the run's tree, since
  the record is written by the run itself. It is the whole repository's tree: the plan also depends
  on the Go code and the workflows.
- **Correction to main:** a file outside the seal makes `open` refuse the plan; main ignored such
  files while unpacking them over its checkout.
- **How Apply wires them:** see "Apply": checkout at main; `plan-id check-run` with `PLAN_ID`
  from the input through `env:` and `permissions: actions: read`; `actions/download-artifact`
  of artifact `plan` from the run it reports into `$RUNNER_TEMP/plan`; `plan-id open` on it;
  only then the Google sign-in.

Not carried over from main: the refresh kind in the record and in what Apply learns, a record
shaped for three stages, ignoring files outside the seal, and `plan-id seal` as a separate
workflow step behind an `if:`. The choices made without the owner are listed in
`docs/owner-review.md` (Change 3).

## Apply (specs: `stage-apply`, `require-operator`)

Starting "Setup · Apply" (`.github/workflows/apply.yaml`, by hand, input `plan`, environment
`apply`) with a plan ID is the approval. The workflow decides nothing (no `if:`, no input in a
shell line, no step that gets an App or DNS token, no secret; only `stage apply` obtains module
credentials); it runs the commands in this order, and a step that fails stops the run.

Its one job, `apply`, runs:

1. **`require-operator`** (`cmd/require-operator`, logic in `internal/operator`), right after
   the toolchain: settings `GITHUB_TRIGGERING_ACTOR` (the person who started this attempt, so a
   re-run checks the re-runner), `GITHUB_REPOSITORY`, `GITHUB_API_URL`, `GITHUB_TOKEN` (the
   job's). A name that is not a GitHub login (a bot's) is role `none` without a request;
   otherwise one request, `GET /repos/<repo>/collaborators/<login>/permission`, read as
   `role_name` (`permission` maps maintain to write), 404 as `none`, no redirect followed,
   30-second timeout. Only `admin` and `maintain` go on; anything unreadable stops ("can't read
   the role of …"). The token is never shown.
2. The provider build (as Plan's, see "Stage 2"; without it stage 2's `tofu init` fails) and
   the sign-in image build (as Plan's, see "Sign-in service").
3. **`plan-id check-run`**, the download of artifact `plan` into `$RUNNER_TEMP/plan`, and
   **`plan-id open`** on it (see "Seal and plan ID").
4. **The Google sign-in**, once, with the workload identity provider only.
5. **`stage apply "$STAGE"`**, told the stage, `PLANNED_GENERATION`, `UNTAINT` and `IMPORTS` by
   `plan-id open`'s outputs through `env:` (not its output `modules`), with the same settings as
   Plan (`bootstrap.env`); `GITHUB_API_URL` and
   `GITHUB_REPOSITORY_OWNER` are the runner's own. The job token is not given to it.

On `main`, `plan.yaml` (at the workflow's level) and `apply.yaml`'s job `apply` share `concurrency: tackler-state`
(no cancelling, `queue: max`), so a Plan and an Apply never run at once: an Apply waits for
another Apply or for a Plan of `main` started by hand, and a Plan started while an Apply runs waits for it, so it reads the state as the
Apply left it. `queue: max` keeps every waiting run in the order it started waiting (up to 100),
so a Plan arriving while an Apply waits no longer replaces, and so cancels, that Apply
(actionlint 1.7.12 doesn't know the key yet: `.github/actionlint.yaml` ignores that one message).
A Plan of another branch has a group of its own (`plan-<run>`), so it waits for nothing
and holds nothing up; it only reads, and an Apply meanwhile makes Apply refuse its plan ID. A new
push doesn't cancel it: GitHub refuses `queue: max` with `cancel-in-progress: true`, and `queue`
takes no expression.

`stage apply <stage>` (`internal/stage`):

- **Checks before any call**, in order: one stage argument, no flag (exit 2); the stage
  (`unknown stage`); the settings `SEED_PROJECT`, `STATE_BUCKET`, `KEYRING`
  (`projects/<p>/locations/<l>/keyRings/<r>`, every stage; no state key setting is read),
  `PLANNED_GENERATION` (digits) and `GITHUB_STEP_SUMMARY`, and for stage 2 only `GITHUB_API_URL` (http or
  https) and `GITHUB_REPOSITORY_OWNER` (a GitHub login) and, for each App `readonly`, `repos`,
  `labels` and `planning`, its manifest `config/github/apps/<role>.json` (main's: `name`
  `t49-tackler-<name>` (the name in the manifest), a non-empty `default_permissions` of `read`/`write`) and its client
  ID `config/github/apps/<role>.client-id` (one token), and `SIGNIN_IMAGE_LAYOUT`, an OCI image
  layout whose index names the image `SIGNIN_IMAGE` gives, every problem in one message;
  `tofu/<stage>/plan.tfplan` present; the settings of the inputs the stage declares, as Plan
  (see "The settings a stage declares"), which reach OpenTofu in every `tofu` call. A
  `tofu/<stage>/fresh.tfplan` is removed once the stage is known, and whatever the outcome.
- **The stage's key:** found as Plan finds it, by its label on `KEYRING`, with one listing
  (`gcloud kms keys list`, the job's own sign-in) before the read-write access; stage 0 gets
  `state_keys` and `app_keys` in every `tofu` call. A listing that fails, or a key missing or
  doubled (a later stage's missing key is left out, as in Plan), stops before the read-write
  access with Plan's messages.
- **The read-write account:** `tackler-<name>-rw@<seed>.iam.gserviceaccount.com`, by
  impersonation from the job's sign-in (`gcloud auth print-access-token
  --impersonate-service-account=<rw>`); every `gcloud` call names it, no read-only account is
  used. Google gives it only to the approver's own first attempt of `apply.yaml` (stage 0's
  `approved` mapping, see "Access"); any other run gets nothing, and Apply stops:
  "can't act as <rw>: only the approver's own first attempt of Setup · Apply may act as it".
  The token is masked at once and reaches OpenTofu as its only Google credential
  (`TofuEnvironment`, as Plan: the stage's encryption, no `TF_CLI_ARGS*`, no inherited GitHub or
  Gandi credential, and `none` for the module tokens except stage 2's credentials
  below).
- **Starting a later stage's state (after stage 0 only):** once stage 0 is applied, each later
  stage with a directory is looked for at its own place (its `state-place.json`), as its own read-write account, and, when that holds no state, at the
  place it moves `from`, as that place's read-write account (change `stage-0-state-to-iac-org`:
  stage 0's own account, `iac-org-rw` once it moves, reads no other stage's state). A stage
  with no state at either gets its empty state, as the bootstrap run starts one: in a temporary
  directory a `main.tf` of only `backend "gcs" {}`, `tofu init -backend-config=bucket=<bucket>
  -backend-config=prefix=<prefix>` of its place and `tofu apply -auto-approve`, as the place's
  `-rw` with that stage's key (found by label, listed again: the key may be new). A failed
  attempt, looking or starting, is tried
  again after `StartWait` (20 seconds), nine attempts in all (a new account or grant takes a
  while to reach every Google service); then Apply stops with the last upstream message, saying
  stage 0 was applied. The run page gets "Stage <stage>: state started". Plan is unchanged: it
  still refuses a stage with no state.
- **The state version:** the state object's generation must equal `PLANNED_GENERATION`; a
  missing object ("has no state"), an unreadable one, or another generation ("has changed since
  it was planned … run Setup · Plan again") stops before OpenTofu runs.
- **Apply's own providers:** `tofu init -lockfile=readonly` in the checkout, with the stage's
  read-write token, before anything else uses OpenTofu: it installs the versions and hashes the
  committed lock names and stops on any other provider. Tackler's own, which has no hash there,
  comes from the build of the checkout (`cmd/build-provider`). A stage whose state is to move is
  initialised where its state is, with that place's token, then again at the new place.
- **The new plan:** `tofu show -json plan.tfplan` (the approved plan), then `tofu plan
  -detailed-exitcode -out=fresh.tfplan` with refresh and lock on (no `-refresh*`, `-lock*` or
  `-target`), against the live objects. Its text is never shown
  (it would print the values that differ); its stderr is. Exit 0 counts as a plan that changes
  nothing; on 2 it is read with `tofu show -json fresh.tfplan`.
- **Apply adopts only the sealed imports:** when the approved plan imports anything, or the new
  plan imports an object not in `IMPORTS`, Apply stops after reading both and before comparing
  them, so before any write credential (stage 2) and before `tofu apply`: "nothing was applied
  to stage <S>: the plan would adopt <addr>, … (not sealed with the plan you approved) …", the
  addresses sorted, once each. Then a sealed import the new plan doesn't make, or makes with
  another ID, and a live object that differs from its description stop it (see "Import"). The
  run page gets nothing but, for a live difference, its "not imported" section; stage 2's read
  tokens are revoked as on every stop.
- **The comparison** (`stage.CompareImporting`, `stage.ComparePlans` without imports; a sealed
  import's `importing` with the sealed ID is no difference): the plans agree when they have the same changes
  (managed objects, by address and deposed key, whose actions are not no-op or read, or that are
  moved), each with the same actions (exact order), previous address,
  the same set of changed attribute paths and the same planned value at each (or both known
  only after apply), and the same output changes. Before values and attributes neither plan
  changes don't count; `null`, `{}`, `[]` and absent are the same, so issue 35's empty `labels`
  map where the state had none doesn't stop Apply. An outside change to something the code sets
  adds a changed path to the new plan and stops it, in either direction. An update whose every
  changed path is known only after apply is no change (change `fill-in-update-agrees`): an
  object never read back after its create (stage 2's sign-in service, Apply run 49326594359)
  makes the state-only Plan seal such an update, while Apply's refreshed plan sees the values
  already there; Apply then applies its own plan, which writes them into the state.
- **What is shown on a difference:** nothing is applied; the log (before the `::error::` line)
  and the run page's "## Stage <S>: not applied" list each differing object (or output), its
  action in each plan (`create`, `update`, `delete`, `replace`, `import`, `move`, `forget`,
  joined with `+`, or `none`) and the top-level names of the differing attributes (never a map
  key, never a value): the run page is the overview, the log carries everything needed to
  troubleshoot. Every other stop writes nothing to the run page but, once objects were
  untainted, the section that lists them.
- **The live objects are recorded on a difference** (change `apply-records-live-state`): Plan
  never reads the live objects, so a live object that differs from its state (stage 2's sign-in
  service, whose live `template` was not the create-time value the state held) would make every
  Plan seal the same plan and every Apply refuse it. On a difference Apply runs `tofu apply
  -refresh-only -auto-approve -input=false -no-color` with the new plan's environment (the
  read-write access, the stage's key, stage 2's read credentials; no write token; the modules the sealed plan left out left out
  again with the same `-exclude` arguments, since no credential is made for them), which writes
  only the state, under the lock, and changes no live object; its standard output (values of the
  objects changed outside OpenTofu, and outputs) is discarded. The message and run page say that
  nothing live was changed, that the state now records the live objects, so the plan ID can't be
  applied, and that the next Setup · Plan shows the change they need (after an untaint, also
  what was untainted). When the refresh fails the stop holds OpenTofu's standard error and says
  the state may not have been updated. No other stop runs it: the adopt and import checks, a
  live object that differs from its description, the generation check and every earlier failure
  write nothing.
- **The image push (stage 2):** once the plans agree and before the write credentials and
  `tofu apply`, every Cloud Run service (`google_cloud_run_v2_service`) the new plan creates or
  updates is read for its image. Each must be `<location>-docker.pkg.dev/<SEED_PROJECT>/tackler/…`
  by the digest `SIGNIN_IMAGE` gives, or Apply stops before any write ("nothing was applied to
  stage 2-github: the plan deploys the image …"). Then the built image is pushed from
  `SIGNIN_IMAGE_LAYOUT` (`signinimage.Push`) with the read-write token as the password of
  `oauth2accesstoken`: each blob the repository doesn't hold (`HEAD` 404) is uploaded (`POST`,
  then `PUT` with `?digest=` to the address given, which must be on the same host), then the
  manifest is put by its digest, never a tag. A refusal stops with the registry's status and
  body; nothing is applied. A plan that deploys no image pushes nothing; stages 0 and 1 never
  push. `stage.Main` takes the registry's address as an argument (`""` is
  `https://<the image's host>`), so tests point it at the stand-in registry.
- **Applying:** the new plan, `fresh.tfplan`, never the sealed one, with OpenTofu's lock held;
  its output is passed through, and it performs the sealed imports. Success appends "## Stage
  <S>: applied", with `Imported:` and each imported object's address and ID when there are
  any. A failed apply says
  "tofu apply failed for stage <S>; the state records what was done", and to plan again.
- **Stage 2's module credentials** (`internal/stage`, `internal/apptoken`), obtained, scoped
  and revoked by `stage apply` itself:

  | Module | New plan (read) | Apply, when the approved plan changes it (write) | OpenTofu input |
  |---|---|---|---|
  | `labels` | readonly App, read half of `labels.json` | App `t49-tackler-labels`, `labels.json`'s permissions | `TF_VAR_token_labels` |
  | `planning` | readonly App, read half of `planning.json` | App `t49-tackler-tracking`, its permissions | `TF_VAR_token_planning` |
  | `repos` | readonly App, read half of `repos.json` | App `t49-tackler-repos`, its permissions | `TF_VAR_token_repos` |

  Any other module gets no GitHub credential. "The read half" is every permission of
  the module's manifest as `read`. Order: after the approved plan is read, the write set is
  `stage.WriteSet` of it (the modules of the table it changes; nothing set, typed or inherited
  can widen it), then the read credentials (one readonly login, tokens for `labels`,
  `planning`, `repos`, but none for a module the sealed `left-out.json` names); the new plan is
  made with them, with `-exclude=module.<name>` for each module left out at Plan, whatever its
  App's state now (the apply of that saved plan carries the exclusion; a seal without the record
  leaves nothing out); a module left out gets `none` as its token; only once the plans
  agree are the write credentials got (each changed module's own App login and token), and `tofu apply` gets them, the other modules keeping
  their read credential. `tofu show` gets `none` for every module. A refused comparison makes
  no write credential.
- **App logins signed by Cloud KMS:** the key labelled `tackler-role=app-<role>` in `KEYRING`
  (`gcloud kms keys list`, exactly one), its highest enabled version (`keys versions list`),
  and `gcloud kms asymmetric-sign` (SHA-256) of an RS256 JWT (`iss` the client ID, `iat` now
  − 60 s, `exp` now + 540 s) through a file in a fresh private temporary directory, removed
  afterwards; no private key is ever fetched. Then `GET /orgs/<owner>/installation` and `POST
  /app/installations/<id>/access_tokens` with exactly the permissions asked (an answer with
  other permissions is refused and that token revoked); 30-second timeout, no redirect
  followed. The KMS calls use the job's own sign-in, not the `-rw` account.
- **Masking and revocation:** every login and token is masked (`::add-mask::`) as
  soon as it exists, and reaches OpenTofu only as its own module's input: never an argument, a
  file or a line of output. Every GitHub token the run made is revoked (`DELETE
  /installation/token`) when the command ends, applied, refused or failed; one that can't be is
  a `::warning::` naming its module and kind ("could not be revoked; it expires within the
  hour") and changes nothing else. A cancelled run's tokens are not revoked (they expire within
  the hour).
- **Stops naming the module:** "can't get read access for module <m>: <cause>" before the new
  plan, "can't get write access for module <m>: <cause>; nothing was applied to stage
  2-github" after the comparison, with a cause from a fixed list (no key labelled …, <n> keys
  labelled …, no enabled version …, Cloud KMS did not sign for …, GitHub answered <status> for
  the installation of / a token of …, GitHub can't be reached for …, GitHub gave other
  permissions than asked, the secret <name> can't be read); never a credential, a response body
  or gcloud's words. A readonly login that fails names the first module, `labels`.
- **The run page** gets, once the write credentials are got and before `tofu apply`, the
  sealed plan's "## Stage 2-github: modules left out" section (when it left any out, with the
  reasons the Plan run's page gave), then "## Stage 2-github: write access" with "Write
  access: …" and "Read access only: …" (sorted, `none` when empty, a module left out in neither); it stays when the apply fails. A run page that can't be written then stops
  before anything is applied.

Not carried over from main: the refresh-only drift check and its messages, the "undo them" and
"keep them" options, applying the sealed plan, the vendored shell `require-operator` action,
giving unchanged modules no credential, minting read tokens in Plan, main's composite actions
`mint-app-token`, `mint-read-only-tokens`, `fetch-gandi-token` and `revoke-app-tokens` (and
minting in workflow steps behind `if:` conditions), and the `<MODULE>_KEY_VERSION` variables.
The choices made without the owner are listed in `docs/owner-review.md` (Changes 4 and 4b).

## Untaint (spec: `stage-untaint`)

A create that fails after the object exists leaves it tainted in the state, and every later plan
replaces it (tackler#132: `google_cloud_run_v2_service.tackler` in stage 2). Clearing the taint
goes through the same gate as any change: given to Plan, checked and sealed with the plan,
carried out by Apply only in the approver's own run, from the plan ID. No unsealed untaint run,
no access change.

- **Inputs** (Decision 3 of `sealed-untaint`): Setup · Plan, started by hand, takes
  `untaint-stage` (a choice of `none`, `0-org-setup`, `2-project-factory`, `2-github`, `3-weave`, default `none`)
  and `untaint` (the addresses separated by spaces, default empty); they reach `stage plan-run`
  as `UNTAINT_STAGE` and `UNTAINT` through `env:`, never a shell line. Empty, or `none` with no
  addresses, is an ordinary run. Checked with the other settings before any call: a known stage,
  each address one literal resource address (as an `import` block's `to`; no `data.`, no
  module alone, no `[*]`, no flag) given once, and both or neither. A resource whose index key
  holds white space can't be given (none of Tackler's do), and `plan-id` refuses such an address
  in a record.
- **Earlier stages** (Decision 4): planned as always; one with changes stops the run ("can't
  untaint in stage … before stage … is applied"), sealing nothing, so an approver can't apply
  the earlier stage believing the untaint is in it.
- **The named stage** (Decision 1): with its read-only access, `tofu state pull` (the state
  decrypted, in memory only, never printed or written in plain text) checks that each address is
  a managed object of the state and tainted, every refused address named in one message. Then a
  scratch copy of the stage beside it under `tofu/` (so `../../config/…` still resolves) gets an
  override with `backend "local"`, `tofu init -reconfigure`, `tofu state push` of the pulled
  state with those instances' `status` removed (on standard input, encrypted under the stage's
  `TF_ENCRYPTION`), and `tofu plan -refresh=false -lock=false`; the saved plan becomes the
  stage's `plan.tfplan`, sealed from the real stage directory as any plan. The copy is removed
  on every exit. The real state is neither written nor locked. The stage is sealed even when
  the plan has no other change; the run stops there.
- **Run page and record:** the stage's section says `Changes: untaint only` (or `yes …`) and
  lists "Objects Apply will untaint:" before the plan's text; the record's `untaint` holds the
  addresses in the order given, so the plan ID covers them and their order.
- **Apply** (Decision 2): `UNTAINT`, from `plan-id open` only, is checked with the settings
  (same form as Plan's). After every existing check (key, read-write access, state generation)
  and, for stage 2, the module read credentials, `tofu state pull` checks again that each address
  is in the state and tainted ("… run Setup · Plan again", nothing changed); then `tofu untaint`
  once per address, in order, with the read-write access and the stage's key, holding the lock;
  the run page gets "## Stage <S>: untainted" listing them; then the new plan and comparison as
  always. Plans that disagree leave the objects untainted: the message and the "not applied"
  section say what was untainted and that the state changed, so a new Plan is needed (it plans
  against the untainted state with no untaint inputs). A later `tofu untaint` that fails names
  its address, OpenTofu's error and the objects already untainted, and no plan is made.

The choices made without the owner are listed in `docs/owner-review.md` (`sealed-untaint`).

## Import (spec: `stage-import`)

An existing object is brought into a stage's state only from a committed description of it,
through the same seal and approval as any other change (change `import-declared-state`). Plan
stays state-only: it never reads a live object. The owner's rule: if we don't know what we are
importing, we have no business importing it.

- **The description** (Decision 1): `tofu/<n>-<name>/imports/<YYYY-MM-DD>-<name>.json`, one per
  object, beside its `import` block in the stage's `maintenance.tf`; a JSON object with exactly
  `to` (one literal address), `id` (the import ID), `provider` (the provider configuration
  address as the state writes it, `provider["<source>"]`, `.<alias>` for an alias, the root's
  for a module's resource), `schema_version` and `attributes`: an instance's attributes exactly
  as a state file (format 4) holds them, every attribute and nested block, nulls included. So a
  description can be cut from a state, and compared with what `tofu show -json` reads. A
  directory, so OpenTofu never reads it; the date is for cleanup. Pairing is by `to`: one
  block, one description, the same `id`, which must be one literal string in the block; two
  blocks for one object stop Plan before any call. A type with a sensitive attribute can't be
  described (a description is public). `internal/importdesc` reads and pairs them (messages name
  files, addresses and attribute names, never a value); ci's rules, Plan and Apply use it.
- **Seeding** (Decision 2): Plan reads the state once (`tofu state pull`, as for an untaint,
  never shown) for a stage with `import` blocks. An object already in the state is never seeded
  (its block is inert). Each described object not in the state is added by `stage.Seed`:
  joined to its resource when the state has it (another key of the same `for_each`), else a new
  resource (`mode`, `type`, `name`, `module` from `to`, `provider` from the description; no
  `each`, which OpenTofu 1.13 doesn't write either); the instance gets `index_key` from `to`,
  `schema_version` and `attributes` from the description, `sensitive_attributes` `[]`, no
  `private`, `dependencies` or `status`. The lineage is kept and the serial raised by one. The
  result is pushed into the scratch copy (with any untaint applied to the same copy) and planned
  there with refresh off and the `import` blocks present, so OpenTofu still checks each `to`
  and the plan imports nothing. A real-OpenTofu stage test (`seeded_import_test.go`) shows a
  label seeded this way plans as the one OpenTofu recorded.
- **The schema check** (Decision 3): after `tofu init`, `tofu providers schema -json` (offline,
  no credential); for each needed description the type must be in the named provider's schema,
  `schema_version` its `version`, the attribute names exactly the schema's attributes and block
  types, and no attribute (nested too) `sensitive`. A missing attribute would otherwise be
  seeded as null and show the approver a change the live object doesn't need.
- **Run page and seal** (Decision 4): the imports alone make the stage one to apply (`Changes:
  import only`, `untaint and import only`); the stage's section lists "Objects Apply will
  import:" (address and ID) above the plan, in the order blocks and descriptions pair. The
  record's `imports` holds each with its description's path and SHA-256 (see "Seal and plan
  ID"); `plan-id open` checks them and writes `imports`; apply.yaml passes it to `stage apply`
  as `IMPORTS` through `env:`.
- **Apply's order** (Decision 5): (1) before any call, with the settings: `IMPORTS`' form, then
  the stage's import blocks and descriptions with Plan's text checks (on every Apply, with
  imports or not) and each sealed address's description found ("… can't be found in the
  checkout … run Setup · Plan again"); (2) as always the key, the read-write access, the state
  generation, stage 2's read credentials and any untaint; (3) the new plan, refresh on, from
  the checkout's code with its `import` blocks: OpenTofu imports and reads each object while
  planning and writes nothing (no `tofu import` before, which would write the state before the
  checks); (4) the imports: the approved plan imports nothing, the new plan imports no object
  not sealed, and makes each sealed import with the sealed ID; (5) each imported object live
  against its description: the plan's `provider_name` against the description's provider
  source, the keys of `change.before` against the attribute names, each value as JSON (objects
  by key, lists in order, numbers by value, `null` unlike `{}`, `[]` and `""`); differences are
  named by top-level attribute only, in the log and the run page's "not imported" section, and
  nothing is written, not even the refresh-only record; (6) the comparison as always, a sealed
  import counting as agreeing; a plain disagreement records the live objects (see "Apply");
  (7) stage 2's write credentials (modules with changes only), the image push, `tofu apply` of
  `fresh.tfplan`, which writes the imports with the rest.

Not done here: making descriptions (by hand, or a later helper); import in Tackler's provider
(`github_label` has none, so Apply's plan fails with OpenTofu's error, nothing written);
`import` with `for_each`; removing applied blocks and descriptions. The choices made without the
owner are listed in `docs/owner-review.md` (`import-declared-state`).

## App import (spec: `app-key-import`)

"Setup · Import an App key" runs `cmd/app-import` (logic in `internal/appimport`) with the one
string the setup page shows after GitHub creates an App from one of
`config/github/apps/<role>.json`: `<App name>:<one-time code>`, split at the first colon. A
string without an App part, an App part that no manifest names, or a code part that isn't
letters and digits stops it before any call; the App's name is then the log's first line (the
run name is fixed: it can't be taken from the string, and must not hold the code). Before the
code is redeemed, everything on Google's side is checked, whichever App the string names
(GitHub's answer says which App the code is really for; a different one still gets its key, then
the run stops naming both): one key
labelled `tackler-role=app-<role>` for every manifest but the sign-in App's, an active import
job, and Secret Manager's permission test (`testIamPermissions`, REST, with the job's token
from `gcloud auth print-access-token`) saying the run may add a version to
`github-app-signin`. A failure stops with Google's reason and keeps the code.

GitHub's answer is then checked against the App's manifest: name and owner, permissions and
events, and, only when the answer holds them, `public`, a webhook URL (`hook_attributes`),
`callback_urls` and `redirect_url` (review finding M3). GitHub's documented conversion answer
holds none of these four, so today they don't protect anything (`docs/owner-review.md`).

Two outcomes:

- **An App with a key** (every App but the sign-in App): the PEM becomes PKCS #8 DER in one
  private temporary file, imported as a new version of its Cloud KMS key and removed; the
  report asks for `config/github/apps/<role>.client-id`.
- **The sign-in App** (`signin`, `t49-tackler-signin`): one new version of `github-app-signin`
  holding `{"client_id", "client_secret"}`, sent to Secret Manager's `addVersion` from memory
  (no file, no program, no argument). Its private key and webhook secret are dropped unused:
  nothing ever signs as the sign-in App. No client-id file. A refused version stops with
  Google's status and message and says the code is used up.

## Bootstrap program (spec: `bootstrap-program`)

`gcp-bootstrap` (`cmd/gcp-bootstrap`, logic in `internal/bootstrap`, gcloud and tofu through
`internal/run`) is the one-time program an organization admin runs by hand in Cloud Shell, from a
shallow clone (`docs/bootstrap.md`). It is the run allowed to change Google Cloud outside any
stage's state. It has one job, the **new-organization run**, and takes no argument: any prints
the usage and exits 2 before any call.

### New-organization run

Applies the whole of stage 0's own code once and hands its state to the bucket, so Plan and
Apply take stage 0 over. No creation logic of its own; its `gcloud` calls only
read.

- **Settings:** `PROJECT`, `ORG`, `BILLING`, `REPO_ID`, `OWNER_ID` (digits; the operator reads
  them with `gh api` before signing out, the program calls no GitHub API), `REPO` (default
  `tunnel49/tackler`), `PLAN=1`; checked before any call. `TACKLER_TOFU_RELEASES` replaces the
  release base URL, for tests only (what runs is fixed by the pin, not by where it came from).
- **Pinned OpenTofu:** `TOFU_VERSION` and `TOFU_SHA256` read from the clone's
  `.github/actions/install-toolchain/action.yaml` (the one place the pin lives);
  `tofu_<v>_linux_amd64.tar.gz` downloaded from the release, checked before extraction, kept in
  the work directory (checked again each run, downloaded again only when missing or changed),
  `tofu` extracted into `bin/`. A mismatch deletes the download and stops.
- **A new organization only:** with no local state of its own, it reads the seed project's
  buckets labelled `tackler-role=state`, the identity pool `github` (found, deleted or not, is
  refused; `NOT_FOUND` is the expected answer) and its `tackler-` service accounts; anything
  found stops it, naming it. A failed read stops it.
- **Names:** drawn once per seed project with `crypto/rand` (ring, five state keys, four App
  keys `t49-<6>`, bucket `t49-tackler-state-<6>`, all different) and kept in `names.json`
  before any tofu call; previews need real names because stage 0 validates them.
- **Work directory** `$HOME/.tackler-bootstrap/<PROJECT>/` (mode `0700`; Cloud Shell keeps
  `$HOME`): `names.json`, `passphrase` (`0600`, 32 random bytes in hex, made before the first
  apply; a preview uses a throwaway one and writes no state), `terraform.tfstate`,
  `bootstrap.tfplan`, the release, `code/` (a fresh copy on every run of the clone's
  `tofu/0-org-setup/` without `.terraform/`, and `config/`, plus `bootstrap_override.tf` with a
  `local` backend at `<work>/terraform.tfstate` replacing the `gcs` one), and `done`.
- **Encryption (`TF_ENCRYPTION`):** stage 0 enforces encryption and OpenTofu refuses the
  `unencrypted` method even as a fallback, so the local phase (init, plan, apply) uses a
  `pbkdf2` key provider with the passphrase and `aes_gcm`, both named `bootstrap`, enforced for
  state and plan. The move uses `cmd/stage`'s configuration exactly (`gcp_kms "stage"` with stage
  0's state key, `aes_gcm "stage"`; the names are in the state's metadata, so they must be
  `cmd/stage`'s) plus the `bootstrap` provider and method as the state's `fallback`; the
  read-back uses `cmd/stage`'s alone (`stage.Encryption`). The passphrase reaches tofu only
  through its environment.
- **Tofu calls**, in `code/tofu/0-org-setup/`, environment cleaned as `cmd/stage` cleans it, plus
  the operator's `GOOGLE_OAUTH_ACCESS_TOKEN` (`gcloud auth print-access-token`),
  `GOOGLE_BILLING_PROJECT=<seed>`, `USER_PROJECT_OVERRIDE=true` and stage 0's inputs as
  `TF_VAR_*` (`state_keys`, `app_keys` as HCL maps; the seed project's number from `gcloud
  projects describe`): (1) `init`; (2) `plan -out=<work>/bootstrap.tfplan`, the whole stage,
  `alert_email` from `ALERT_EMAIL` as `TF_VAR_alert_email` (never an argument) (a preview: without `-out`); (3) `apply` of that saved plan;
  (4) the override deleted, then `init -migrate-state -force-copy` with `-backend-config` naming the
  bucket and prefix of stage 0's place (`stage.ReadPlace` of the clone's `state-place.json`; the
  bucket found by its label with `gcloud storage buckets list --filter=labels.tackler-role=<label>`,
  exactly one, change `bootstrap-uses-fast-places`);
  (5) `state list` with the stage key alone, then `gcloud storage objects describe
  gs://<bucket>/<prefix>/default.tfstate` at that same place; (6) the passphrase, local state, plan and `code/`
  deleted, `done` written. A failed step stops the run naming it; nothing after it runs.
- **Stages' states** (change `bootstrap-starts-stage-states`), after (5) and before (6): for
  `2-project-factory`, `2-github` and `3-weave`, `gcloud storage objects describe` of the state at the
  stage's own place, found as stage 0's;
  only "not found" goes on (found: left as it is, no tofu call against it; any other answer
  stops). Then, in `code/states/<stage>/` (a `main.tf` with only an empty `gcs` backend), with
  that stage's own encryption (`stage.Encryption` of the key `state-<stage>`, the names Plan uses)
  and no `TF_VAR_*`: `init -backend-config=bucket=<bucket> -backend-config=prefix=<prefix>`,
  `apply -auto-approve` (writes an empty, encrypted state), `state list`, which must succeed and
  list nothing. Created only if missing, never touched afterwards: Plan and Apply manage it.
  `PLAN=1` names the missing ones and runs no tofu for them.
- **Resume**, from what the work directory and bucket hold: `done` prints "already set up" and
  the variables, no tofu call; a local state without its passphrase stops it; a local state with
  the state already in the bucket runs (5) and (6) only, after `init -reconfigure` on a copy
  without the override (never moving again, so a newer state there is never overwritten); a local
  state alone runs (1) to (6) without the organization check; nothing runs the check, then (1) to
  (6). `PLAN=1` does the same reads, plans from the local state (none when the state is already in
  the bucket, since the run plans nothing then) and says what is left.
- **Output:** names, tofu's own output, the destination (place and key labelled
  `tackler-role=state-0-org-setup`), then the lines of `bootstrap.env` to commit on the branch `environment`, `<NAME>=<value>`:
  `WIF_PROVIDER`, `SEED_PROJECT`, `SEED_PROJECT_NUMBER`, `STATE_BUCKET`, `KEYRING`, `ORG_ID`,
  `BILLING_ACCOUNT`, `ALERT_EMAIL`. No secret is printed.

## GitHub provider (spec: `github-provider`)

Tackler's own OpenTofu provider is the only thing that writes GitHub objects for the stages. Why not
the published one: [decision 0001](decisions/0001-own-github-provider/adr.md). `cmd/terraform-provider-github`
is the binary, `internal/githubprovider` the logic, built with the plugin framework and go-github
(the only Go code with dependencies). Stage 2's labels and repos modules use it; the build for Plan and
Apply is in "Stage 2".

- **Source and installation:** `tunnel49.local/tackler/github`, a hostname no registry answers.
  OpenTofu installs it from a filesystem mirror through `tofu init` like any provider (so it is
  in the lock and `.terraform/providers/`), not with `dev_overrides`.
- **Configuration:** `owner` and `token` (given through an ephemeral variable, so a saved plan
  and the state never hold it; Apply gives its own). Requests go to `GITHUB_API_URL` (default
  `https://api.github.com`), the address Actions sets and `stage apply` makes App tokens at;
  main read a test-only `TACKLER_API_URL`.
- **`github_label`:** `repository`, `name`, `color`, `description` (empty by default, sent as
  `""`), `id` `<repository>/<name>`. One label per request: Read `GET`s it, Create `POST`s it,
  Update `PATCH`es only the changed fields (`new_name` for a rename, so issues keep the label),
  Delete `DELETE`s it. A new `repository` replaces the label. A plan from the state alone sends no
  request. A label not found is taken as gone only if its repository answers; a 404 for the
  repository too fails the read, so a repository the token can't see never empties the state.
  Delete takes a 404 as done. 401 and 403 are explained, the 403 naming what was attempted.
- **`github_repository_settings`:** `repository`, `delete_branch_on_merge` and, optional,
  `pull_request_creation_policy` (`all` or `collaborators_only`), `squash_merge_commit_title`,
  `squash_merge_commit_message`, `merge_commit_title` and `merge_commit_message` (GitHub's values;
  a message is always sent with its title, since GitHub refuses it alone), `has_wiki`,
  `allow_squash_merge`, `allow_merge_commit`, `allow_rebase_merge` and `allow_auto_merge` (on or
  off), `id` the repository's name. Settings of an existing repository, never the repository itself: Create and
  Update send one `PATCH` of the repository holding only the settings that change (GitHub
  answers 404 for a repository that doesn't exist, so none is made); Read `GET`s the
  repository; Delete writes nothing. `issue_creation_policy` (optional, `all` or
  `collaborators_only`) is only in GraphQL: where it is managed, Read asks for it with a query of
  its own, and a change is one `updateRepository` after the `PATCH`. `topics` (optional, a set) is all
  of the repository's topics: read from the repository, and changed after the `PATCH` with a `PUT` of
  the whole list, GitHub's only call for them (change `repository-topics`). GitHub shows merge settings only to a token with the
  contents permissions, which Tackler's Apps don't hold, so a read without the field keeps the
  state's value: Plan can't see a change made by hand. An optional setting the state doesn't record
  isn't read: either none is configured, and the repository keeps its own, or Apply is about to set
  one. Were it read, Apply's plan would show no change for a repository that has the value
  already while Plan's, from the state only, shows one, and Apply would stop (change
  `pull-request-creation-policy`, design.md). A new optional setting joins the list in
  `settingsModel.optional`, which does this. A
  repository that answers 404 fails the read. A new `repository` replaces it.
- **`github_repository`** (change `github-provider-repository`): `name`, `visibility`
  (`public` or `private`), `template` (optional), `id` the name. Create `POST`s
  `/orgs/<owner>/repos` with `auto_init` (a README, so a default branch), or with `template`
  `POST`s `/repos/<owner>/<template>/generate`; a 404 there names the template (GitHub answers
  404 for one that isn't a template too), and a name already taken says to import it. Read `GET`s
  the repository by its id; Update sends one `PATCH` holding only the changed `name` (a rename in
  place, so the id follows) and `visibility`, and none when only `template` changed (it matters
  only at creation; OpenTofu plans every configured value, so the change is recorded, not
  written). Delete writes nothing, and a 404 fails the read and keeps the state: a repository is
  never deleted or re-created (design.md of the change, Decision 1). Import by `<name>`. Topics
  are a setting (`github_repository_settings`).
- **Import** (change `github-provider-import`): `github_label` by `<repository>/<name>` (split at
  the first `/`; a malformed id fails before any request), `github_repository_settings` by
  `<repository>`. An import reads the object as Read does and writes nothing; a label that
  doesn't exist fails naming it and its repository (the lookup Read uses, so a hidden repository
  fails as hidden, never as gone). An import of settings GitHub doesn't show to the token fails
  naming the setting rather than record a value nobody read; settings need no import to be
  adopted, since the resource creates nothing. Stages adopt objects through `stage-import`.
- **`github_issue_type`** (change `github-issue-types`): an issue type of the `owner`
  organization: `name`, `color` (GitHub's colours, lower case), `description` (empty by
  default), `enabled` (on by default), `id` the type's node ID, so a rename outside Tackler is
  still the same type. Read lists `GET /orgs/{owner}/issue-types` and finds the type by node ID
  (gone from the list: gone); Create `POST`s it with exactly the configured fields. GitHub's
  REST update is a `PUT` of the whole type, which `object-writes` forbids, so Update sends one
  GraphQL `updateIssueType` (`POST /graphql` under `GITHUB_API_URL`) holding only the changed
  fields (colours in capitals, GraphQL's `IssueTypeColor`); GraphQL's errors in a 200 answer
  fail it with GitHub's message, a `FORBIDDEN` one said to be a refused permission. Delete
  writes nothing: issues may have the type. Import by the type's name (compared without case).
- **`github_issue_field`** (change `github-issue-field`): one single-select issue field of the
  `owner` organization: `name`, `description` (empty by default), `options` (as those of
  `github_project_field`, colours in lower case), `visibility` (read-only, always planned as `all`,
  so a field only members see shows in a plan and is set back), `id` GitHub's number of the field.
  Every request is REST, since GraphQL's `updateIssueField` takes options without an ID and issues
  would lose their values; go-github has no calls for issue fields, so the requests go through
  `NewRequest` and `Do`, as `github_project_view`'s. Three requests: `GET /orgs/{owner}/issue-fields`
  (Read, and the lookup Create and Update make; options are ordered by `priority`, their place from 1,
  not by the answer's order), `POST` of the same path (a missing field, in one write with `visibility:
  all`), and `PATCH /orgs/{owner}/issue-fields/{id}`, which holds only what differs from the live field
  and is not sent when nothing does. A single-select field of the name is taken over; one of another
  data type fails, naming it. `options` in a `PATCH` replaces the list, so each option that stays is
  sent with its `id`: the live one of the same name (ignoring case), or the one the state holds at the
  place of a renamed one; a live option neither the configuration nor the state holds fails the apply
  before any write. ModifyPlan, from the state alone, fails a change that both lacks and adds option
  names unless each new name stands at the place of a missing one and the reverse. Delete writes
  nothing: the field stays with its options and the issues' values, and only the state forgets it.
  No import and no other data type. The fake GitHub API serves the three requests (`issuefields.go`),
  checks colours, rejects a name taken and a changed data type with 422, keeps issues' values by
  option, so a rename keeps them and an option left out clears them, and makes a field members-only
  unless `visibility: all` is sent.
- **`github_project`** (change `github-project`): the `title` and `short_description` (empty
  by default) of an existing GitHub Project of the `owner` organization, named by `number` (a
  new number replaces the resource), `id` its node ID. Read `GET`s
  `/orgs/{owner}/projectsV2/{number}`; a project that answers 404 fails the read, since the
  resource never creates one. GitHub's REST API has no call that changes a project, so Create
  and Update send one GraphQL `updateProjectV2` holding only the fields that differ (none: no
  write); Create first reads the project, so a missing one fails naming it. Delete writes
  nothing: the project keeps its items, views and history. Import by number; an id that isn't
  one fails before any request.
- **`github_project_status_options`** (change `project-status-options`): the `options` (in order,
  each a `name`, a `color` in lower case and a `description`, empty by default) of the Status
  field of the `owner`'s existing project `project` (its number; a new one replaces the
  resource), `id` that number too. Read lists `GET /orgs/{owner}/projectsV2/{number}/fields`
  and takes the single-select field `Status`; a project or field that isn't there fails. GitHub
  has no call for one option: Create and Update read the field and send one GraphQL
  `updateProjectV2Field` with the whole list, each option that stays with the ID GitHub has for it
  (matched by name without case, or by its place in the list when the plan renames it), since an
  option sent without its ID is a new one and the items that had it lose their Status. A live
  option in neither the configuration nor the state fails the apply before the write. Delete
  writes nothing. Import by the project's number.
- **`github_project_field`** (change `project-field`): one single-select field of the `owner`'s
  existing project `project` (its number; a new one replaces the resource): `name` and `options`
  (as those of `github_project_status_options`), `id` the field's node ID. Create reads the
  project and its fields: a missing field is made by one GraphQL `createProjectV2Field` (`projectId`,
  `dataType: SINGLE_SELECT`, `name`, and `singleSelectOptions` each with `name`, `color` in
  capitals and `description`); a single-select field of that name is taken over by one
  `updateProjectV2Field`; one of another type fails. Update sends `updateProjectV2Field` with the
  `name` and the whole list of options, built by the same code as the Status options, so each
  option that stays keeps its ID and one the plan didn't show fails before the write. Read finds
  the field by its node ID (gone: made again; a project that can't be seen fails). Delete writes
  nothing, since deleting the field would clear its value on every item: the field stays and only
  the state forgets it. No import. The fake GitHub API makes fields with `createProjectV2Field`.
- **`github_project_view`** (change `project-views`): one view of the `owner`'s existing project
  `project`: `name`, `layout`, `filter` (empty by default), `group_by` and `vertical_group_by` (a
  board's columns; required for a board, refused for another layout), the last two by a field's
  name; `id` is `<project number>/<view number>`, as in its address on GitHub. Create reads the
  project's views (one of the same name fails it, with its import id), finds the fields' IDs in
  `GET /orgs/{owner}/projectsV2/{number}/fields` and `POST`s
  `/orgs/{owner}/projectsV2/{number}/views`, GitHub's only call that takes a grouping. Read is
  one GraphQL query of the project's views and fields, the view found by its number (not there:
  gone; a project that can't be seen fails). Update reads the views for the node ID GraphQL takes
  (a view gone since the plan fails it) and sends `updateProjectV2View` with the changed `name`
  or `filter` only; anything else replaces the view. Delete sends `deleteProjectV2View`, or
  nothing when the view is gone. GraphQL names the issue `Type` field nowhere, so a view grouped
  by it shows no grouping: when GitHub shows none and GraphQL doesn't name the recorded field
  among the project's either, the recorded one stays. Import by `<project number>/<view number>`;
  a view grouped by `Type` is replaced once after it.
  `visible_fields` (change `views-choose-their-columns`, optional) lists by name the fields the
  view shows, in their order: not empty, no name twice, not for a `roadmap` (the plan fails,
  before any request). Create sends the fields' number IDs as `visible_fields` of the same
  `POST`; Update sends `updateProjectV2View` with `configuration: { visibleFieldIds }`, the
  fields' node IDs, from the same `GET` of the project's fields, and nothing else when only the
  list changed, so the view stays in place. A name the project lacks fails before the write and
  names the project's fields. Read asks for `configuration { visibleFields }` and, as for the
  grouping, a recorded field that GraphQL doesn't name among the project's (the issue `Type`)
  keeps its place as long as the named ones are as recorded; otherwise the state takes what
  GitHub names. Without `visible_fields` nothing is set or compared: the attribute is computed
  too, so a list taken out of the configuration stays in the state and the view keeps its
  fields, and a view never given a list has none in the state.
- **`github_project_repository`** (change `project-repositories`): one of the `owner`'s
  repositories, `repository`, linked to its existing project `project`, so the project shows in
  the repository's Projects tab; it puts no issue on the project. `id` is the repository's node
  ID, by which the link is found. Read is a GraphQL query of the project's linked repositories,
  100 at a time; a link not there is gone only if `GET /repos/{owner}/{repo}` finds the
  repository, and otherwise the read fails. Create sends `linkProjectV2ToRepository`, or nothing
  when the link exists; delete sends `unlinkProjectV2FromRepository`, or nothing when it is gone;
  any change replaces the link. Import by `<project number>/<repository>`.
- **`github_repository_ruleset`** (change `repository-rulesets`): one branch ruleset of
  `repository`, by `id` `<repository>/<ruleset ID>`, also its import id: `name`, `enforcement`
  (`active` by default), `include` and `exclude`, `rules` (`deletion` and `update`; the
  organization's ruleset covers the rest), `required_checks`, each check's name with its App's
  ID, and `merge_queue`, whose seven settings are all required, as GitHub's API has it. Read
  `GET`s it by its ID; a rule Tackler can't write is read into `rules` by its type, so a
  plan shows its removal; gone only if the repository answers. Update is one `PUT` of the ruleset
  without its bypass list and target, which GitHub then keeps; GitHub shows the bypass list only
  to a token that may change the ruleset, so Plan can't compare it. `require_up_to_date`
  (change `require-ci-on-main`) makes the checks count only on a branch that holds the latest
  `main`; left out, it is written off, and one turned on by hand shows in a plan. So does a
  merge queue (change `ruleset-merge-queue`), which only a repository's own ruleset can hold.
  Create is a `POST` with no bypass list, delete a `DELETE`
  (nothing to do when it is gone).
- **`github_repository_environment`** (change `repository-environments`): one environment of
  `repository`, by `id` `<repository>/<environment>`, also its import id: `reviewers` (people's
  logins; none by default), `prevent_self_review` and `admins_can_bypass` (both off by default)
  and `branches` (left out: every branch). Read `GET`s the environment and its deployment branch
  policies, and fails, naming the setting and writing nothing, on one it can't hold (a wait
  timer, a team as reviewer, a tag, protected branches only, another type of rule); gone only
  if the repository answers. Create and update are one `PUT` of the environment holding the
  reviewers and both switches (GitHub's one call for them, so they change together), then the
  branches one at a time, `POST` before `DELETE`, so it is never open to a branch neither the
  old nor the new list names; reviewers are looked up (`GET /users/{login}`) before anything is
  written, and the environment is read again to check that GitHub took each setting. Create
  refuses an environment that exists and says to import it; if a branch is refused after the
  environment is made, the message says which of the configured branches it is open to (or
  that it is open to none), and to delete it on GitHub before the next try. Reading an
  environment fails, naming it, its repository and `admins_can_bypass`, when GitHub's answer
  leaves `can_admins_bypass` out. **Delete writes nothing**: an environment is never deleted, since it
  holds secrets and variables outside Tackler; taken out of the configuration it only leaves
  the state. Secrets and variables of an environment stay outside Tackler.
- **Tests:** `tests/behaviour/github-provider/` builds the provider once per run into an unpacked
  mirror and runs real `tofu` with a CLI configuration that installs only it from there, closed
  proxies and no credential, against the fake GitHub API's labels, issues, repositories, their settings
  issue types and projects (with a GraphQL endpoint for the queries of a project's views and
  linked repositories and the mutations `updateIssueType`, `updateProjectV2`,
  `createProjectV2Field`, `updateProjectV2Field`, `updateProjectV2View`, `deleteProjectV2View`,
  `linkProjectV2ToRepository` and `unlinkProjectV2FromRepository` only) and issue fields. After every test,
  the fake must have got no `PUT` but of one ruleset, one repository's topics or one environment, and no write
  naming more than one label or holding a list, but the `options` of the `POST` and `PATCH` of an
  issue field.

## Object writes (spec: `object-writes`)

Tackler changes live objects one grant or item at a time; it never replaces a whole access
policy or a whole object, since that drops whatever someone or something else added since it
was read. A real need for a whole-object write is a change of its own that amends the spec. Allowed
are an organization policy, one rule per object, which has no call for a part of it, and the
options of a GitHub Project's single-select field, its Status field among them, and of an organization's
single-select issue field, which have no call for one option (each that stays is
named by its ID). To the GitHub API only three `PUT`s are allowed, for which GitHub has no call for a
part: one ruleset by its ID, one repository's topics, whose whole list the configuration holds,
and one environment by its name (its branches are added and removed one at a time).
Four checks hold the rule:

- **Text check of the programs** (`tests/behaviour/object-writes/`): reads every `.go` file under
  `cmd/` and `internal/` (not `_test.go`, not `internal/testsupport/`, which name the refused
  calls on purpose), `.github/workflows/*.yaml`, `.github/actions/**` and `tofu/**/*.tf` (a
  `local-exec` could call `gcloud`). No file holds `set-iam-policy` or `setIamPolicy`; no Go file
  holds `http.MethodPut` or `"PUT"`, and no workflow or action `-X PUT`, `--method PUT`,
  `--method=PUT` or `--request PUT` (any case). `PUT` is banned outright, not by a list of
  whole-object endpoints: such a list silently misses an endpoint not on it. The one exception
  is the sign-in image's push (`internal/signinimage/push.go`): exactly its two `PUT`s, a blob
  upload with `?digest=` and the manifest by digest, which write content-addressed objects to a
  registry and replace nothing; any other `PUT` there, or a mention of the GitHub API, still
  fails. GitHub also uses `PUT` for some per-item calls (add a collaborator, set a
  secret); the first change that needs one narrows the check to allowed paths. Each check fails
  if it read no `.go` file or no workflow, and planted violations in temporary copies keep it
  from rotting into reading nothing.
- **Text check of the stages** (`tests/behaviour/stages/code_test.go`): every block of every
  `tofu/<n>-<name>/`, modules included, against the refused types of "Stage 0" (`google` and
  `google-beta` prefixes); it also requires an `_iam_member` in `0-org-setup`. A text check sees
  blocks a `count = 0` hides, which a plan wouldn't.
- **Text check of Gandi writes** (`tests/behaviour/object-writes/`): no Gandi resource in
  `tofu/**/*.tf` (stage 2's DNS module is dropped; DNS comes back in Cloud DNS, tackler#101).
- **The stand-in `gcloud`** (`internal/testsupport/fakecli`): a `gcloud` call with
  `set-iam-policy` is refused before any scripted answer (exit `RefusedExit`, 98,
  `Call.Refused`, stderr naming `object-writes`), so a verb built at run time fails in every
  suite. The fake GitHub API serves no `PUT` route but a repository's topics, and the provider's tests
  fail on any `PUT` it gets but that, one ruleset's and one environment's.

Per-item `gcloud` commands (`add-`/`remove-iam-policy-binding`) read the policy and write it back
with its etag: they change one binding and fail on a concurrent change rather than dropping it.

## Sign-in service (spec: `web-sign-in`)

A small web service where only the approver signs in with GitHub and sees the organization's
installed Apps (tackler#106). `cmd/signin` is the binary (listens on `PORT`, runs the sweep each
minute, stops on SIGTERM), `internal/signin` the logic: `signin.New(Config)` is an
`http.Handler` with `Sweep` and `Stop`, given every upstream's base URL, the environment, the
log, a random source, a clock, the time a call may take (10 seconds) and the time `Stop` may
take (4 seconds: Cloud Run leaves 10 after SIGTERM, 5 of which go to requests under way). The
App and its secret come from change `signin-app-secret`; its deploy is described under
"Deploy" below.

- **Settings:** `APPROVER_GITHUB_ID`, `GITHUB_ORG`, `SERVICE_URL` (the one `redirect_uri` is
  `<SERVICE_URL>/callback`), `SIGNIN_SECRET` (`projects/<p>/secrets/<name>`) and
  `SIGNIN_MANIFEST` (the JSON of the sign-in App's manifest, `config/github/apps/signin.json`)
  and `APP_MANIFESTS` (a JSON array of every other `config/github/apps/*.json`);
  one missing stops it before it listens, naming it, and so does a manifest that isn't a JSON
  object or whose `callback_urls` isn't exactly `[<SERVICE_URL>/callback]`, or an
  `APP_MANIFESTS` that isn't an array of Apps named once each (letters, digits, hyphens), none
  of them the sign-in App.
- **Setup page (`/setup?app=<name>`, no sign-in):** every App, the sign-in App included, is
  created from the service's own origin, not loom's shared-origin bootstrap page (review finding
  M1): `/setup?app=<name>` offers that App's manifest (an unknown name is 404, no cookie). Plain
  `/setup` redirects to `/`, signed in or not (change `setup-starts-at-sign-in`): a failed
  sign-in ("isn't set up") is what says the sign-in App is missing, and its page links to
  `/setup?app=<the sign-in App>`. The App a setup is for is sealed in the setup cookie
  next to its state (none for the sign-in App), so the return names it whatever its address
  says. The page shows the manifest, with `redirect_url` set to `<SERVICE_URL>/setup`, and a Create form that posts it
  (field `manifest`) to `https://github.com/organizations/<GITHUB_ORG>/settings/apps/new?state=…`;
  the state is sealed like the sign-in's, in `__Host-setup` (`SameSite=Lax`, an hour). The
  cookie's name is the seal's additional data, so neither cookie opens as the other. GitHub's
  return `GET /setup?code=…&state=…` with that state shows `<App name>:<code>` as text to copy, the steps and a
  link to `Setup · Import an App key`; the service never redeems or logs the code. Only
  `/setup`'s policy has `form-action https://github.com` (GitHub's web address) instead of
  `'self'`. The "isn't set up" page of `/signin` links to it.
- **Sign-in:** GitHub's web flow for a user access token, on the server: random `state` and PKCE
  S256, sealed with the start time in the `__Host-` pre-sign-in cookie (AES-256-GCM under a key
  made from the random source at start; `SameSite=Lax`, so it comes back from github.com; 10
  minutes). Nothing is kept before the callback, so no number of sign-ins started blocks the
  approver's; a restart cancels those under way. A state is used once: the SHA-256 of each used
  state is kept until it would have expired, and the sweep forgets it. After the exchange
  `GET /user`; anyone but the approver, a failed lookup, a session ID that can't be made, or a
  callback once `Stop` was called has the token revoked at once. A refresh token is dropped.
- **Same-site end of the callback:** the callback answers 200 with a page that refreshes to `/`
  (no script, no 302), so the next hop is same-site and carries the `SameSite=Strict` session
  cookie.
- **Sessions in memory, one instance:** the token stays in the process under a random session
  ID (the cookie holds only that ID) with the client ID it was got under. A session ends after
  an idle hour, after 8 hours, on sign-out (`POST`, refused with 403 when `Sec-Fetch-Site` isn't
  `same-origin` or `Origin` isn't `SERVICE_URL`) and on stop, and its token is revoked. A
  revocation that fails (also for want of the secret, or when the secret now names another App)
  is logged with the reason and tried again at each sweep and at stop until the token's 8 hours
  are over; a sign-out whose revocation failed says so. Stop gives up after 4 seconds. Nothing is
  written to disk, so a restart ends every session and Cloud Run must run one instance.
- **Server and calls:** `Service.Server(addr)` is the `http.Server` (headers 10 s, request 15 s,
  write 60 s, idle 120 s, headers 16 KiB). Outgoing calls follow no redirect (a 3xx fails the
  call) and read at most 1 MiB of an answer; the installed Apps are read under the request's
  context, at most 5 pages. From a complete list the page also shows a row per Tackler App (the
  sign-in App, then `APP_MANIFESTS`'s), one column per check: Created, Key imported, Installed,
  Permissions, each `✓`, `✗`, `⚠` (works, needs attention), `–` (not checked yet: the App isn't created
  or installed), `n/a` (doesn't apply: the sign-in App's key) or `?` with the upstream message,
  explained by a legend under the table (change `app-status-na`); the next step is the first failed
  check's links, and a row is ready when no cell is `✗` or `?` (change `app-status-checks`).
  Installed is `⚠` for an App of `APP_MANIFESTS` on selected repositories only (it needs all;
  the sign-in App any), which doesn't stop the row being ready (change `app-installed-warning`). An
  App not installed is looked up on GitHub with the
  user token (`GET /apps/<name>`, the same for every App; change `app-setup-from-github`):
  known, Created `✓`, Installed `✗` with its install page; 404, Created `✗` with its setup page
  (`/setup?app=<name>`); any other answer, GitHub's message with both. (GitHub
  may answer 404 for a private App to a user token; then an existing App is offered Create, and
  GitHub refuses a second App of that name.) Otherwise: a module App on selected repositories only, or permissions other than its
  manifest's `default_permissions` with `metadata: read` aside (both link to the installation's
  settings, `https://github.com/organizations/<org>/settings/installations/<id>`), else ready.
  A row that isn't ready, but the sign-in App's, names the modules Plan leaves out for it
  ("Plan leaves out: …"), by Plan's own rule, `appmodules.BlockedBy(<role>)` (the role from its
  `APP_KEYS` label `app-<role>`): every module for the read-only App, else its own module
  (change `app-blocked-modules`).
  Before those, for every App GitHub knows but the sign-in App (signing in shows its secret is
  imported), the key (change `app-key-readiness`): with the metadata server's token, got once per
  page, Cloud KMS lists `KEYRING`'s keys filtered by `labels.tackler-role=<APP_KEYS value>` (one,
  else the count is the row's problem) and that key's `ENABLED` versions (`pageSize=1`); none is
  Key imported `✗`, linking `APP_IMPORT_URL` and the App's advanced settings (to delete and
  create it again once the code has expired); a failed answer is shown with the import link.
  `APP_KEYS` must name exactly `APP_MANIFESTS`'s Apps. When that list is complete and lacks the sign-in App, the page
  links to its install page (`https://github.com/apps/<name>/installations/new`); `/setup`
  shows the same link after the code. Links only: the service writes nothing to GitHub.
- **The secret is read per use:** the App's client ID and secret come from Secret Manager
  (`versions/latest:access`, with a metadata-server token) at each `/signin`, callback and
  revocation, and are kept for no longer than the request. A new version applies at once; no
  version yet means "not set up", and GitHub isn't called.
- **Look:** one stylesheet, `/style.css`, embedded in the binary and served by the service
  (the policy's `style-src 'self'`; no third-party asset); every page links it, has a heading
  and a viewport for phones; the Create page shows the App's name, description, permissions and
  callback, with the full manifest folded in `<details>` (change `pages-look`).
- **Log and pages:** plain lines on standard error: one per callback with the user ID when known
  and the result (signed in, refused, state refused, failed with the upstream reason); upstream
  text is quoted (`%q`), so it can't start a line; never a code, state, verifier, token, secret
  or session ID. A page for a visitor without a session holds no upstream text, only a reference
  (the time and a count) that the log line holds too; the signed-in page shows GitHub's message.
- **Tests:** `tests/behaviour/signin/` serves the handler with `httptest` against the fake GitHub
  API's web flow (`githubapi`: `SetSignIn` with the web flow on its own address, installations,
  user-token revocation, `HangPath`, `RedirectPath`, `StopFailingPath`), the fake
  metadata server (`internal/testsupport/metadataserver`) and the fake Secret Manager
  (`internal/testsupport/secretmanager`, the same fake `app-import`'s tests use: `SetLatest`,
  `RemoveVersions`, `StopFailing`; its latest-version access takes any token, which the tests read back)
  and the fake Cloud KMS (`internal/testsupport/cloudkms`: `SetKey` with a label and versions'
  states, the two filtered lists, `Fail`).

### Deploy (specs: `signin-image`, `signin-service`)

- **Stage 0 makes the place:** APIs `run` and `artifactregistry` in the seed project, the Docker
  repository `tackler` and the account `tackler-web` at stage 0's location. Grants: `tackler-web`
  reads the secret `github-app-signin` and holds `tacklerKeyLister` on the key ring (keys and
  versions' states listed; no key material, no use of a key), nothing else; FAST's
  `iac-github-rw`, which stage 2 runs as, writes to the repository
  (`artifactregistry.writer`), acts as `tackler-web` and holds stage 0's custom role
  `tacklerRunDeployer` on the seed project, limited by an IAM condition to the service
  `tackler` and the objects under it (the service made, read, changed, deleted and its invoker
  setting; its revisions, configurations and routes read), and stage 0's `tacklerRunLister` on
  it without a condition (services and locations listed, operations read); no jobs, worker
  pools or domain mappings; `iac-org-rw` has `artifactregistry.admin`. Nothing
  new for the read-only identities or the `plan` environment. Stage 0, because Apply pushes
  before the stage that deploys is applied, and stage 0 is always applied first.
- **Stage 2 runs it:** `google_cloud_run_v2_service.tackler` in the seed project
  (`tofu/2-github/signin.tf`), from `<location>-docker.pkg.dev/<seed>/tackler/signin@<signin_image>`,
  as `tackler-web`, at most one instance (the service's and the template's limit), with
  switched off since 2026-12-29, as nobody uses it: Google's login check is on
  (`invoker_iam_disabled = false`), nobody is granted a way in, and calls from the internet are
  refused (ingress `INGRESS_TRAFFIC_INTERNAL_ONLY`). It is given the settings `APPROVER_GITHUB_ID`, `GITHUB_ORG`, `SERVICE_URL`
  (`https://tackler-<seed project number>.<location>.run.app`, Cloud Run's deterministic
  address), `SIGNIN_SECRET` (the secret's name, never its value) and `SIGNIN_MANIFEST` (the
  JSON of `config/github/apps/signin.json`, for the `/setup` page), `APP_MANIFESTS` (the
  other manifests, `fileset` over `config/github/apps/*.json` in file-name order), CPU kept between requests
  (`cpu_idle = false`, so the minute sweep runs), and deletion protection on. Its plan fails
  when the manifest's callback isn't `SERVICE_URL` + `/callback`. Stage 2 names stage 0's objects from fixed names and its inputs `seed_project`,
  `seed_project_number`, `location`; nothing is handed on for them.
- **The image is built, not pulled:** `go run ./cmd/build-signin-image` (logic in
  `internal/signinimage`), a step of Plan and of Apply after install-toolchain and before the
  Google sign-in. It builds `cmd/signin` for linux/amd64 (`-trimpath`, no VCS stamp, and a fixed
  Go environment: no `GOENV` file, `GOFLAGS`, `GOEXPERIMENT` or cgo, `GOFIPS140=off`,
  `GOAMD64=v1`, `GOTOOLCHAIN=local`; of the caller's only `PATH`, `HOME`, caches and module
  settings), puts it in one gzip tar layer with fixed times, owners and modes on top of the base
  image pinned by digest in `internal/signinimage/base-image` (user set to `65532`, distroless's
  `nonroot`, whatever the base names; distroless
  `static-debian12`, read anonymously over the registry API and checked part by part against
  its digest), and leaves an OCI image layout under `RUNNER_TEMP`. It appends `SIGNIN_IMAGE` (the
  manifest's digest) and `SIGNIN_IMAGE_LAYOUT` to `GITHUB_ENV`. The same commit gives the same
  digest; the build writes to no registry. Of `internal/` the program uses only `signin`,
  `ghanswer` and `appmodules` (stage 2's module table, shared with `internal/stage`), so a change
  to Plan or Apply keeps the digest and stage 2 has nothing to deploy.
- **The digest is a setting:** stage 2 declares `signin_image`, from `SIGNIN_IMAGE` (see "The
  settings a stage declares"), so the sealed plan names the exact image. Apply's own build
  must give the same digest, or its new plan differs and Apply is refused: reproducibility is
  checked, not trusted.
- **Apply pushes it** (see "Apply", "The image push"), with stage 2's read-write access, only
  after the plans agree. Apply stops before the push when the plan creates or updates a Cloud
  Run resource of another type than `google_cloud_run_v2_service`, or a service whose image is
  known only after apply; the stage check refuses declaring another Cloud Run type. Old images stay in the repository (content-addressed, harmless); no
  cleanup policy yet.

## State maintenance and ci's tracks (spec: `state-maintenance`)

Bringing an object into a stage's state, moving an address and forgetting an object are
committed code: OpenTofu's `import`, `moved` and `removed` blocks, in `maintenance.tf` files.

- **Where:** a `maintenance.tf` in a stage directory (`tofu/<n>-<name>/`) or a module directory
  under it (`modules/…`), never in a stage's `tests/` or elsewhere, and no such block in any
  other file. A `maintenance.tf` holds only those blocks, comments and blank lines. `import`
  only in the stage's own `maintenance.tf` (OpenTofu refuses it in a module), each, for an
  object not yet in the state, with its description in `tofu/<n>-<name>/imports/` (see
  "Import"). `Check` also reads every description (`importdesc.ReadAll`): a file under an
  `imports/` directory that isn't a description in its place and form, a description without
  its block, or a block without its description is a problem.
- **What each says:** a comment directly above the block whose first line is
  `# YYYY-MM-DD: <why>` (a real date, a reason; more comment lines may follow); a `removed`
  block always `lifecycle { destroy = false }`: Tackler forgets, never destroys, through it.
  OpenTofu (1.13.11) can't forget one instance of a `for_each` this way (`from` takes no key).
- **The check:** `internal/citrack`'s `Check(root)` reads `tofu/**/*.tf` as text (standard
  library only, so no HCL parser): top-level blocks found with comments, strings and heredocs
  taken out and braces counted; it returns each problem as `<file>:<line>: <why>`. The stage
  text check (`tests/behaviour/stages/maintenance_test.go`) runs it on the repository, so every
  normal ci run checks the rules; the maintenance track runs it on the checkout.
- **ci's two tracks:** job `ci` always runs, for every pull request and every push to `main`
  (which also saves the Go cache every pull request starts from), and fails when it finds no
  tests. After checkout (the whole
  history, `fetch-depth: 0`) and the toolchain, the step `track` runs `go run ./cmd/ci-track`
  with `BASE_SHA` and `HEAD_SHA` from the pull request's event in its `env:`. For anything but
  `pull_request` it lists the changed files with `git diff --raw -z --find-renames
  <base>...<head>` (from the merge base, so the base branch's later changes don't count; NUL-
  separated, so no name is quoted): at least one changed file and all of them `maintenance.tf`
  under `tofu/` or descriptions in a stage's `imports/` → the maintenance track; anything else →
  normal. On the maintenance track it
  refuses a deleted or renamed file and a changed mode, reads the patch
  (`git diff --find-renames --unified=0`) for the listed files only and stops on a file header
  it can't read (a name git quotes); it refuses a removed or changed line, a run of added lines
  that starts or ends inside a block of the head's file, and a run that isn't whole
  `import`/`moved`/`removed` blocks with their comments, and a description that isn't a new
  file; runs `Check` on the checkout; has OpenTofu read each `maintenance.tf` under
  `tofu/` (`tofu fmt -write=false -list=false`, which fails on a syntax error, not on
  formatting); and writes the added blocks (file and line, kind, address(es), dated comment)
  and descriptions (path, `to` and `id`, never an attribute) to the run page. Any problem, or git or OpenTofu failing, is an `::error::` line with the
  program's own standard error, and no track is handed on: the job fails. The OpenSpec
  validation, the unit tests, the behaviour tests and actionlint have
  `if: steps.track.outputs.track != 'maintenance'`.
- **Not yet:** a pull request that only removes applied blocks fails the maintenance track
  (cleanup deferred); blocks and descriptions are removed in a normal pull request.

## Tests

- Unit tests next to the code, on exported names only (`package x_test`).
- Behaviour tests in `tests/behaviour/<command>/` call the command's entry point in-process
  (`internal/testsupport/inproc`: a fresh working directory, the test's environment only,
  temporary `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY`), with the in-process fake `gcloud` and
  `tofu` as its `run.Runner` (`fakecli.InProcess(t).Runner()`). The fake records every call with its directory and environment and fails on any call a test didn't
  script (`fakecli.Rule.Dir` matches a call's working directory, e.g. `tofu/2-project-factory`). Each test
  names the spec scenario it covers in a `// Scenario: <name>` comment. Behaviour tests check
  outcomes (which stages were planned, with whose access, what is reported); the exact calls
  and environments are pinned by unit tests in `internal/stage`.
- `plan-id check-run`'s behaviour tests give it a fake GitHub API
  (`internal/testsupport/githubapi`, a local HTTP server that serves the runs a test sets and
  records every request). Tests make "a sealed plan" by calling `stage plan-run` with the fakes
  and copying its `sealed-plan/` into the next run's directory with
  `inproc.Invocation.Prepare`; they read plan IDs from the run page and never compute a hash.
- `stage apply`'s behaviour tests make the stage directory as `plan-id open` leaves it, and the
  approved and new plans as `tofu show -json` documents (`internal/testsupport/tofuplan`);
  `require-operator`'s use the fake GitHub API's roles (`githubapi.SetRole`); `sweep-branches`' (`tests/behaviour/sweep-branches/`) its
  branches and pull requests (`SetBranch`, `SetPull`; listed a page at a time, a branch deleted
  with 204, or 422 for one it doesn't have). Stage 2's use its
  GitHub Apps (`githubapi.SetApp`: a login is accepted only with the App's client ID and the
  signature the fake KMS writes for the App's key; `RefuseToken`, `FailRevoke`, `Tokens()` with
  each token's App, permissions, signing key and revocations), and the fake `gcloud` writes
  each signature to the file its argument names (`fakecli.Answer.ArgFiles`).
- `gcp-bootstrap`'s behaviour tests (`tests/behaviour/gcp-bootstrap/`) run in a fixture
  clone (stage 0, `config/`, an `action.yaml` pinning a stand-in release) with a temporary
  `HOME`; the release is a stand-in (`fakecli.TofuArchive`: a `.tar.gz` holding
  `fakecli.StandInTofu`), served by an `httptest` server that `TACKLER_TOFU_RELEASES` names,
  and the runner answers the `tofu` the program extracts from it as the fake `tofu` (matched by
  base name; the fixture's runner also notes any other `tofu` it is asked to run). A gcloud
  read the fixture must answer differently by moment (stage 0's state after the move, another
  stage's state) is sent by the fixture's runner to a directory a `Rule.Dir` matches; a stopped
  run is a run with a failing answer, then another with the same `HOME`. Command forms, call order, `TF_ENCRYPTION` texts, the comparison
  and the endings are unit tests in `internal/bootstrap`.
- `app-import`'s behaviour tests use the fake GitHub API's manifest conversions
  (`githubapi.SetConversion`) and a fake Secret Manager API
  (`internal/testsupport/secretmanager`: the permission test and `addVersion` for the secrets
  a test sets, `Versions`, `Fail`, `RefuseAdd`), whose address `SECRETMANAGER_API_URL` names.
- Workflow tests in `tests/behaviour/workflows/` read the workflow files as text.
- `build-provider`'s behaviour tests (`tests/behaviour/build-provider/`) run the built command
  with real Go, then real `tofu init` of a copy of stage 2 with only the settings it handed on
  and closed proxies; and build twice from one copy of the checkout, an untracked file added
  between, expecting identical bytes.
- Stage tests in `tests/behaviour/stages/` run each scenario's `.tftest.hcl`
  (`tests/behaviour/stages/<stage>/`) with `tofu test` and `mock_provider "google"` on a
  temporary copy of `tofu/<stage>/` and `config/`, after one `tofu init -backend=false` per run
  (the provider from the registry, through a shared plugin cache), with no `GOOGLE_*`,
  `CLOUDSDK_*`, `TF_VAR_*` or token variable, a test `TF_ENCRYPTION` and every proxy pointed at a
  closed port; nothing calls Google Cloud. Each file gives the attributes grants refer to
  stand-in values in the provider's form for the test inputs (`override_resource`), since the
  mock provider would make them random. In stage 0, every file that plans the audit sink gives
  its `writer_identity` a stand-in (the provider checks a grant member's form at plan, and a
  mock value fails it), and every file that plans the whole stage gives `alert_email`. A refusal scenario expects `tofu test` to fail with
  its message. They also read the stage's `.tf` files as text: no data source in stage 0 and only
  the read of `tfvars/0-org-setup.auto.tfvars.json` in stage 2-project-factory, no
  `random_` resource in stage 0 but `random_string.logs`, every grant resource
  one of the addresses the tests read, so a new grant can't escape them, and every stage's
  `backend "gcs"` under its own prefix with encryption enforced (`state_test.go`). A scenario may
  name its own `project-factory/` directory, which replaces the copy's `config/gcp/project-factory/`; a
  directory beside its `.tftest.hcl` is copied in as a helper module (`./tests/<dir>`). Stage 0
  reads its units with `fileset()`, not from an input, so "A unit taken out of the configuration"
  applies the helper module `take-lab-out/` between two runs of the stage: it rewrites the test
  copy's `config/gcp/project-factory/` (built-in `terraform_data` with a `local-exec`, never the repository's). The stage's own mechanics tests (input validations, custom roles, grants by
  reference with stand-ins no input could build, the APIs' `depends_on`) are
  `tofu/<stage>/tests/*.tftest.hcl`, run by the same harness (`own_tests_test.go`).
- Stage 2's: the harness builds Tackler's provider once per run into an unpacked mirror and
  gives stage 2's `tofu` a CLI configuration installing `tunnel49.local/*/*` from it (the
  `mock_provider "github"` takes its schema from the installed provider). A scenario may name
  its own `labels.yaml`; plans between runs are read with `tofu test -verbose`; the rename runs
  plain `tofu` on a copy with the real provider, the fake GitHub API and a local backend
  (`liveStage`), as does "planned with no network".

## The steps issue (`manual-issue`)

Spec `manual-steps-issue`, change `manual-steps-issue`. The Plan workflow's last step runs
`manual-issue` (logic in `internal/manualissue`) with the job's own `GITHUB_TOKEN`
(`issues: write`, the only step that gets it; the token never reaches the step that runs
OpenTofu). The issue describes `main`, so a run of another branch (`GITHUB_REF`) leaves it alone, and
only a Plan started by hand on `main` changes it (a merge starts none, tackler#350). It
reads `manual-steps.json`: absent, the issue is left as it is (Plan didn't reach
stage 2); `[]`, the issue is closed as completed; a list, the issue is opened or its body
replaced, a line per module (`` - `<module>`: <reason> ``) and the run's address. The issue is
the open one titled "Tackler: steps to take by hand" opened by `github-actions[bot]` (listed with
`creator=`, 100 a page), never one anyone else opened. It is labelled `tackler:manual` only when
the repository already has that label: stage 2's `labels` module creates it, and it needs the
very Apps the issue may report missing, while an issue naming a missing label would make GitHub
create it and stage 2's create then fail. A GitHub refusal stops the step with GitHub's message.


## The Weave project's built-in workflows (set by hand)

Tackler doesn't manage these (tackler#283). GitHub's API can read a project's built-in workflows
and delete one, but not switch one on or off, and it shows them only to a token that can write the
project, so Plan's read-only access can't compare them. This table is the wanted state; nothing
checks it. Change it in a pull request, then set the workflow on the project's
[Workflows page](https://github.com/orgs/tunnel49/projects/2/workflows).

| Workflow | Wanted | Why |
|---|---|---|
| Item closed | on | A closed issue shows as Done |
| Pull request merged | on | A merged pull request shows as Done |
| Auto-add sub-issues to project | on | A Story's Tasks belong on the board with it |
| Auto-close issue | on | Done on the board means the issue is closed |
| Pull request linked to issue | on | An issue with a pull request shows as being worked on |
| Item reopened | on, sets Status to Todo | A reopened issue leaves Done |
| Auto-archive items | on, filter `is:closed,merged updated:<@today-14d` | Closed issues and pull requests leave the board two weeks after their last update; archived items can be restored |
| Sync with issue status | on | An issue's status and its project Status stay the same |
| Auto-add to project | off | loom's intake adds the issues and the open pull requests |
| Item added to project | off | It would force Todo on every added item and, through the sync, on the issue |
| Code changes requested | off | loom's intake sets a pull request's Status from its draft state alone; an issue's comes from the issue |
| Code review approved | off | As Code changes requested |

## Branch sweep (`sweep-branches`)

Spec `branch-sweep`, change `sweep-merged-branches`. The workflow Setup · Sweep merged branches
(`.github/workflows/sweep-branches.yaml`) runs `sweep-branches` (logic in
`internal/branchsweep`) after every push to `main`, once a day and by hand, with the job's own
`GITHUB_TOKEN` (`contents: write` and `pull-requests: read`, its one job only; no operator check, no other credential).
It lists every branch and every pull request (100 a page, every page), then deletes, with
`DELETE /repos/{repo}/git/refs/heads/{branch}`, each branch that a merged pull request from this
repository has as head and that still points at that pull request's head commit, unless the
branch is protected, is `main`, or is the head or base of an open pull request. GitHub keeps the
commit under the pull request, whose page offers "Restore branch". Every other branch is kept:
the run page (and its log copy, on standard output) has a row per branch, deleted (with its pull
request) or kept with the reason (protected, open pull request, closed without merging, changed
since the merge, no pull request). A refusal to list stops it before any delete; a refused
delete is named with GitHub's message, the other deletes go on, and it exits 1 at the end.
Branches of pull requests closed without merging, and branches with no pull request, are only
listed (tackler#124).

## Code owners check (`check-code-owners`)

Spec `code-owners-check`, change `check-code-owners` ([#449](https://github.com/tunnel49/tackler/issues/449)).
GitHub reads `CODEOWNERS` from the branch a pull request goes to, so a repository with a settings
branch has several copies. `check-code-owners` (logic in `internal/codeownerscheck`) reads the
repositories' names from the keys without indentation of `config/github/repos.yaml` (any other line
without indentation that isn't blank or a comment stops the run: the standard library reads no YAML),
and for each asks GitHub which protected branches the organization's ruleset `protected-branches`
(number `30116132`, held by the command; see `docs/settings-by-hand.md`) holds for, through
`GET /repos/{repo}/rules/branches/{branch}`. It matches no pattern itself. The file of a branch is the
first of `.github/CODEOWNERS`, `CODEOWNERS` and `docs/CODEOWNERS`; copies are the same when their
`sha` is. A missing or different copy, and what couldn't be read (as "not checked", with GitHub's
message), go on one issue of tackler, `Code owners: copies to check`, kept as `manual-issue` keeps
its own, without a label: opened, replaced with each run, closed when all is in order, and nothing
is written when there is nothing to say and no issue. A ruleset that can't be read, or that covers
no branch, fails the run and leaves the issue. Only a run on `main` touches the issue.

`.github/workflows/check-code-owners.yaml` runs it nightly and by hand, with `contents: read` and
`issues: write` and a concurrency group of its own that cancels nothing. The workflow was written by
hand, since the factory's agent can't change workflow files.

Its behaviour tests (`tests/behaviour/check-code-owners/`) use what the fake GitHub API now answers:
a repository's `default_branch` (`Repository.DefaultBranch`, `main` when empty), its branches with
`?protected=true` (only those with `Protected`), the files `SetFile` gives, read at a branch's commit
or name with a `sha` made from the content (`FailFiles` refuses them for a branch), and the rules
`SetBranchRules` says hold for a branch, each with its `ruleset_id`.

## Pull request titles and descriptions (`pr-title`)

Spec `pull-request-description`, change `check-pr-descriptions`. `.github/workflows/pr-title.yaml`
calls loom's reusable workflow of the same name at `main`, so the conventions have one source
([loom's docs/conventions.md](https://github.com/tunnel49/loom/blob/main/docs/conventions.md))
and a change there applies here at once. It isn't pinned by commit like the actions that run
beside a credential: loom is the same owner's, and the job's token only reads pull requests and
issues. The check is `pr-title / pr-title`, as in every repository that calls it.
`.github/pull_request_template.md` is a copy of loom's, with a full link to the conventions; if the
check's headings change, change it too. The check isn't required for merging
([#261](https://github.com/tunnel49/tackler/issues/261)).
