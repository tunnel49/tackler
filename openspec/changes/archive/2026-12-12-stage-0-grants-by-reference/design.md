# Design

## Context

See proposal.md, Why. `tofu/0-bootstrap/` (change `stage-0-access`, archived as
`2026-12-12-stage-0-access`) builds every grant's member and object from the inputs
(`local.sa_email`, `local.sa_name`, `local.app_key_id`, `var.kms_key_ring`,
`"${var.kms_key_ring}/cryptoKeys/${...}"`, `var.state_bucket`, `projects/<seed>/secrets/<id>`,
`projects/<seed>/roles/<id>`) with `depends_on` on the object it names. Its read-only and
read-write bucket grants share one condition builder in `access.tf` that always starts with
`resource.type == "storage.googleapis.com/Bucket"`.

The stage tests (`tests/behaviour/stages/`, 32 scenario files under `0-bootstrap/`, and
`tofu/0-bootstrap/tests/*.tftest.hcl`) run `tofu test` with `mock_provider "google" {}` and
assert on planned grants by address (archived design, Decisions 1 and 6). Under
`mock_provider` a computed attribute (`.email`, `.name` of a service account, `.id` of a key or
the ring, `.name` of a custom role) gets a random string such as `serviceAccount:rZ2Ba6`, even
with `command = plan`. Checked while proposing with OpenTofu 1.13.11 and `hashicorp/google`
8.12.0: `mock_resource "<type>" { defaults = {...} }` inside `mock_provider` and a top-level
`override_resource { target = <resource>["<key>"] values = {...} }` (one instance of a
`for_each` resource) both take effect in `command = plan` runs; `mock_provider`'s `source`
argument (shared mock files) is not supported, so stand-ins are written in each test file.

The bootstrap program (`internal/bootstrap/change.go`) grants `tackler-bootstrap-ro` the bucket
with the same listing clause, and its spec (`bootstrap-program`) says it may "list object
names".

## Goals / Non-Goals

**Goals:**
- Grants by reference, with every existing stage test still checking the exact planned
  member, object, role and condition.
- Read-only bucket grants with no bucket-level clause, and a test that says so.

**Non-Goals:**
- The bootstrap program's condition, its fixture and spec `bootstrap-program`: a later change.
- Plan finding key names by label (the third entry of the owner's "Replaced" list): its own change.
- Any change to the read-write identities' access, the grant addresses (Decision 6's table of
  the archived design) or the text checks of Decision 7.

## Decisions

### 1. Which attribute each grant takes

As main's `access.tf` did, per grant resource:

| Grant | Member from | Object from |
|---|---|---|
| `impersonate` | environment principal (unchanged) | `google_service_account.tackler[k].name` |
| `state` (key) | `google_service_account.tackler[k].email` | `google_kms_crypto_key.state[<stage>].id` |
| `app_sign`, `app_import` (key) | environment principal | `google_kms_crypto_key.app[role].id` |
| `find_keys`, `app_import` (ring) | environment principal | `google_kms_key_ring.tackler.id` |
| `app_import` roles | | `google_project_iam_custom_role.import_jobs.name`, `.key_importer.name` |
| `gandi` | environment principal | `google_secret_manager_secret.gandi[id].secret_id` with `project` (main's form) |
| bucket `state`, `outputs` | `google_service_account.tackler[k].email` | `google_storage_bucket.state.name` |
| `project`/`organization`/`folder`/`billing_account` `.stage` | `google_service_account.tackler[identity].email` | inputs (the objects are not in stage 0) |

The `depends_on` that only kept order go: a reference orders by itself. The config-driven
grants keep `depends_on = [terraform_data.config]`: it is the gate of the configuration check
(archived design, Decision 8), so a refused entry such as `audit-rw` fails on the precondition's
message and the grant, which would index `google_service_account.tackler` with an unknown key,
is never evaluated. Main built these four grants' members from a local; using the account's
`.email` here as well follows the owner's rule "the resources they name" (a refinement of
main, not main's exact code). The bucket conditions keep the bucket name from
`var.state_bucket` (a condition is text, not a reference to the bucket); `local.sa_email`,
`local.sa_name` and `local.app_key_id` go once nothing uses them.

**(decided, owner to review)** The identity pool's principals (`principalSet://…/<pool>/…`)
keep being built from the input `seed_project_number`, not from
`google_iam_workload_identity_pool.github.name`: they are members, not the object a grant
names; main built them from the project number too (via a data source, now an input); and spec
`stage-code`'s scenario "The seed project's number comes from an input" stays as it is.
Alternative: reference the pool's `.name` and drop the input `seed_project_number`, which would
modify that scenario.

### 2. Stand-in values in the stage tests

Each `.tftest.hcl` that reads a planned grant (in `tests/behaviour/stages/0-bootstrap/` and
`tofu/0-bootstrap/tests/`) gets, next to its `variables {}` block, stand-ins in exactly the form
the provider returns for the test inputs, so the existing assertions keep their expected
values unchanged:

- `override_resource` per instance of `google_service_account.tackler` (six): `email =
  "tackler-<k>@t49-seedaa.iam.gserviceaccount.com"`, `name =
  "projects/t49-seedaa/serviceAccounts/<email>"`.
- `override_resource` per instance of `google_kms_crypto_key.state` (three) and `.app` (four):
  `id = "<kms_key_ring>/cryptoKeys/<name from the test inputs>"`.
- `google_kms_key_ring.tackler`: `id` = the test `kms_key_ring`;
  `google_project_iam_custom_role.import_jobs`/`.key_importer`: `name =
  "projects/t49-seedaa/roles/<role_id>"`.
- Configured attributes (the bucket's `name`, a secret's `secret_id`) keep their configured
  values under `mock_provider` and need no stand-in.

The block is the same in every file (as the `variables {}` block already is); the Go harness is
not changed to inject it, since a test file then still reads as what it plans. The scenario
files are behaviour tests: adding stand-ins is the separate, explained test change that
config.yaml asks for before code changes, and they pass against the current code too (it
ignores the attributes), so the switch to references is a refactor under green tests.

### 3. A mechanics test that grants follow the resources

Stand-ins in the real form can't tell a reference from a built string. A new
`tofu/0-bootstrap/tests/references.tftest.hcl` (run by `own_tests_test.go`) overrides the
referenced attributes with values no input could build (for example `email =
"stand-in-bootstrap-ro@example.invalid"`, `id = "stand-in/state-0-bootstrap"`) and asserts each
grant of Decision 1's table carries them. It fails against today's code (red) and passes once
the grants use references.

### 4. Read-only bucket condition without listing

`bucket_access` in `access.tf` gets the bucket-level clause only for `mode == "rw"`; a
read-only grant's expression is just its `resource.name.startsWith(".../objects/<prefix>/")`
(one prefix per read-only identity; `outputs` stays its own grant). The condition title is
unchanged. `roles/storage.objectViewer` includes `storage.objects.list`, but listing is checked
against the bucket, so with no clause matching `storage.googleapis.com/Bucket` the condition is
false for a list and the identity can't list.

Read-write identities keep the clause, as the owner asked unless a need shows: Apply runs
`tofu init` and writes and locks state as the `-rw` identities, so if the backend needs listing
anywhere it is there, and keeping it means a failure from Decision 4's risk shows in Plan, not in
Apply.

The behaviour test for "A read-only identity can't read the bucket's settings or another
stage's state" drops its allowance of a `storage.googleapis.com/Bucket` clause; the new scenario
"A read-only identity can't list the state bucket" asserts that every read-only bucket grant
has a condition and that none of those conditions has a `resource.type` clause.

## Risks / Trade-offs

- [A real plan of stage 0 shows "known after apply" for members and objects of objects not yet
  in state] → the owner's choice; once request 6 adopts the existing objects, their attributes
  are in state and the grants are known in Plan.
- [Stand-ins in 30-odd files are repeated text that must match the test inputs] → same as the
  `variables {}` blocks today; the mechanics test (Decision 3) and every exact assertion fail
  if a stand-in and a grant disagree.
- [**Known risk:** `tofu init` with the gcs backend may need to list objects. As far as known
  from OpenTofu's code (not checked here), init selects the workspace by listing the backend's
  workspaces, which lists object names under the prefix] → the owner accepted it: if so, the
  first real Plan fails at `tofu init` with a permission error on `storage.objects.list`, and
  the clause comes back for the read-only identities in a change of its own.
- [**Temporary mismatch** with the bootstrap program: until its own change, `gcp-bootstrap`
  still grants `tackler-bootstrap-ro` a bucket binding whose condition allows listing, and spec
  `bootstrap-program` still says it may list] → the binding differs from stage 0's by its
  condition, so both would exist side by side and `tackler-bootstrap-ro` could still list until
  the later change replaces the program's condition. Nothing is run against the organization
  before the cut-over, so no live state is affected meanwhile.

## Migration Plan

Code and tests only; nothing is planned or applied for real (stage 0 still waits for request
6). Rollback is reverting the commit.
