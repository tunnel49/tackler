## Why

Stage 2's first Apply created the Cloud Run service `google_cloud_run_v2_service.tackler`, then
failed to read it back. OpenTofu marked it tainted, so every Plan of stage 2 now seals a replace,
which the provider refuses (`deletion_protection` is true in the state). The live service is
right: it only needs untainting (tackler#132). tackler#132 describes an earlier, unsealed design
(a separate Setup · Untaint workflow acting as the read-write account, with a stage 0 change);
this change supersedes it. The owner wants the untaint to go through the same gate as every other
change: given to Plan, checked and sealed with the plan, and carried out by Apply only after the
approver starts Apply with the plan ID. No unsealed untaint run, no stage 0 change, no clicks in
the console.

## What Changes

- Setup · Plan, when started by hand, takes two optional inputs: the stage to untaint in (a
  choice of the stages) and the objects' addresses (one or more, separated by spaces). Without
  them Plan behaves exactly as today. The inputs never reach a shell line.
- `stage plan-run` checks those inputs before any call. It plans the stages before the named
  stage as today, and stops, sealing nothing, when one of them has changes (the untaint must
  wait until that stage is applied). On reaching the named stage it checks that each address is
  in the stage's state and tainted, then plans the stage against a copy of its state in which
  those objects are untainted, leaving the real state unchanged. The stage is sealed even when
  that plan has no other changes: the untaint is the change. The run page lists the objects Apply
  will untaint above the plan; the seal records them, so the plan ID covers them.
- `plan-id open` hands the sealed addresses to Apply with the stage and state generation, and
  refuses a record whose untaint list is malformed.
- `stage apply`, given addresses to untaint, checks after its existing checks that each is still
  in the state and tainted, untaints them, then plans against the live objects and compares with
  the sealed plan as today. If the plans disagree, nothing else is applied and the run page says
  the objects were untainted, so a new Plan is needed. Apply with no addresses behaves as today.
- Setup · Apply passes the opened plan's addresses to `stage apply`, and from nowhere else.

Not in this change: adopting objects (tackler#48), and `import`/`moved`/`removed` blocks in
`maintenance.tf` files (a later change).

## Capabilities

### New Capabilities

- `stage-untaint`: untainting objects of a stage as a sealed operation: Plan's untaint inputs and
  their checks, the plan against an untainted copy of the state, the seal and run page, the
  addresses handed on by `plan-id open`, and Apply's untaint before its new plan. Requirements
  added: "Plan takes objects to untaint as optional inputs", "The untaint inputs are checked
  before anything is called", "Stages before the named stage must have no changes", "Only
  tainted objects in the state are untainted", "The named stage is planned against an untainted
  copy of its state", "Plan changes no state when it plans an untaint", "The untaint is sealed
  with the plan", "The run page lists the objects to untaint", "The sealed objects reach Apply
  only through the opened plan", "Apply untaints only tainted objects it was given", "Apply
  untaints before its new plan", "Plans that disagree after an untaint say the state changed",
  "OpenTofu's own error reaches the log", "The Plan workflow passes the untaint inputs through
  the environment".

### Modified Capabilities

- `plan-run`: "Run the Plan with `stage plan-run`" (a run with objects to untaint stops at an
  earlier stage with changes); "Stages are planned in order and the run stops at the first with
  changes" (the named stage is planned against an untainted copy, and the run stops there);
  "The run page says what was planned and what comes next" (the named stage's section lists the
  objects to untaint); "Nothing is kept for Apply when there is nothing to apply" (an untaint
  alone is something to apply); "No setting changes which stages are planned or how" (except the untaint inputs); "The Plan
  workflow only runs the command" (two optional inputs when started by hand).
- `plan-id`: "An opened plan tells Apply its stage, state generation and modules and is laid over
  the checkout" (also the objects to untaint).
- `stage-apply`: "Plans that propose different changes stop Apply" (the untaint done before the
  comparison stays, and is said).

## Impact

`internal/stage` (plan-run's inputs, the untainted copy, Apply's untaint), `internal/planid` (the
record's untaint list), `.github/workflows/plan.yaml` (two optional inputs) and
`.github/workflows/apply.yaml` (one more value from `plan-id open` to `stage apply`), their unit,
behaviour and workflow tests, CLAUDE.md, docs/design.md, docs/bootstrap.md and
docs/owner-review.md. No stage code and no access change: Plan's read-only accounts already read
and encrypt with the stage's key, Apply's read-write accounts already write the state. Regression
case for tackler#128: the production taint of `google_cloud_run_v2_service.tackler` in stage
`2-workloads`.
