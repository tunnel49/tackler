# Proposal

## Why

Changes 1 to 4b made Plan behave as if it could read nothing but each stage's state, and Apply
the only run that reads GitHub, Gandi and the live objects. Nothing on spec-first grants any of
that yet: there is no stage code. On main the three read-only accounts hold fifteen viewer roles
(seed project, organization, billing account, `units` folder), and the `plan` environment can
also list the key ring, sign as the read-only GitHub App and read a Gandi token, all for things
that are gone (imports and a data source read in Plan, the daily drift check, refresh options).
While those grants exist, a mistake in a stage's code can read live objects in Plan unnoticed.
This change (change request 5, points 1 to 5 and the stand-in half of point 8; split as 5a)
writes the first stage, `tofu/0-bootstrap/`, with only the access model, so that the minimal
access is what the code says and tests prove it without touching Google Cloud.

## What Changes

- New stage `tofu/0-bootstrap/`, the first stage code on spec-first, holding only what says who
  may do what: the six identities `tackler-<bootstrap|resman|workloads>-<ro|rw>` in the seed
  project, the key ring with the three state keys and the four App keys, the state bucket, the
  secrets `gandi-read` and `gandi-write`, the two custom roles app-import uses, the identity pool
  `github` and provider `tackler` (the `plan` environment's and approved runs' sign-in), and
  every grant between them. Organization-level objects (folders, org policies, logs project,
  billing export, contacts, groups) and the seed project's APIs are not in it.
- **Read-only identities hold their own state only:** each reads its own stage's state object
  and uses its own stage's state key (decrypt the state, encrypt the saved plan), and nothing
  else: no role on any project, folder, the organization or the billing account, no access to
  the bucket's settings, to another stage's state or key, and no create, replace or delete of
  any object, not even a first state or a lock. The one exception stays: stage 2's read-only
  identity reads the values stage 1 hands on.
- **The `plan` environment can act as the three read-only identities and nothing else:** no key
  ring listing, no signing with any App key (the read-only App's included), no Gandi secret.
- **Approved runs only** (the approver's own first attempt of the workflow named after its
  environment, on main): act as a read-write identity, list the key ring, sign with every App's
  key including the read-only App's, read `gandi-read` and `gandi-write`; app-import runs import
  App key versions and can never touch a state key. Main's read-write grants are kept as they
  are.
- **Configuration can't widen a read-only identity:** the roles each identity holds beyond its
  state come from `config/gcp/org.yaml`, section `stages:` (main's `roots:`, renamed, without
  its read-only entries). An entry that would give a read-only identity (or an unknown one) a
  role is refused when the stage is checked, before anything is planned.
- **Stage code reads nothing live while it is planned:** no data source; what stage 0 needs
  about existing objects (seed project ID and number, bucket, key ring, key names, repository
  and owner IDs, organization, billing account, `units` folder) comes from its inputs. Main's
  lookup of the seed project during Plan goes.
- **Kept names, no random suffix:** every kept object's name comes from an input or config;
  stage 0 has no `random_string`. Keys and the bucket keep `prevent_destroy`.
- **Tests with stand-in providers:** the stage's planned grants are tested with OpenTofu's
  `tofu test` and `mock_provider`, run by the Go behaviour suite; nothing calls Google Cloud.
- **Not applied, not adopted:** nothing is imported in this change (that is request 6). The
  stage is built and tested only, and applied to nothing; it is not to be planned or applied
  against the live organization or main's stage 0 state until adoption lands.
- Not carried over from main: the `roots:` read-only entries, the read-only grants on the
  bucket's settings, a first state and the lock, the `plan` environment's key ring viewer role,
  its signer role on the read-only App's key and its `gandi-read` access, stage 1's read-only
  access to the handed-on values, the `data "google_project"` lookup, `random_string` key names,
  the `tackler-root` label (now `tackler-stage`), and `imports.tf`.
- Out of scope, later changes: 5b (Plan stops when a stage asks to adopt an object, point 6)
  and 5c (the bootstrap program's minimal access and its preview, point 7, and its fake).

## Capabilities

### New Capabilities

- `stage-access`: who may do what in Google Cloud, as stage 0 grants it: the read-only and
  read-write identities, the `plan` environment, approved runs, and the configuration that may
  not widen a read-only identity. Requirements: "A read-only identity reaches only its own
  stage's state", "Only stage 2's read-only identity reads the values stage 1 hands on", "The
  plan environment can act only as the read-only identities", "Only approved runs act as a
  read-write identity, sign with an App's key or read a Gandi token", "Read-write identities
  keep main's access", "The configuration cannot widen a read-only identity".
- `stage-code`: rules every stage's code follows, checked with stand-in providers: "A stage
  reads nothing live while it is planned", "Kept objects are named from inputs, never anew",
  "Permanent objects can't be destroyed by a plan", "A stage's access is tested without Google
  Cloud".

### Modified Capabilities

None. `stage-plan`, `plan-run` and `stage-apply` already assume exactly this access; their
requirements don't change.

## Impact

- New: `tofu/0-bootstrap/` (`versions.tf`, `variables.tf`, `locals.tf`, `seed.tf`, `access.tf`,
  `tests/*.tftest.hcl`), `config/gcp/org.yaml` (only `approver_github_id` and `stages:`), a Go
  behaviour test `tests/behaviour/stages/` that runs `tofu test` on each stage.
- Dependency: provider `hashicorp/google`, pinned exactly (main: 8.12.0; checked against the
  registry when implemented). CI's behaviour step already has OpenTofu 1.13.11 on PATH;
  `tofu init` there downloads the provider from the registry (no credential).
- `stage plan-run` will now find a `tofu/0-bootstrap/` directory. Nothing feeds stage 0's inputs
  from repository variables yet, and its state under the rebuild does not exist; wiring the
  inputs and the cut-over from main's state belong to request 6.
- Docs: `docs/design.md` (new "Access" and "Stage 0" sections), `docs/owner-review.md`,
  `CLAUDE.md` (layout and commands).
