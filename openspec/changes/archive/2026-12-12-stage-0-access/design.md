# Design

## Context

See proposal.md, Why. Spec-first has no stage code yet; `stage plan`, `stage plan-run` and
`stage apply` (changes 1 to 4b) already assume exactly the access this change grants: Plan acts
as each stage's `-ro` account by impersonation and reads that stage's state object with that
stage's key; Apply acts as the stage's `-rw` account, and for stage 2 the job's own approved
sign-in lists the key ring, signs with the App keys (the read-only App's included) and reads
both Gandi secrets.

Main's stage 0 (`git show origin/main:tofu/0-bootstrap/`) is the source of names and structure:
`seed.tf` (pool, provider, ring, keys, bucket, secrets, accounts, custom roles), `access.tf`
(every grant), `locals.tf` (stages, accounts, principal sets, the `approved` mapping),
`organization.tf` and `imports.tf`. `00-kept-from-main.md` says the objects exist and are kept
under their names; adopting them is request 6. OpenTofu on spec-first is 1.13.11
(`.github/actions/install-toolchain`); `tofu test` with `mock_provider`, `mock_resource` and
`override_resource` exists since OpenTofu 1.8. Neither the OpenTofu registry nor Google Cloud was
reachable while proposing; the provider pin is checked when implemented.

## Goals / Non-Goals

**Goals:**
- Stage 0 code whose planned grants are exactly the access model of the specs, with every name
  and ID from inputs or config, and no read of anything live during plan.
- Tests that prove it with stand-in providers, run in CI's existing behaviour step.

**Non-Goals:**
- Adopting anything (no `import` blocks), wiring stage 0's inputs from repository variables into
  Plan and Apply, the cut-over from main's stage 0 state: request 6.
- Plan stopping when a stage asks to adopt (5b); the bootstrap program, its fake and its preview
  of removals (5c).
- Organization objects: folders, org policies, `t49-logs`, the audit sink, billing export,
  essential contacts, group grants; the seed project's APIs (`google_project_service`).
- Removing grants that exist outside this stage's state (main's `-ro` viewer roles): additive
  bindings can't remove them; that is 5c and the owner's cut-over list.

## Decisions

### 1. Test conventions: "stage 0 is planned with the test inputs"

The scenarios' phrase means: the Go behaviour test `tests/behaviour/stages/` builds a temporary
tree `tofu/0-bootstrap/` (a copy of the repository's stage, no `.terraform/`) and
`config/gcp/org.yaml` (the repository's file, or one the scenario names), adds the scenario's
`.tftest.hcl` file from `tests/behaviour/stages/0-bootstrap/` into the copy's `tests/`, runs
`tofu init -backend=false` and `tofu test` there, and reads the exit status and output. The test
files declare `mock_provider "google" {}` (the built-in `terraform` provider runs as is) and set the test inputs in a `variables {}` block:

| Input | Test value |
|---|---|
| `seed_project` | `t49-seedaa` |
| `seed_project_number` | `123456789012` |
| `state_bucket` | `t49-tackler-state-aaaaaa` |
| `kms_key_ring` | `projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa` |
| `state_keys` | `{ "0-bootstrap" = "t49-st0aaa", "1-resman" = "t49-st1aaa", "2-workloads" = "t49-st2aaa" }` |
| `app_keys` | `{ readonly = "t49-apprdo", repos = "t49-apprep", labels = "t49-applab", planning = "t49-applan" }` |
| `repo`, `repo_id`, `owner_id` | `example/tackler`, `1001`, `2002` |
| `org_id`, `billing_account`, `units_folder` | `100000000001`, `AAAAAA-BBBBBB-CCCCCC`, `300000000003` |

Every `run` block is `command = plan` except the destroy scenario's first run (`apply`, mocked).
A passing scenario is `tofu test` exiting 0; a refusal scenario's file has no `expect_failures`
and the Go test requires a non-zero exit and the scenario's text in the output (OpenTofu's
`expect_failures` can't check a message, and can't catch `prevent_destroy` at all). Test IDs
live under `tests/`, never in the stage, so "no kept ID is written in code" holds. The Go test
sets `TF_PLUGIN_CACHE_DIR` to a shared temporary directory so the provider is downloaded once
per run, and removes every `GOOGLE_*`, `CLOUDSDK_*` and `TF_VAR_*` from `tofu`'s environment.

"Who may do what" is read from the planned grant resources by address: a test asserts on
`google_<object>_iam_member.<name>` instances, their `role`, `member` and `condition`.
Decision 6's table is the stage's test interface; Decision 7's text check keeps a grant from
escaping it.

### 2. What stage 0 holds

Files: `versions.tf`, `variables.tf`, `locals.tf`, `seed.tf`, `access.tf`, `checks.tf`.
Objects, with main's names and settings: `google_service_account.tackler` (six), the pool
`github` and provider `tackler`, `google_kms_key_ring.tackler`, `google_kms_crypto_key.state`
(three) and `.app` (four, import-only RSA 2048 sign, `skip_initial_version_creation`),
`google_storage_bucket.state` (versioning, uniform access, public access prevention, location
`EUROPE-NORTH1`), `google_secret_manager_secret.gandi` (two, user-managed replica in the
location), and the custom roles `tacklerKeyImporter` and `tacklerImportJobs` (their permissions
as on main), because app-import's grants refer to them. Descriptions say "Managed by Tackler
(tunnel49/tackler, stage 0-bootstrap)." `default_labels = { managed-by = "tackler",
tackler-stage = "0-bootstrap" }` (naming change 2). Not carried over: `organization.tf`,
`imports.tf`, `google_project_service.seed`, `random_string`, `data "google_project"`,
`outputs.tf` (its only output was the `units` folder). **(decided, owner to review)** The seed
APIs and the organization baseline wait for a later change; this one holds only what the access
model needs. Alternative: port main's whole stage 0 now.

### 3. Inputs, no lookup (point 5)

`variables.tf`: `seed_project` (`^t49-[a-z0-9]{6}$`), `seed_project_number` (digits, new),
`state_bucket` (`^t49-tackler-state-[a-z0-9]{6}$`), `kms_key_ring`
(`projects/<seed>/locations/<location>/keyRings/t49-<6>`), `state_keys` (map, exactly the keys
`0-bootstrap`, `1-resman`, `2-workloads`), `app_keys` (map, exactly `readonly`, `repos`,
`labels`, `planning`), every key name `^t49-[a-z0-9]{6}$`; `repo` (default `tunnel49/tackler`),
`repo_id` and `owner_id` (digits), `org_id` (digits), `billing_account`
(`^[0-9A-F]{6}-[0-9A-F]{6}-[0-9A-F]{6}$`), `units_folder` (digits), `location` (default
`europe-north1`). None has a default except `repo` and `location`; each validation's message
names the variable. The pool's resource name is
`projects/<seed_project_number>/locations/global/workloadIdentityPools/github`, from the input
instead of main's `data.google_project.seed.number`. Key names are inputs, not
`random_string`: a key that does not exist yet is given its opaque name once by a person (or
later the bootstrap program) and kept as an input. **(decided, owner to review)** Two maps for
key names, and the new input `seed_project_number`. Alternatives: one variable per key (main's
`bootstrap_state_key` style); finding keys by label (a live read in Plan). How the inputs reach
Plan and Apply (repository variables, `TF_VAR_*` in `plan.yaml` and `apply.yaml`, or a values
file) is left to request 6, with adoption: nothing plans stage 0 for real before it.

### 4. Members and IDs from inputs, not from computed attributes

Every grant names its member and object from inputs: `serviceAccount:tackler-<k>@<seed>.iam.gserviceaccount.com`,
`projects/<seed>/serviceAccounts/<email>`, `<kms_key_ring>/cryptoKeys/<name>`, the bucket name,
`projects/<seed>/secrets/<id>`, the principal sets of Decision 5, with `depends_on` on the
object it refers to so order is kept. So every planned grant is known at plan time (a reader of
the plan sees who gets what, not "known after apply") and under `mock_provider`, whose computed
attributes would otherwise be random strings. **(decided, owner to review)** Alternative:
main's references to `.email`/`.name`/`.id` with `mock_resource` defaults in every test file.

### 5. Principals (main's, kept)

`plan` = `principalSet://iam.googleapis.com/<pool>/attribute.repo_env/<repo>:plan`; `apply` and
`app-import` = `.../attribute.approved/<repo>:<env>`. The provider keeps main's
`attribute_mapping` (including `attribute.approved`, the `approved_mapping` expression: event
`workflow_dispatch`, `actor_id` the approver, `run_attempt == '1'`, `workflow_ref` the
environment's own workflow on `refs/heads/main`, `job_workflow_ref == workflow_ref`, else
`none`) and `attribute_condition` (repository, repository ID, owner ID, `refs/heads/main`).
The approver ID is `approver_github_id` in `config/gcp/org.yaml`, as on main.

### 6. The grants (the stage's test interface)

Bucket conditions use `projects/_/buckets/<bucket>/objects/`; "+ list" means the clause
`resource.type == "storage.googleapis.com/Bucket"`, which allows listing object names (the gcs
backend lists objects at `tofu init`; a condition can't narrow a list by prefix).

| Address | Member | Object | Role | Condition |
|---|---|---|---|---|
| `google_service_account_iam_member.impersonate["<s>-ro"]` | `plan` | `-ro` account | `roles/iam.serviceAccountTokenCreator` | |
| `google_service_account_iam_member.impersonate["<s>-rw"]` | `apply` | `-rw` account | same | |
| `google_kms_crypto_key_iam_member.state["<s>-<m>"]` | the account | its stage's state key | `roles/cloudkms.cryptoKeyEncrypterDecrypter` | |
| `google_storage_bucket_iam_member.state["<s>-ro"]` | the account | bucket | `roles/storage.objectViewer` | `<prefix>/` + list |
| `google_storage_bucket_iam_member.state["<s>-rw"]` | the account | bucket | `roles/storage.objectUser` | `<prefix>/` (resman-rw also `outputs/`) + list |
| `google_storage_bucket_iam_member.outputs["workloads-ro"]`, `["workloads-rw"]` | the account | bucket | `roles/storage.objectViewer` | `outputs/` only |
| `google_kms_key_ring_iam_member.find_keys["apply"]`, `["app-import"]` | env | ring | `roles/cloudkms.viewer` | |
| `google_kms_crypto_key_iam_member.app_sign["<role>"]` | `apply` | App key | `roles/cloudkms.signer` | |
| `google_kms_key_ring_iam_member.app_import` | `app-import` | ring | `tacklerImportJobs` | |
| `google_kms_crypto_key_iam_member.app_import["<role>"]` | `app-import` | App key | `tacklerKeyImporter` | |
| `google_secret_manager_secret_iam_member.gandi["gandi-read"]`, `["gandi-write"]` | `apply` | secret | `roles/secretmanager.secretAccessor` | |
| `google_project_iam_member.stage`, `google_organization_iam_member.stage`, `google_folder_iam_member.stage`, `google_billing_account_iam_member.stage` | `-rw` accounts | seed / org / `units` / billing | from `stages:` (Decision 8) | |

Removed from main: `find_keys["plan"]`, `app_sign["readonly plan"]`, `gandi["gandi-read plan"]`,
`first_state` (create first state, lock), `outputs["resman-ro"]`, and every `-ro` entry of
`roots:` (viewer roles on the seed project, organization, `units` folder and billing account,
`storage.bucketViewer`). Kept as on main: every `-rw` grant, every `apply` and `app-import`
grant. **(decided, owner to review)** (a) `-ro` keeps listing object names (main's clause);
alternative: no list, if `tofu init` with the gcs backend needs none, to be checked on a real
runner. (b) stage 1's `-ro` loses `outputs/` (main gave it; the request names only the last
stage). (c) Main's `-rw` grants on the organization, the `units` folder and the billing account
stay in this stage, as config-driven grants on IDs from inputs, though the objects themselves
are out of scope.

### 7. Text checks of the stage's code

`tests/behaviour/stages/` also reads `tofu/<n>-<name>/*.tf` as text (as workflow tests read
workflows): no `data "google_`, `data "github_`, `data "gandi_` or `data "tackler_` block (scenario
"Stage 0 has no data source"); no `random_` resource in stage 0; every `resource
"google_*_iam_*"` type and name in stage 0 is one of Decision 6's addresses, so a new grant
can't escape the tests without a spec change. Comments are ignored by matching only
uncommented lines.

### 8. Configuration and its refusal (point 4)

`config/gcp/org.yaml` on spec-first holds `approver_github_id` (main's value) and `stages:`
(main's `roots:` renamed, naming change 1) with scopes `seed_project`, `organization`,
`units_folder`, `billing_account`, each mapping an identity `<stage name>-rw` to a list of
roles: main's `-rw` entries unchanged, no `-ro` entry. `checks.tf` has a `terraform_data
"config"` (built-in provider, no remote call) with a `lifecycle { precondition }` per rule:
every identity named under `stages:` is one of `bootstrap-rw`, `resman-rw`, `workloads-rw`;
messages `config/gcp/org.yaml gives <identity> a role under stages.<scope>: read-only
identities hold no role beyond their own state` and `config/gcp/org.yaml names <identity> under
stages.<scope>: not an identity of Tackler`. The config-driven grants `depends_on` it, and a
failed precondition fails the whole plan, so nothing is planned. **(decided, owner to review)**
Section name `stages:`; unknown identities refused as well; a precondition rather than a
variable validation (the config is a file, not a variable) or a `check` block (only warns).

### 9. Permanent objects

`prevent_destroy` on the key ring, every KMS key and the bucket (main had it on keys and the
bucket; the ring can't be deleted anyway, so it costs nothing). The destroy scenario: a first
`run` with `command = apply` under the mock provider, then a `run` with a changed state key
name; the Go test expects failure and OpenTofu's "Instance cannot be destroyed" in the output.

### 10. Versions and encryption

`versions.tf`: `required_version = "~> 1.13"`, `hashicorp/google` pinned exactly (main's 8.12.0,
checked against the OpenTofu registry when implemented and bumped only in its own PR),
`backend "gcs" { prefix = "0-bootstrap" }`, and main's enforced `encryption` for state and plan
(the key comes from `TF_ENCRYPTION`, which `stage` sets). For `tofu test` the Go test sets a
`TF_ENCRYPTION` with a PBKDF2 key provider and a fixed test passphrase, so enforcement holds in
tests too. No `random` provider.

## Risks / Trade-offs

- [Stage 0 exists in the repository but must not be planned or applied for real yet] →
  `stage plan-run` would reach it only when someone runs Plan by hand on main, which happens only
  at the cut-over; the design and docs/design.md say plainly it is applied to nothing, and
  request 6 wires its inputs and adoption before any real run.
- [Main's stage 0 state at `0-bootstrap/default.tfstate` in the kept bucket uses main's
  addresses; planning this stage against it would propose destroying main's organization
  objects and re-creating grants] → cut-over item for request 6 (a fresh state by adoption);
  `prevent_destroy` stops the worst of it.
- [Nothing is adopted: applied from an empty state, the stage would try to create the pool,
  provider, ring, keys, bucket, secrets, accounts and custom roles that already exist (409s), and
  create keys that don't exist yet under the input names] → never applied in this change;
  request 6.
- [Additive `*_iam_member` grants don't remove what main granted (the `-ro` viewer roles, the
  `plan` environment's ring viewer, signer and `gandi-read`)] → listed in docs/owner-review.md
  as cut-over removals for 5c (the bootstrap program) and the owner.
- [Testing by resource address ties tests to the stage's structure] → Decision 6 is the agreed
  interface and Decision 7's text check makes a new grant resource fail until the table and
  tests grow; behaviour stays in the specs.
- [`tofu init` in the behaviour test downloads the Google provider from the registry] → CI has
  network to the registry (no credential); the plugin cache downloads it once per run. Without
  network the stage tests fail rather than skip.
- [Whether `tofu init` with the gcs backend needs to list objects is untested on a real runner]
  → Decision 6 (a) keeps listing; the first real run checks it.

## Migration Plan

Nothing is deployed: the change adds code and tests only. Rollback is reverting the commit.
Applying stage 0 waits for request 6 (adoption and input wiring) and the cut-over; the removal
of main's extra grants waits for 5c.

## Open Questions

- Whether `tofu test` applies the `encryption` block's enforcement to its in-memory state; if
  not, the test's `TF_ENCRYPTION` is harmless. Settled when the first test runs.
- The exact text OpenTofu 1.13 prints for a failed precondition and for `prevent_destroy`; the Go
  test matches the parts this design fixes (the configured messages, "cannot be destroyed").
