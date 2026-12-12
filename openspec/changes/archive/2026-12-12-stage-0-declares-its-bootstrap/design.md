# Design

## Context

See proposal.md, Why. What exists on `spec-first` today:

- `tofu/0-bootstrap/seed.tf` already declares the identity pool `github` and provider
  `tackler`, the key ring, the three state keys and four App keys (with `tackler-role` labels),
  the state bucket (label `tackler-role=state`), the Gandi secrets, the six service accounts and
  the three custom roles. `access.tf` declares every grant, by reference to those resources.
- Missing for a first run on a new organization: the seed project's **APIs** (main's bootstrap
  program turned them on with `gcloud services enable`; a new project has KMS, IAM, STS and
  others off, so creating the ring or the pool fails), and the **`units` folder**, which stage 0
  takes as the input `units_folder` (validated as digits) although nothing on a new
  organization makes it; OpenTofu needs every input's value even for a plan limited by
  `-target`, so a first run could not even be planned.
- Plan and Apply give stage 0 only `state_keys` and `app_keys`, found on the ring by label; a
  key missing on the ring stops Plan before any stage is planned (spec `stage-plan`, "The
  stage's key is found on the key ring by its label"). Stage 0's other inputs reach Plan and
  Apply from nowhere yet (follow-up change 2).
- `cmd/gcp-bootstrap` (spec `bootstrap-program`, change `bootstrap-minimal-access` and
  `bootstrap-cleans-all-read-only`) only sets the access of the three read-only identities and
  the `plan` environment on an organization set up from main, and creates nothing.

The owner's agreed approach (story #47): stage 0 creates its own bootstrap objects, nothing is
imported, and the program has no creation logic of its own; a committed `bootstrap.targets`
names the set; the program runs `tofu plan`/`apply -target-file=bootstrap.targets` on a
temporary local backend, then `tofu init -migrate-state` into the new bucket.

## Goals / Non-Goals

**Goals:**

- Stage 0 declares everything the first run creates, so the program needs no creation logic.
- One committed list of the bootstrap set, checked by stage tests against what Plan and Apply
  need, so a later edit to stage 0 can't silently leave Plan or Apply unable to start.
- Record, for follow-up change 1, what this change found out about OpenTofu's targeting,
  backends and encryption.

**Non-Goals:**

- The program itself (download, local backend, targeted run, state migration): follow-up 1.
- Wiring stage 0's other inputs into Plan and Apply: follow-up 2.
- The organization baseline (org policies, logs project, contacts; tackler#49) and adoption of
  existing objects (tackler#48, which the owner keeps as a proposal for now).

## Decisions

### Decision 1: `bootstrap.targets` holds whole-resource addresses

`tofu/0-bootstrap/bootstrap.targets` is a plain text file, one address per line, `#` comments
allowed (OpenTofu 1.13.11 reads both with `-target-file`; checked locally). Whole resources, not
instances, so the `for_each` keys follow the stage's locals and `config/gcp/org.yaml`:

```
# Stage 0's bootstrap set: what the bootstrap program creates on its first, targeted run
# (openspec/specs/bootstrap-targets). Plan and Apply create the rest.
google_project_service.seed
google_iam_workload_identity_pool.github
google_iam_workload_identity_pool_provider.tackler
google_kms_key_ring.tackler
google_kms_crypto_key.state
google_kms_crypto_key.app
google_storage_bucket.state
google_service_account.tackler
google_project_iam_custom_role.key_lister
google_service_account_iam_member.impersonate
google_kms_key_ring_iam_member.list_keys
google_kms_key_ring_iam_member.find_keys
google_kms_crypto_key_iam_member.state
google_storage_bucket_iam_member.state
google_project_iam_member.stage
google_organization_iam_member.stage
google_billing_account_iam_member.stage
```

OpenTofu adds each target's dependencies, so `terraform_data.config` (the configuration check,
a `depends_on` of the configured grants) comes in by itself and the check still runs.

Left to the first normal Apply: the Gandi secrets and their grant, folder `units` and its
grants, `outputs/` read for `workloads-ro`, the App key grants (`app_sign`, `app_import`), the
two app-import custom roles and the app-import ring grant. Whole resources bring a few
harmless extras: `find_keys["app-import"]` (listing the ring), `workloads-rw`'s
`roles/billing.user`. Instance addresses would drop those but go stale whenever the
configuration changes; listing whole resources was preferred.

*Alternatives:* a list built at run time by the program (no committed file; the set would be
program logic, which the owner ruled out); a `bootstrap` module inside stage 0 (moves every
address, which needs `moved` blocks and churns the tests).

### Decision 2: The App keys are in the bootstrap set (owner to review)

The story lists the App keys among what normal Plan and Apply create. But Plan gives stage 0
the names of its keys by listing the ring and stops when a key labelled
`tackler-role=app-<role>` is missing, and stage 0's `app_keys` input names all four; with no
App key, the first Plan after the bootstrap would stop. So the four App keys are created empty
by the first run (import-only, no version: nothing signs with them until `app-import` adds a
version). Their grants stay out of the set.

*Alternative:* let Plan go on without App keys and stage 0 take a partial `app_keys` (a change
to specs `stage-plan` and `stage-apply`, and the keys would need names from somewhere).

### Decision 3: The seed project's APIs are stage 0's

`seed.tf` gains `google_project_service.seed`, `for_each` over the nine APIs stage 0's objects
use: `iam`, `iamcredentials` (impersonation), `sts` (GitHub token exchange), `cloudkms`,
`storage`, `secretmanager`, `cloudresourcemanager` (project, organization and folder grants,
the folder), `cloudbilling` (billing account grants) and `serviceusage`, each
`<name>.googleapis.com`, with `disable_on_destroy = false` and
`disable_dependent_services = false`: an API stage 0 stops managing, or a destroyed object,
never turns an API off. Every resource in the seed project gets
`depends_on = [google_project_service.seed]`, so a targeted run turns them on first.
`serviceusage` must already be on to turn anything on; new projects have it on, and listing it
keeps it managed. Main also turned on `orgpolicy`, `logging` and `essentialcontacts`: they
belong to the organization baseline (tackler#49) and come with it.

`google_project_service` turns on one API: a per-item write (spec `object-writes`); it is not a
grant, so the stage tests' list of grant addresses doesn't change.

*Alternative:* the program turns the APIs on with `gcloud services enable` (creation logic in
the program, which the owner ruled out).

### Decision 4: Stage 0 makes folder `units`; the input goes (owner to review)

A new `organization.tf` declares `google_folder.units` (display name `units`, parent
`organizations/<org_id>`), and `google_folder_iam_member.stage` grants on
`google_folder.units.name` by reference, as other grants do since `stage-0-grants-by-reference`.
The `units_folder` input and its validation go. Folders take no labels, so `default_labels`
doesn't reach it; nothing else marks it. The folder is not in the bootstrap set: only
`tackler-resman-rw` uses it, and stage 1 waits for stage 0's first normal Apply.

The organization's folders were left to the organization baseline (#49). `units` is taken now
because without it stage 0 can't be planned on a new organization, and main's bootstrap program
made it too. The existing access-only program still finds `units` by name under the
organization, which keeps working.

*Alternatives:* keep the input and have the program create the folder (creation logic in the
program); make the input optional and skip the folder grants without it (a plan whose meaning
depends on a missing value).

### Decision 5: How the stage tests read the bootstrap set

- **Targeted scenarios:** a `run` block in a `.tftest.hcl` takes
  `plan_options { target = [ … ] }` (references, not strings; OpenTofu 1.13.11 runs it with
  `mock_provider`, checked locally). The scenario files for `bootstrap-targets` hold a marker
  where the targets go; the harness (`tests/behaviour/stages/`) reads `bootstrap.targets` from
  the copied stage, drops comments and blank lines, and writes the list in. An assertion on a
  resource outside the targeted set fails ("Condition expression could not be evaluated"), so a
  scenario that asserts what Plan or Apply need fails when the set lacks it.
- **Every entry names a declared resource:** a stale address makes `tofu plan -target-file`
  plan nothing and exit 0 (checked locally), so it can't be caught by a plan. A text check
  compares each address's `<type>.<name>` with the stage's `resource` blocks (the harness's
  existing block reader) and fails naming the address. The refusal scenario runs the check on a
  temporary copy whose file has one stale line.
- **Folder stand-in:** files that check folder grants give `google_folder.units` a stand-in
  `name` (`folders/300000000003`, the old test input's value) with `override_resource`; the old
  `units_folder` line goes from every file's `variables` block.

### Decision 6: The access-only program stays as it is, for the cut-over only

`gcp-bootstrap` today sweeps the three read-only identities and the `plan` environment down to
their minimal access and checks `tacklerKeyLister`; it creates nothing and needs an
organization set up from main. On a new organization the first targeted run creates exactly
stage 0's grants and nothing else names those members, so the sweep would find nothing to
change; it exists only to take away main's extra grants, which is a cut-over job that goes with
adopting main's objects (tackler#48, kept as a proposal for now). So:

- this change doesn't touch it;
- follow-up 1 makes the from-nothing run the program's job and keeps the sweep, unchanged, as
  a separate explicit mode for the cut-over (not run in the from-nothing flow, not folded into
  it, so a run on a new organization never reads or sweeps main-era grants). Whether the mode is
  an argument or a separate command is follow-up 1's to decide.

### Decision 7: Findings for follow-up 1 (the program runs stage 0)

Checked locally with OpenTofu 1.13.11 (the version `.github/actions/install-toolchain` pins,
with its SHA-256 from the release's `SHA256SUMS`):

- **The local phase can't be unencrypted.** Stage 0's `encryption { state { enforced = true } }`
  refuses the `unencrypted` method ("Unable to use unencrypted method since the enforced flag is
  set"), as the primary method and as a fallback, and `TF_ENCRYPTION` can't turn `enforced`
  off. Recommended instead (owner to review in follow-up 1): the program encrypts the local state
  with a one-time random passphrase (key provider `pbkdf2`, named other than `stage`), and the
  migration runs with the stage's Cloud KMS method as primary and the passphrase method as
  `fallback`; afterwards only the KMS method reads it. Checked locally with two passphrase
  methods standing in for passphrase and KMS: apply with the first, `init -migrate-state
  -force-copy` with the second plus `fallback`, then read with the second alone. The key
  provider's name is part of the state's metadata, so the names must stay the same between the
  apply and the migration. The passphrase and local state must survive a stop between apply and
  migration (a private directory in Cloud Shell's home, removed after migration), or the created
  objects would be outside any state, which only adoption (#48) could repair.
- **Local backend:** a `*_override.tf` file with `backend "local" { path = … }` replaces the
  code's `backend "gcs"` (checked locally); removing it and running `tofu init -migrate-state
  -backend-config=bucket=<bucket>` moves the state.
- **Targeting:** `-target-file` reads one address per line, with `#` comments; a target of a
  resource that doesn't exist plans nothing, silently (hence Decision 5's text check).
- **Credentials:** the operator's `gcloud auth print-access-token` as
  `GOOGLE_OAUTH_ACCESS_TOKEN`, as `stage` does for service accounts. Whether some APIs then need
  a quota project (`user_project_override`) is to check on the first real run.

## Risks / Trade-offs

- [The API list misses one an object needs] → the first real run fails at that object with
  Google's "API not enabled" message; add it in a change of its own. The list is main's minus
  the baseline's three.
- [Turning an API on takes time to reach other services] → the first run can fail right after;
  run again (the targeted apply picks up from its state). Follow-up 1's docs say so.
- [Whole-resource targets bring a few extras] → Decision 1; they grant nothing beyond what the
  first normal Apply grants anyway.
- [A change to stage 0 that a first run needs but `bootstrap.targets` misses] → the targeted
  scenarios assert what Plan and Apply need, so they fail.
- [The folder becomes a stage 0 object on an organization set up from main] → there it already
  exists; it comes in through adoption (#48), like the ring, keys and bucket. Stage 0 is still
  applied to nothing there.

## Migration Plan

None: stage 0 is applied to nothing yet, and no caller passes `units_folder`.

## Open Questions

- **App keys created by the first run (owner to review):** the story has the App keys made by
  the normal Apply, but Plan can't name keys that don't exist, so the first run makes the four
  App keys, empty (Decision 2).
- **Folder `units` moves into stage 0 now (owner to review):** it was meant to come with the
  organization baseline, but stage 0 can't be planned on a new organization without it
  (Decision 4).
- **Local state encrypted with a one-time passphrase, not unencrypted (owner to review, decided
  in follow-up 1):** stage 0 enforces encryption, so the agreed "unencrypted state and
  `unencrypted` fallback" can't work without weakening stage 0's code (Decision 7).
