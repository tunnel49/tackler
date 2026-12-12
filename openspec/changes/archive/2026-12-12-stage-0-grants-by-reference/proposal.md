# Proposal

## Why

Reviewing change `stage-0-access`, the owner decided two of its choices the other way
(design.md of `2026-12-12-stage-0-access`, Decisions 4 and 6a):

1. Stage 0's grants should name their members and objects by reference to the resources they
   name (`.email`, `.id`, `.name`), as main did, instead of strings built from the inputs with
   `depends_on` to keep the order.
2. Read-only identities should not be able to list the state bucket: the bucket-level clause
   (`resource.type == "storage.googleapis.com/Bucket"`) goes from their bucket grant.

## What Changes

- Every grant in `tofu/0-bootstrap/access.tf` that names a service account, key, key ring,
  bucket, secret or custom role of stage 0 takes it from that resource's attribute (as main
  did), and the `depends_on` kept only for order goes. Who gets what does not change. Grants on
  objects that are not in stage 0 (the seed project, the organization, the `units` folder, the
  billing account) and the identity pool's principals still come from inputs.
- The stage tests give the referenced attributes stand-in values (`mock_provider` defaults and
  `override_resource` values, in the same form the real provider returns), so the planned
  grants are still checked exactly. A mechanics test in `tofu/0-bootstrap/tests/` checks that
  grants follow the resources.
- **Read-only identities can't list the state bucket:** their bucket grants are limited to the
  objects under their own prefix (and, for stage 2, `outputs/`), with no bucket-level clause.
  Read-write identities keep listing, as on main.
- The bootstrap program's matching condition for `tackler-bootstrap-ro` still allows listing;
  it is changed in a later change of its own (design.md, Risks).
- Docs (`docs/design.md`, `CLAUDE.md`) describe grants by reference and the read-only
  identities without listing; the two entries in `docs/owner-review.md`'s "Replaced, each as a
  change of its own" list go once done.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-access`: Requirement "A read-only identity reaches only its own stage's state" is
  modified: a read-only identity can no longer list the object names in the state bucket
  (scenario "A read-only identity can't read the bucket's settings or another stage's state"
  loses its listing exception; new scenario "A read-only identity can't list the state
  bucket"). No requirement is added or removed. Grants by reference change no observable
  behaviour, so they need no spec change.

## Impact

- Code: `tofu/0-bootstrap/access.tf` (references, the read-only bucket condition),
  `tofu/0-bootstrap/locals.tf` (built names no longer needed by grants), a new mechanics test
  in `tofu/0-bootstrap/tests/`.
- Tests: every `.tftest.hcl` in `tests/behaviour/stages/0-bootstrap/` and
  `tofu/0-bootstrap/tests/` that reads a planned grant gets the stand-in values; the behaviour
  test of the bucket scenario and a new one for "can't list".
- Not touched here: `internal/bootstrap`, `cmd/gcp-bootstrap`, spec `bootstrap-program` (a later
  change). Nothing is planned or applied for real; stage 0 is still applied to nothing.
