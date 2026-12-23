## Why

Every stage's state is in FAST's buckets and no account is granted anything on the old state
bucket (tackler#303), but the bucket still holds the old states, their earlier versions and
`outputs/1-resman.json`. Issue: tackler#311, a step of tackler#176.

## What Changes

- The old state bucket gets two lifecycle rules: a file is deleted 7 days after it was written and
  stays as an older version; an older version is deleted for good after 30 days. Those 30 days are
  the kept copy.
- FAST's state buckets get no such rule.

## Capabilities

### New Capabilities

### Modified Capabilities
- `stage-code`: the old state bucket empties itself.

## Impact

`tofu/0-org-setup/seed.tf`, a stage test, docs. Apply changes one bucket in place; Google Cloud
then deletes the files on its own schedule, for good about 37 days after the last was written.
Left for later steps of tackler#176: the bucket itself, whose name Plan, Apply and the bootstrap
program still take, and stage 1's state key.
