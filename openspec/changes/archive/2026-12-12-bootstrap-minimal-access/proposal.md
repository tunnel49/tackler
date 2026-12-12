# Proposal

## Why

Change 5a (`stage-0-access`) made stage 0's planned grants minimal, but its grants are
additive: applying stage 0 removes nothing. An organization set up from main still gives the
first stage's read-only identity, `tackler-bootstrap-ro`, thirteen viewer roles on the seed
project, the organization and the billing account, and grants to create a first state and use
the lock; and it still lets the `plan` environment list the key ring, sign with the read-only
App's key and read `gandi-read`. While those grants exist, a mistake in stage 0's code can read
live objects in Plan unnoticed. The one-time bootstrap program is the run, made by a person with
the organization's power, that may change access outside any stage's state, so it is where
those grants are taken away. This change is change request 5, point 7 and the bootstrap half of
point 8 (split as 5c; 5a landed, 5b is Plan refusing adoption).

## What Changes

- New command `gcp-bootstrap` (main's name), run by hand by an organization admin in Cloud
  Shell, with a read-only preview (`PLAN=1`, main's switch). In this change it does only the
  access part of point 7, for the first stage's read-only identity and the `plan` environment:
  - **`tackler-bootstrap-ro` ends up with exactly stage 0's minimal access** (stage-access, as
    5a plans it): read the objects under `0-bootstrap/` in the state bucket (plus listing object
    names) and encrypt and decrypt with stage 0's state key. Anything else that names it on the
    seed project, the organization, the billing account, the key ring and its keys, the bucket,
    the Gandi secrets and its own account is removed: main's viewer roles, its first-state and
    lock grants.
  - **The `plan` environment ends up able to act as `tackler-bootstrap-ro`** and holding nothing
    on those objects: main's key ring viewer role, its signer role on the read-only App's key
    and its access to `gandi-read` are removed. Its right to act as the other two read-only
    identities is left alone (stage 0 grants it).
  - Everything else is left alone: other identities, approved runs, the read-write identities
    and every other principal.
  - **Preview:** with `PLAN=1` the program reads the same and prints every grant it would add
    and remove, and changes nothing.
  - It creates nothing and stops, changing nothing, when a kept object it needs (the seed
    project, the key ring, stage 0's state key, the state bucket, `tackler-bootstrap-ro`) can't
    be found, or when a read fails.
- **Tested without Google Cloud:** behaviour tests run the built program against the fake
  `gcloud` (`internal/testsupport/fakecli`); no test holds a credential or calls Google.
- Left for later changes (recorded in design.md and docs/owner-review.md): the rest of main's
  bootstrap program (APIs, identity pool and provider, creating the ring, key, bucket, folder and
  accounts, the read-write identity's grants, org policies, printing the repository variables),
  and removing main's extra grants of the other two read-only identities (first-state and lock
  grants, `resman-ro`'s `outputs/` read and its `units` folder roles), which stay on the owner's
  cut-over list.

## Capabilities

### New Capabilities

- `bootstrap-program`: what the one-time bootstrap program does to access in Google Cloud and
  how its preview behaves. Requirements: "The first stage's read-only identity ends with its
  stage access and no more", "The plan environment ends able to act as the first stage's
  read-only identity and holding nothing else", "The bootstrap program leaves other access
  alone", "The preview shows the changes and makes none", "The bootstrap program stops rather
  than guess", "The bootstrap program is tested without Google Cloud".

### Modified Capabilities

None. `stage-access` already states the access the bootstrap program converges to; its
requirements don't change.

## Impact

- New: `cmd/gcp-bootstrap/` (thin), `internal/bootstrap/` (logic, unit tests), gcloud calls
  through `internal/run`; behaviour tests in `tests/behaviour/gcp-bootstrap/` against the fake
  gcloud. Standard library only; no new dependency.
- How it is run changes from main: a shallow clone of the repository in Cloud Shell and
  `go run ./cmd/gcp-bootstrap`, instead of downloading one file (design.md Decision 1).
- Running it for real is a cut-over step for the owner: it removes grants main's own Plan
  needs, so it runs only once the rebuild's Plan replaces main's. Nothing runs it in this
  change; no workflow calls it.
- Docs: new `docs/bootstrap.md` (how to run it at the cut-over), `docs/design.md` (a "Bootstrap
  program" section), `docs/owner-review.md` ("Change 5c"), `CLAUDE.md` (commands).
