## Why

The first real Setup · Plan after the cut-over stopped at `tofu init` for stage 0:
`tackler-bootstrap-ro` lacks `storage.objects.list` on the state bucket. OpenTofu's gcs backend
lists the bucket's object names at init (to find workspaces), so a read-only identity that can
read only its own state object can't start a plan. The owner review accepted dropping the
listing clause on exactly this condition: if init needs listing, the first real Plan fails and
the clause comes back.

## What Changes

- Stage 0 gives each read-only identity's read of its own stage's prefix the same bucket-level
  clause the read-write identities have (`resource.type == "storage.googleapis.com/Bucket"`),
  so it may list the bucket's object names. `roles/storage.objectViewer` holds no bucket
  setting, so it still can't read the bucket's settings, and it still reads, creates, replaces
  and deletes no other object.
- The access sweep of the bootstrap program treats that read, with the clause, as the minimal
  access: it no longer removes main's read of a prefix that also lists the bucket, and gives it
  where it is missing.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-access`: a read-only identity may list the state bucket's object names.
- `bootstrap-program`: the access sweep keeps and gives that listing.

## Impact

`tofu/0-bootstrap/access.tf` (`google_storage_bucket_iam_member.state`), `internal/bootstrap`
(the read-only prefix condition), stage 0's tests and the sweep's behaviour tests,
`docs/design.md`, `docs/owner-review.md`. Live: the next stage 0 Apply replaces the three
read-only prefix grants (a condition change replaces an IAM member).
