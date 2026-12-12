# Proposal

## Why

The owner wants to run the rebuild for real, on an organization that has only the seed project,
billing and the operator's access (story tunnel49/tackler#47; built now, ahead of that story's
"Order" note). Stage 0 can't run from GitHub until its own state bucket, state keys, identity
pool and identities exist, and the agreed way to make them is to run stage 0's own code once,
limited to those objects (`tofu … -target-file`), instead of a second copy of them in the
bootstrap program. For that, stage 0 must declare everything the first run creates, and must
say which of its objects that first run is. Today it declares the pool, provider, key ring,
keys, bucket and accounts, but not the seed project's APIs they need, and it takes the `units`
folder as an input although nothing on a new organization makes that folder.

This is the first of three changes for #47; it runs nothing against Google Cloud.

## What Changes

- **`tofu/0-bootstrap/bootstrap.targets`** (new, committed): the addresses of stage 0's
  bootstrap set, one per line in OpenTofu's `-target-file` form: the seed project's APIs, the
  identity pool and provider, the key ring, the three state keys and the four App keys, the
  state bucket, the six service accounts, the custom role `tacklerKeyLister`, and the grants
  Plan and Apply of stage 0 need (the `plan` environment acting as the read-only identities and
  listing the keys, approved Apply runs acting as the read-write identities and listing the
  ring, each identity's state access, and the roles `config/gcp/org.yaml` gives the read-write
  identities on the seed project, the organization and the billing account).
- **Stage 0 turns on the seed project's APIs** its objects use (one resource per API, never
  turned off by a later plan), so a first run works on a seed project where they are off.
- **Stage 0 makes folder `units`** under the organization; the input `units_folder` goes, and
  `tackler-resman-rw`'s configured roles are granted on that folder by reference.
  **BREAKING** for callers of stage 0: `units_folder` is no longer an input (nothing passes it
  today).
- **Stage tests** plan and apply stage 0 with stand-in providers limited to the addresses in
  `bootstrap.targets`, and show that the set holds everything Plan and Apply need, carries
  stage 0's labels and keeps stage 0's configuration check; a text check refuses an entry that
  names nothing stage 0 declares.
- Docs: `docs/design.md` (Stage 0, the bootstrap set), `docs/bootstrap.md` (what comes next),
  `CLAUDE.md` (layout of `tofu/0-bootstrap/`).

## Capabilities

### New Capabilities

- `bootstrap-targets`: the set of stage 0's objects a first run creates, named in
  `tofu/0-bootstrap/bootstrap.targets`, and what that set must hold so that Plan and Apply can
  take over. Adds requirements "Stage 0 names its bootstrap set in a committed file", "The
  bootstrap set lets Plan run stage 0", "The bootstrap set lets Apply run stage 0", "The
  bootstrap set turns on the APIs it needs", "The bootstrap set is marked as stage 0's" and
  "The bootstrap set keeps stage 0's configuration check".

### Modified Capabilities

- `stage-code`: adds requirements "Stage 0 turns on the seed project's APIs its objects use"
  and "Stage 0 makes the `units` folder".
- `stage-access`: requirement "Read-write identities keep main's access" is modified: its
  scenario "Configured roles reach the read-write identities" grants `resman-rw`'s role on the
  `units` folder stage 0 makes, not on a folder the inputs name.

## Impact

- Code: `tofu/0-bootstrap/` (APIs, folder `units`, `depends_on` on the APIs, the input
  `units_folder` removed, `bootstrap.targets`).
- Tests: `tests/behaviour/stages/` (the harness runs a targeted scenario from
  `bootstrap.targets`; new scenario files; every existing scenario file loses `units_folder`
  and gains a stand-in for the folder where it checks folder grants), `tofu/0-bootstrap/tests/`
  (mechanics: APIs never turned off, folder grants by reference).
- Not touched: `cmd/gcp-bootstrap`, `internal/bootstrap`, spec `bootstrap-program`, `cmd/stage`,
  the workflows. Nothing is planned or applied for real.

## Follow-up changes (not proposed here)

1. **`bootstrap-runs-stage-0`** (spec `bootstrap-program`, modified): the program, run once by
   the operator in Cloud Shell, downloads the pinned OpenTofu (checksum checked against
   `.github/actions/install-toolchain`'s pin), picks the opaque names (bucket, ring, keys),
   runs stage 0's own code on a temporary local backend, `tofu plan -target-file=bootstrap.targets`
   as the preview (`PLAN=1`) and `tofu apply -target-file=bootstrap.targets` as the run, then
   `tofu init -migrate-state` into the new bucket under the stage's Cloud KMS key, and prints the
   repository variables. Tested against fake `gcloud` and `tofu` only. See design.md, Decision 7,
   for what this change found out for it (the local phase can't be unencrypted).
2. **`stage-0-inputs-reach-plan-and-apply`** (specs `stage-plan`, `stage-apply`): Plan and Apply
   give stage 0 its remaining inputs (`seed_project`, `seed_project_number`, `state_bucket`,
   `kms_key_ring`, `repo_id`, `owner_id`, `org_id`, `billing_account`), which today reach them
   from nowhere. Needed before "Plan and Apply run from GitHub" holds; it can land before or
   after change 1.
