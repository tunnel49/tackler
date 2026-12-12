# Design

## Context

See proposal.md, Why. What exists on `spec-first` now:

- `tofu/0-bootstrap/` declares every object a first run creates, and `bootstrap.targets` names
  them (spec `bootstrap-targets`; change `stage-0-declares-its-bootstrap`, whose design.md,
  Decision 7, records what was checked for this change with OpenTofu 1.13.11).
- Stage 0's inputs: `seed_project` (`t49-<6>`), `seed_project_number`, `state_bucket`
  (`t49-tackler-state-<6>`), `kms_key_ring` (full path, ring `t49-<6>`), `state_keys` and
  `app_keys` (each `t49-<6>`), `repo` (default `tunnel49/tackler`), `repo_id`, `owner_id`,
  `org_id`, `billing_account`, `location` (default `europe-north1`). Its `terraform` block has
  `backend "gcs" { prefix = "0-bootstrap" }` and `encryption { state/plan { enforced = true } }`.
- `cmd/stage` encrypts with `TF_ENCRYPTION`: `key_provider "gcp_kms" "stage"` (the stage's state
  key, `key_length = 32`) and `method "aes_gcm" "stage"`, enforced for state and plan, and gives
  tofu `GOOGLE_OAUTH_ACCESS_TOKEN`. Plan and Apply read the repository variables
  `GCP_WIF_PROVIDER`, `GCP_SEED_PROJECT`, `GCP_STATE_BUCKET` and `GCP_KMS_KEYRING`.
- `gcp-bootstrap` (spec `bootstrap-program`) is the access sweep only, from environment
  settings `PROJECT`, `ORG`, `BILLING`, `REPO`, `PLAN`.
- `.github/actions/install-toolchain/action.yaml` pins `TOFU_VERSION: "1.13.11"` and
  `TOFU_SHA256` (of `tofu_1.13.11_linux_amd64.tar.gz`, from the release's `SHA256SUMS`).
- Main's program named new objects `t49-<6 random lowercase letters or digits>`
  (`crypto/rand`), the bucket `t49-tackler-state-<6>`, and printed the repository variables
  (`GCP_WIF_PROVIDER`, `GCP_KMS_KEYRING`, `GCP_SEED_PROJECT`, `GCP_STATE_BUCKET`, `GCP_ORG_ID`,
  `GCP_BILLING_ACCOUNT`, and two folder variables that are gone now).

## Goals / Non-Goals

**Goals:**

- One run by the operator in Cloud Shell turns an organization with only the seed project,
  billing and the operator's access into one where stage 0's state is in the bucket under its
  KMS key, ready for Plan and Apply.
- No creation logic in the program: every object comes from stage 0's code.
- Safe to stop at any point and run again; never leaves created objects outside every state
  without a way back.

**Non-Goals:**

- Plan and Apply getting stage 0's other inputs (follow-up `stage-0-inputs-reach-plan-and-apply`).
- Adoption of an organization set up from main (tunnel49/tackler#48, kept as a proposal).
- The organization baseline (tunnel49/tackler#49).
- Platforms other than linux/amd64 (the pin is for that; Cloud Shell is that).

## Decisions

### Decision 1: One program, two jobs; no argument is the new organization

`gcp-bootstrap` with no argument is the new-organization run; `gcp-bootstrap access` is today's
sweep, unchanged; anything else prints usage and exits 2 before any call.

The sweep only takes main's extra grants away, which matters only at the cut-over, which waits
for adoption (#48). On a new organization it would find nothing to change (stage 0 grants exactly
the minimal access and nothing else names those members). So it is not part of the new run, not
folded into it (a new run never reads or sweeps main-era grants), and kept, not deleted: it is
built, tested, and the cut-over will need it. The from-nothing run is the default because it is
what the owner calls "the bootstrap program" and the job the docs lead with; run by mistake on an
organization set up from main, it stops before any change (Decision 4), and the sweep run by
mistake on a new organization stops on the missing key ring, so neither mix-up changes anything.

*Alternatives:* a separate command for one of them (two programs for one Cloud Shell session,
and the spec `bootstrap-program` would need splitting); the sweep stays the default (the
documented job would need an argument, and the spec would keep naming the idle mode first);
removing the sweep (it would have to be rebuilt for the cut-over).

### Decision 2: Settings

From the environment, as the sweep: `PROJECT`, `ORG`, `BILLING`, `REPO` (default
`tunnel49/tackler`), `PLAN=1`, and new `REPO_ID` and `OWNER_ID` (digits; stage 0 pins the
provider to them). The program calls no GitHub API: in Cloud Shell the operator is signed in to
`gh` for the clone anyway, so `docs/bootstrap.md` reads them with
`gh api repos/$REPO --jq '.id, .owner.id'` before `gh auth logout`. `seed_project_number` is read
with `gcloud projects describe "$PROJECT" --format='value(projectNumber)'`; `location` is stage
0's default. `PROJECT` that isn't `t49-<6>` is left to stage 0's own validation, which names the
input.

Test-only setting `TACKLER_TOFU_RELEASES` (Decision 3).

### Decision 3: The pinned OpenTofu, from the clone's pin

The program reads `TOFU_VERSION` and `TOFU_SHA256` from `.github/actions/install-toolchain/action.yaml`
in the clone it runs in (the one place the pin lives; a bump there is a bump here). It downloads
`<releases>/v<version>/tofu_<version>_linux_amd64.tar.gz`, `<releases>` being
`https://github.com/opentofu/opentofu/releases/download` unless `TACKLER_TOFU_RELEASES` names
another base; it checks the archive's SHA-256 before extracting, keeps the checked archive in the
work directory (checked again on every run, downloaded again only when missing or not matching)
and extracts `tofu` into the work directory's `bin/`. A mismatch deletes the download and stops.

The base URL can change for tests because what is run is fixed by the pin, not by where it came
from: a different file fails the check. Tests pin, in their fixture clone's `action.yaml`, the
SHA-256 of a stand-in archive holding the fake `tofu` (`fakecli` gains a way to pack its `tofu`
as such an archive and still find its script and log once extracted elsewhere), served by an
`httptest` server.

*Alternatives:* the pin copied into Go code with a test that they agree (two places); `tofu`
from Cloud Shell's PATH (not pinned, and not installed there).

### Decision 4: "A new organization" is checked by reads, only when no run is under way

With no work directory for the seed project (Decision 6), the program reads, before anything
else: `gcloud storage buckets list --project=$PROJECT --filter=labels.tackler-role=state`,
`gcloud iam workload-identity-pools describe github --location=global` (found, deleted or not,
is refused; "not found" is the expected answer) and
`gcloud iam service-accounts list --filter=email~^tackler-` in the seed project. Anything found
stops it, naming it, and says this run is for a new organization only (an organization set up
from main comes in through adoption). A failed read stops it. The check is skipped when the
work directory holds a local state, since then the objects found are the run's own.

A deleted pool is refused because its ID stays taken for 30 days and the apply would fail
half-way.

### Decision 5: Names: random once, kept per seed project

On the first preview or run for a seed project, the program draws (with `crypto/rand`, as main)
nine names: ring `t49-<6>`, three state keys and four App keys `t49-<6>`, bucket
`t49-tackler-state-<6>`, redrawing any duplicate, and writes them to `names.json` in the work
directory before any `tofu` call. Every later preview or run for that seed project reads them.
The preview needs real names because stage 0 validates them, and the run must create what the
preview showed. Names are not secret.

A preview writes the work directory (names, the downloaded release, a copy of the code) but
nothing in Google Cloud and no state: "changes nothing" in the spec means nothing outside the
operator's home.

### Decision 6: The work directory

`$HOME/.tackler-bootstrap/<PROJECT>/`, mode `0700`, created by the first preview or run:

- `names.json` (Decision 5), and `done` once the run finished (Decision 9);
- `passphrase` (mode `0600`): 32 random bytes, hex, made before the first apply;
- `terraform.tfstate`: the local state, encrypted with the passphrase;
- `tofu-<version>.tar.gz` and `bin/tofu` (Decision 3);
- `code/`: a fresh copy, made on every run, of the clone's `tofu/0-bootstrap/` (as
  `code/tofu/0-bootstrap/`, without `.terraform/`) and `config/` (stage 0 reads
  `../../config/gcp/org.yaml`), so the clone stays clean and a fix pulled into the clone between
  runs (an API added, say) is used. Plus `code/tofu/0-bootstrap/bootstrap_override.tf` with
  `terraform { backend "local" { path = "<work>/terraform.tfstate" } }`, which replaces the
  `gcs` backend (checked: an `*_override.tf` backend block replaces the code's).

Cloud Shell keeps `$HOME` across sessions (it is the 5 GB persistent disk), so a closed session
or a timeout between apply and migration loses nothing. The passphrase sits next to the state
it protects: both are only in the operator's home, for minutes, and the state holds no secret
(stage 0 has none). Its job is to satisfy stage 0's enforced encryption, not to hide the state
from the operator.

### Decision 7: Encryption: passphrase while local, the stage's key from the move on

Stage 0 refuses the `unencrypted` method even as a fallback (`enforced = true`; checked), so the
story's "unencrypted state and `unencrypted` fallback" can't work without weakening stage 0's
code. `TF_ENCRYPTION` for the local phase (init, plan, apply, show):

```
key_provider "pbkdf2" "bootstrap" { passphrase = "<passphrase>" }
method "aes_gcm" "bootstrap" { keys = key_provider.pbkdf2.bootstrap }
state { method = method.aes_gcm.bootstrap  enforced = true }
plan  { method = method.aes_gcm.bootstrap  enforced = true }
```

(written over several lines: HCL rejects a block with an argument on its opening line unless it
closes there). For the move: the `cmd/stage` configuration exactly (`gcp_kms "stage"`,
`aes_gcm "stage"`, the key `projects/<seed>/locations/<loc>/keyRings/<ring>/cryptoKeys/<state
key of 0-bootstrap>`) plus the `bootstrap` provider and method and
`state { fallback { method = method.aes_gcm.bootstrap } }`. For the read-back: the `cmd/stage`
configuration alone. The names `stage` must be `cmd/stage`'s: the key provider's name is in the
state's metadata, so Plan and Apply can read the state only if it was written under them.

Checked locally (OpenTofu 1.13.11, two passphrase methods standing in for passphrase and KMS):
apply with the first, remove the override, `init -migrate-state -force-copy` with the second
plus the first as fallback, then `state list` and `plan` with the second alone read the moved
state ("No changes"). The local state file is left in place by the move.

The passphrase reaches tofu only through `TF_ENCRYPTION` in its environment, never an argument,
never printed.

### Decision 8: The tofu calls

All in `code/tofu/0-bootstrap/`, with an environment cleaned as `cmd/stage` cleans it (no other
`GOOGLE_`/`CLOUDSDK_` credentials, no `TF_CLI_ARGS*`, no caller `TF_ENCRYPTION` or `TF_VAR_*`),
plus `GOOGLE_OAUTH_ACCESS_TOKEN` from `gcloud auth print-access-token` (the operator),
`GOOGLE_BILLING_PROJECT=$PROJECT` and `USER_PROJECT_OVERRIDE=true` (user credentials need a quota
project for some APIs), `TF_IN_AUTOMATION=1`, `TF_INPUT=0`, and the inputs as `TF_VAR_*`
(`seed_project`, `seed_project_number`, `state_bucket`, `kms_key_ring`, `state_keys` and
`app_keys` as HCL maps, `repo`, `repo_id`, `owner_id`, `org_id`, `billing_account`).

1. `tofu init -input=false -no-color` (local backend through the override; providers from the
   registry, checked against the committed lock file).
2. `tofu plan -input=false -no-color -target-file=<code>/tofu/0-bootstrap/bootstrap.targets
   -out=<work>/bootstrap.tfplan` (`#` comments are read; checked). With `PLAN=1`: the same
   without `-out`, which writes no state.
3. `tofu apply -input=false -no-color <work>/bootstrap.tfplan` (the saved plan, encrypted with the
   passphrase like the state).
4. Delete the override, then `tofu init -input=false -no-color -migrate-state -force-copy
   -backend-config=bucket=<bucket>` with Decision 7's move configuration.
5. The read-back, with the stage configuration alone: when step 4 didn't run (Decision 9), a
   copy without the override and `tofu init -input=false -no-color -reconfigure
   -backend-config=bucket=<bucket>`; then `tofu state list`; then
   `gcloud storage objects describe gs://<bucket>/0-bootstrap/default.tfstate` confirms the
   object is there.
6. Delete `passphrase`, `terraform.tfstate`, the plan file and `code/`; write `done`.

A non-zero exit at any step stops the run naming the step; nothing after it runs.

### Decision 9: Resume from what the work directory and the bucket hold

Each run looks, in this order:

| Found | Does |
|---|---|
| `done` | prints "already set up", the variables; no tofu call |
| `terraform.tfstate` without `passphrase` | stops naming the missing passphrase |
| `terraform.tfstate`, and `gs://<bucket>/0-bootstrap/default.tfstate` exists | steps 5 and 6 only: never moves again, so a newer state in the bucket is never overwritten |
| `terraform.tfstate`, nothing in the bucket | steps 1 to 6, no organization check (a targeted apply picks up from its state) |
| no `terraform.tfstate` | organization check (Decision 4), then steps 1 to 6 |

With `PLAN=1`, the same reads, then step 2 without `-out`, and a line saying what is left
(the apply, the move, or only the clean-up). A bucket that can't be read (`describe` fails with
anything but "not found") stops the run. An apply that failed half-way leaves a local state
(OpenTofu writes it), so the next run is a pick-up, not a new organization.

### Decision 10: What it prints

Preview: `PLAN=1: nothing will be changed in Google Cloud.`, the names, tofu's plan output, the
destination (`gs://<bucket>/0-bootstrap/`, key `<key path>` labelled
`tackler-role=state-0-bootstrap`), the variables, and `Run it again without PLAN=1 to apply.`
Run: the same, tofu's apply output, `State moved into gs://<bucket>/0-bootstrap/.`, the
variables, and the next step (set the variables, then Setup · Plan of stage 0). Variables, one per
line, `  <NAME> <value>`, in main's words ("In GitHub: <repo> → Settings → Secrets and variables
→ Actions → Variables, once for each line (none is secret)"):

| Variable | Value | Read by |
|---|---|---|
| `GCP_WIF_PROVIDER` | `projects/<number>/locations/global/workloadIdentityPools/github/providers/tackler` | Plan, Apply (today) |
| `GCP_SEED_PROJECT` | `PROJECT` | Plan, Apply (today) |
| `GCP_STATE_BUCKET` | the bucket | Plan, Apply (today) |
| `GCP_KMS_KEYRING` | `projects/<seed>/locations/europe-north1/keyRings/<ring>` | Plan, Apply (today) |
| `GCP_SEED_PROJECT_NUMBER` | the number | follow-up `stage-0-inputs-reach-plan-and-apply` |
| `GCP_ORG_ID` | `ORG` | follow-up |
| `GCP_BILLING_ACCOUNT` | `BILLING` | follow-up |

The follow-up takes `repo_id` and `owner_id` from the run's own `github.repository_id` and
`github.repository_owner_id`, so they get no variable; the key names come from the ring by label,
as today. This list is what the follow-up must read; its proposal should name these.

### Decision 11: Tests

Behaviour tests in `tests/behaviour/gcp-bootstrap/` run the built program with `clitest`: a
fixture clone (`Options.Prepare`: `tofu/0-bootstrap/` with `bootstrap.targets`, `config/`, and an
`action.yaml` pinning the stand-in archive's SHA-256), `HOME` set to a temporary directory, the
fake `gcloud` on PATH, the fake `tofu` only inside the served archive, and
`TACKLER_TOFU_RELEASES` pointing at the `httptest` server. Fake `tofu` answers write the files a
real one would where a scenario needs them (`Answer.Files`: the local state on apply). Scenarios
check calls (`Fake.Calls`: argv, directory, environment), output, exit codes and the work
directory's files and modes. A "stopped run" is set up by running the program with a failing
answer at that step, then again. Mechanics (call order, flags, `TF_ENCRYPTION` text) get unit
tests in `internal/bootstrap`. The sweep's tests gain the argument `access`, in a separate,
explained step (the spec changed, not the behaviour).

## Risks / Trade-offs

- [The operator's credentials lack something stage 0's objects need, such as encrypting with the
  new key for the move] → the step fails and the run stops with the local state kept; grant it
  and run again. The operator is expected to be organization admin and owner of the seed project
  (as on main); to check on the first real run.
- [The access token expires (1 hour) during a long apply] → tofu fails, the local state is kept,
  a re-run mints a new token and picks up.
- [APIs just turned on aren't usable yet] → the apply fails at an object; run again (stage-0
  change's risk; docs say so).
- [A random bucket name is taken globally] → the apply fails at the bucket with the names kept;
  the work directory can then be deleted by hand only if nothing else was created
  (`terraform.tfstate` holds nothing); docs say so. Odds are about one in two billion.
- [The local state and passphrase are lost before the move (home deleted)] → objects exist
  outside any state and the next run refuses the organization; only adoption (#48) repairs that.
  The window is minutes; docs say not to delete the directory.
- [The preview writes files in the operator's home] → it writes nothing in Google Cloud and no
  state; the spec's "changes nothing" is about the organization.
- [Moving the state with `-force-copy` overwrites the bucket's] → done only when the bucket has
  none (Decision 9).

## Migration Plan

Docs change: `docs/bootstrap.md` leads with the new-organization run; the sweep is "at the
cut-over: `go run ./cmd/gcp-bootstrap access`". No live state changes: nothing is run.

## Open Questions

- **Local state encrypted with a one-time passphrase, not unencrypted (owner to review):** the
  story asked for an unencrypted local state and an `unencrypted` fallback for the move. Stage 0
  enforces encryption and OpenTofu refuses `unencrypted` even as a fallback, so the run encrypts
  the local state with a random passphrase kept in Cloud Shell's home until the state is in the
  bucket (Decisions 6 and 7).
- **The sweep moves behind `gcp-bootstrap access` (owner to review):** the new-organization run
  is now what the program does with no argument; the sweep, only useful at the cut-over, needs
  the word `access` (Decision 1).
- **Two new settings, `REPO_ID` and `OWNER_ID`, read by the operator with `gh` (owner to
  review):** the program calls no GitHub API (Decision 2).
- To check on the first real run: whether the operator's own access covers everything (KMS
  encrypt with the new key in particular); whether `GOOGLE_BILLING_PROJECT` and
  `USER_PROJECT_OVERRIDE` are needed or harmful with user credentials; the real output of
  `iam workload-identity-pools describe` for a deleted pool (`state: DELETED`).
