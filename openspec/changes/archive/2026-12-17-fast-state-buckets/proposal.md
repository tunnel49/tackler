## Why

Fabric FAST keeps state in three buckets (FAST v61.0.0, `iac-0`'s `buckets`): `iac-org-state`
for stage 0, `iac-stage-state` for later stages, and `iac-outputs` for the files stages hand on.
Tackler has one bucket with a prefix per stage (tackler#153, #172). Stages can only move into
the new buckets once they exist, so they come first, unused (expand first).

## What Changes

- Stage 0 makes the three buckets in the seed project, named `t49-` and six random characters
  (kept in its state, as the state keys' names), labelled `tackler-role=<FAST's name>`, with the
  state bucket's settings (location, versioning, uniform access, public access prevention) and
  `prevent_destroy`.
- No access on them yet and nothing uses them: FAST's `iac-*` accounts and their grants, and the
  managed folder per later stage, come in the next steps of #172.

## Capabilities

### Modified Capabilities

- `stage-code`: stage 0 makes FAST's three state buckets; their kept random names; they can't
  be destroyed by a plan.

## Impact

- `tofu/0-bootstrap/seed.tf`, stage 0's tests.
- Live: stage 0 adds three buckets and three random names (one Apply). Nothing else changes.
