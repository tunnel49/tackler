## Why

Plan and Apply find a moving stage's state bucket by its `tackler-role` label (spec
`state-move`, tackler#173), listing the seed project's buckets with the job's own sign-in. Neither
the `plan` nor the `apply` environment may list buckets today, so the first stage move would stop.

## What Changes

- Stage 0 makes a custom role `tacklerBucketLister` in the seed project holding exactly
  `storage.buckets.list`, and grants it on the seed project to the `plan` environment and to
  approved runs of the `apply` environment, one member at a time.
- Nothing else changes: no object of a bucket, no bucket setting, no other environment.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-access`: the `plan` environment may also list the seed project's buckets ("The plan
  environment can act as the read-only identities and list the keys"); new requirement
  "Plan and Apply runs list the seed project's buckets".

## Impact

`tofu/0-bootstrap/seed.tf` (the role), `tofu/0-bootstrap/access.tf` (the grants), the stage tests.
Expected Plan after merge: stage 0 adds the role and two grants only.

FAST has no CI bucket listing: its CI is handed each stage's backend in a providers file, which
Tackler's `state-place.json` names by label instead (docs/fast.md).
