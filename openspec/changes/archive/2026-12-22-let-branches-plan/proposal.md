## Why

A plan made on a pull request's branch can be applied after the merge (Apply accepts a plan of the
same files since tackler#206), but no branch can plan: Google Cloud accepts only `main`'s runs.
Issue: tackler#307, a Task of tackler#205.

## What Changes

- Stage 0's identity provider also accepts this repository's runs on any other branch, in the
  environment `plan` only. They get what Plan has on `main`: the read-only identities, the lists of
  the ring's keys and the seed project's buckets, and nothing else.
- Every other environment still needs `main`; approved runs are unchanged.

What it opens: code on a branch, before anyone has reviewed it, can read every stage's state,
decrypted. Only those who can push a branch to this repository can do that. A pull request's own
run (`refs/pull/<n>/merge`) stays refused, a fork's among them.

Not here: Plan still runs only on `main` (tackler#309), and Apply still takes only `main`'s Plan
runs (tackler#308).

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `stage-access`: adds "The plan environment signs in from any branch"; modifies "Only approved
  runs act as a read-write identity, sign with an App's key or read a Gandi token" (its scenario on
  `main` now leaves out the environment `plan`).

## Impact

`tofu/0-org-setup/` (the identity provider's condition), its stage tests, `docs/design.md`,
`docs/owner-review.md`. Stage 0 needs an Apply after the merge.
