## Why

Some repairs of a stage's state can't be written as ordinary code changes: a Cloud Run service
left tainted by a failed Apply (production: `google_cloud_run_v2_service.tackler` in stage
`2-workloads`, which every Plan now proposes to replace), an object that already exists and must
be adopted (tackler#48), an object to drop from the state without destroying it, or one to
rename. Today Plan refuses any adoption and there is no way to untaint, forget or move without a
person running OpenTofu by hand with the stage's read-write account.

The owner wants these as sealed maintenance operations, approved the way every change is: a
Setup · Plan run that shows what they do and seals them with the plan, and a Setup · Apply run
started with that plan ID (tackler#132, folding in tackler#48). Nothing is committed for them and
nothing is left behind once they ran.

## What Changes

- Setup · Plan takes two optional inputs, `stage` and `operations` (one per line, or separated
  by `;`): `untaint <address>`, `import <address> <id>`, `forget <address>`,
  `move <from> <to>`. Empty inputs leave Plan exactly as it is.
- With operations, the Plan run plans the stages before the named stage as today and stops,
  sealing nothing, if one of them has changes. For the named stage it checks each operation
  against the stage's state and code, plans the stage with the operations (import, removed and
  moved blocks in a run-only file; untaint on a copy of the state on the runner), and seals the
  operations with that plan, even when it has no other changes. The run page lists the
  operations first.
- A plan's imports are kept when they are exactly the run's import operations; `import` blocks
  committed in the code are still refused as before.
- `plan-id open` reports the sealed operations (`operations=`); a record with a malformed
  operation is refused.
- Setup · Apply passes them to `stage apply`, which checks them again against the live state,
  untaints with the read-write access before planning again, plans with the same run-only
  blocks, and applies only when the new plan agrees with the sealed one. When they disagree after
  an untaint, it says that the untaint stays.

## Capabilities

### New Capabilities

### Modified Capabilities

- `plan-run`: MODIFIED "The Plan workflow only runs the command" (two optional inputs, passed
  only through the environment); ADDED requirements for reading and checking the operations,
  stopping at an earlier stage with changes, planning and sealing the operations, and the run
  page.
- `stage-plan`: MODIFIED "The plan never reads the objects Tackler manages" (an import
  operation's object is read), "A saved plan that adopts is never kept" (an import operation's
  import is kept) and "A stage that would adopt an object is not planned" (its message names the
  import operation).
- `stage-apply`: MODIFIED "Apply adopts nothing" (only the sealed import operations adopt) and
  "The Apply workflow only runs the commands" (passes the opened operations); ADDED "Apply
  carries out the sealed operations".
- `plan-id`: MODIFIED "An opened plan tells Apply its stage, state generation and modules and is
  laid over the checkout" (also its operations); ADDED "A record with a malformed operation is
  refused".

## Impact

New `internal/operations` (parse, conflicts, the run-only code); `internal/stage` (plan-run with
operations, Apply carrying them out, the read-write helper shared from the held
`untaint-workflow` branch, `StateObjects` with taint); `internal/planid` (record and output);
`.github/workflows/plan.yaml` and `apply.yaml`; `internal/testsupport/tofuplan` (a plan's prior
state). No change to stage code or to the Google Cloud roles: Plan's read-only identity only
reads, Apply's read-write identity already writes the state.
