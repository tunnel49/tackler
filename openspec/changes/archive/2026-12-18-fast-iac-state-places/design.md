## Context

FAST v61.0.0's `iac-0` dataset grants its state buckets per bucket and per managed folder:
`roles/storage.admin` to a stage's `-rw`, its organization custom role `storageViewer` to its
`-ro`. Tackler's old accounts use `objectUser`/`objectViewer` with prefix conditions on one
bucket. Tackler's custom roles live in the seed project (`tacklerKeyLister` and others).

## Goals / Non-Goals

**Goals:** FAST's state places for the `iac-org-*` and `iac-pf-*` accounts, additive, one Apply.

**Non-Goals:** the GitHub stage's place (its stage name isn't chosen, tackler#174); roles beyond
state; moving any state (tackler#173).

## Decisions

### Decision 1: FAST's roles, not Tackler's conditioned object roles

The places follow FAST's grants as they are: each place belongs to one stage (a bucket or a
managed folder), so no condition is needed to narrow it, and `storage.admin` there lets the
`-rw` account manage its own place as FAST intends. Alternative: `objectUser` (no setting or
policy changes). Rejected to stay with FAST; the difference would need its own record.

### Decision 2: `storageViewer` is a seed project role

FAST makes it on the organization; Tackler's custom roles are made in the seed project, where
stage 0's read-write identity already holds `roles/iam.roleAdmin`, and an organization role
would need a new organization grant (`roles/iam.organizationRoleAdmin`). The role is granted
only on buckets of the seed project, so its place doesn't change what it allows. Recorded in
`docs/fast.md`. Same ID and permissions as FAST's, so a later move is a rename of the role's
place only.

### Decision 3: Grants as separate resources

`google_storage_bucket_iam_member.iac` (the two buckets, keyed `<bucket> <account>`) and
`google_storage_managed_folder_iam_member.iac` (keyed by account), with the managed folder as
`google_storage_managed_folder.stage["2-project-factory"]`, keyed by stage directory so later
stages add an entry. Both grant resources join design.md Decision 6's address list in the stage
tests.

## Risks / Trade-offs

- [The gcs backend lists objects at init; a managed folder grant must allow listing under its
  prefix] → GCS authorises a list whose prefix is inside a managed folder against that folder's
  policy; checked for real when the project factory moves its state (tackler#173), which can
  add a bucket-level list grant if needed.
