## Why

Stage 2's first Apply created the Cloud Run service `tackler`, then failed to read it back (403,
fixed by tackler#129). OpenTofu marked the object tainted, so every Plan of stage 2 now proposes
to replace it, and the google provider refuses that destroy (`deletion_protection` is true in the
tainted object's state). The live service is correct: clearing the taint is the fix. Plan reads
only the state, so deleting the service in the console would not change the plan, and changes by
hand aren't wanted. Any create that fails after the object exists leaves the same taint
(tackler#132).

## What Changes

- New command `stage untaint <stage> <address>`: for one stage and one resource address, as the
  stage's read-write identity with the stage's key found on the key ring by its label (as
  `stage apply` does), it checks that the address is in the stage's state and tainted, refusing
  otherwise before any write, then clears the taint. It changes nothing else: no plan, no
  apply, no GitHub credential, no image.
- New workflow `.github/workflows/untaint.yaml`, "Setup · Untaint": started by hand with the
  stage (a choice of the three) and the address; checks the operator, builds Tackler's provider
  (stage 2's initialisation installs it), signs in to Google in environment `apply` and runs
  `stage untaint`. It shares the concurrency group `tackler-state` with Plan and Apply.
- The identity provider also marks the approver's own first manual run of `untaint.yaml` on main
  in environment `apply` as approved for `apply`, so that it may act as the read-write
  identities (design.md, Decision 1).

## Capabilities

### New Capabilities

- `stage-untaint`: the command `stage untaint` and the Setup · Untaint workflow.

### Modified Capabilities

- `stage-access`: requirement "Only approved runs act as a read-write identity, sign with an
  App's key or read a Gandi token" — a run of `untaint.yaml` in environment `apply` counts as an
  approved run of `apply`; new scenario "An approved untaint run counts as an approved Apply run".

## Impact

`cmd/stage`, `internal/stage`, `.github/workflows/untaint.yaml`, `tofu/0-bootstrap/locals.tf`
(the `approved` mapping), stage 0's and the command's and workflow's tests, CLAUDE.md,
docs/design.md, docs/bootstrap.md. Stage 0 must be planned and applied before the first
Setup · Untaint run can act as a read-write identity. Regression case for tackler#128: the
production taint of `google_cloud_run_v2_service.tackler` in stage `2-workloads`.
