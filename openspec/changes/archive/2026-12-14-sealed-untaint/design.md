## Context

See proposal.md for why. Plan runs as each stage's read-only account, never writes a state and
plans with refresh off; Apply runs as the stage's read-write account, plans again against the live
objects and applies only when the plans agree (specs `plan-run`, `stage-plan`, `stage-apply`). A
taint lives only in the state, so an untaint changes the state and nothing live. Plan can't write
the real state (its account can't, and Plan must change nothing), yet the approver must see the
plan that the untaint leads to before approving it. An earlier, unsealed design (a Setup · Untaint
workflow with a stage 0 change, branch `untaint-workflow`) is superseded.

## Goals / Non-Goals

**Goals:** the untaint goes through Plan's seal and the approver's Apply like any change; Plan
shows the plan as it will be once the objects are untainted; Plan changes nothing; Apply untaints
only what was sealed.

**Non-Goals:** adopting objects (tackler#48); `import`/`moved`/`removed` (committed blocks in
`maintenance.tf` files, a later change); `stage plan <stage>` alone taking objects to untaint (only
the Plan run does); untainting in a stage after an earlier stage with changes.

## Decisions

### Decision 1: Plan plans against an untainted copy of the state, in a scratch copy of the stage

Verified by hand with OpenTofu 1.13.11 (the pinned version):

- `tofu state pull` in the stage's directory, initialised with its real backend, prints the state
  decrypted (plain JSON) even with `TF_ENCRYPTION` enforced. That one read serves both the check
  (each address is a managed object of the state, and its instance's `status` is `tainted`) and
  the copy. It is captured, never printed, and never written to disk in plain text.
- A scratch copy of the stage's directory (code, modules, `.terraform`, the lock file) with an
  override file that sets `backend "local"`, then `tofu init -reconfigure`, then `tofu state push`
  of the pulled JSON with the given instances' `"status": "tainted"` removed (given on standard
  input), writes that state encrypted under the same `TF_ENCRYPTION`.
- `tofu plan -refresh=false -lock=false -out=…` in the scratch copy works, and `tofu show -json` of
  that plan file works from the real stage directory initialised with its real backend.

The scratch copy sits beside the stage under `tofu/`, so the code's relative paths
(`../../config/...`) still resolve; it is removed at the end of the run whatever happens. The
plan file is placed as the stage's `plan.tfplan` and the stage is sealed from the real stage
directory as today (its lock file and `.terraform`, the record). Every call runs with the
stage's read-only access, key and settings, exactly as the stage's ordinary plan; the scratch
plan still needs the read-only token for the data sources that read what the earlier stage handed
on. When the scratch plan proposes nothing, the stage is still sealed (the untaint is the
change), so the "no changes" path that drops `plan.tfplan` is skipped for that stage. Exact flags
and names emerge in TDD.

Alternative rejected: Plan untainting the real state. Its read-only account can't, and Plan must
not change anything. Also rejected: a plan with `-refresh=true` that OpenTofu itself would show
without the taint (there is no plan option that ignores a taint; `-replace` works the other way).

### Decision 2: Apply untaints the real state before its new plan

After every check Apply makes today (settings, the key, the read-write access, which only the
approver's own first attempt gets, and the state generation equal to the planned one), and for
stage 2 after the module read credentials are obtained, Apply checks the addresses again against
the state (`tofu state pull`, as in Plan, never shown), runs `tofu untaint` once per address
(holding the state lock), then makes its new plan against the live objects and compares it with
the sealed one as today.

Alternative considered: plan first against a scratch untainted copy (as Plan does, but with
refresh on) and untaint only once the plans agree, right before applying. Not taken: the untaint
changes only the state, is exactly what the approver approved, and is reversible (`tofu taint`);
the alternative would refresh every live object twice (scratch plan, then the real plan, since
the applied plan must be made against the real state). Consequence: plans that disagree leave the
objects untainted; the message and run page say so and ask for a new Plan, which then plans
against the untainted state with no untaint inputs needed. This was decided without the owner,
so it is listed in `docs/owner-review.md`.

Getting the read credentials first keeps the "check everything that can fail first" rule: an
unavailable credential stops Apply with the state untouched.

### Decision 3: Inputs, settings, the record and the address form

- Plan workflow inputs (`workflow_dispatch` only): `untaint-stage`, a `choice` of `none`,
  `0-bootstrap`, `1-resman`, `2-workloads`, default `none` (GitHub preselects a choice's default,
  so `none` keeps a run started by hand ordinary); `untaint`, a `string`, default empty. On a push
  both are empty.
- They reach `stage plan-run` as `UNTAINT_STAGE` and `UNTAINT` through `env:`; the command treats
  `UNTAINT_STAGE` empty or `none` as no stage.
- The record (`plan-meta.json`) gains `untaint`, a list of strings, always present (empty when
  there is nothing to untaint); `plan-id open` refuses a record without it, as any malformed
  record. A seal made before this change can't be opened anyway: main has moved since.
- `plan-id open` writes the output `untaint`, the addresses separated by single spaces.
  apply.yaml passes it to `stage apply` as `UNTAINT` through `env:`; Plan's `UNTAINT_STAGE` is
  not Apply's concern (the stage is the sealed one).
- An address is one literal resource address, as an `import` block's `to` is checked today
  (`LiteralAddress`), and addresses are separated by white space. A resource whose index key
  holds a space can't be given; none of Tackler's keys do.

### Decision 4: An earlier stage with changes stops the run

When a stage before the one named has changes, the run stops with an error naming that stage and
seals nothing. Sealing the earlier stage instead (with a note that the untaint waits) was
rejected: an approver could apply it believing the untaint was in it. Apply the earlier stage
first, then run Plan again with the untaint inputs.

## Risks / Trade-offs

- [The decrypted state is held by the command] → it is only in memory and in OpenTofu's standard
  input; never printed, never written unencrypted; tests check that a value of the state appears
  in no output or file.
- [Plans disagree after Apply's untaint] → the run page and message say which objects were
  untainted and that the state changed; the next Plan, without untaint inputs, shows the plan
  against the untainted state (Decision 2).
- [A later `tofu untaint` fails after an earlier one succeeded] → Apply stops before planning,
  naming the objects already untainted and OpenTofu's error.
- [Untainting an object that is really broken hides a needed replace] → the approver names the
  addresses after reading the failed Apply, and sees Plan's result before approving.
- [The scratch copy is left behind by a killed runner] → it lives in the job's checkout only and
  never leaves the runner; the run removes it on every exit it controls.

## Migration Plan

No stage code or access change. Once merged: start Setup · Plan by hand with `untaint-stage`
`2-workloads` and `untaint` `google_cloud_run_v2_service.tackler`, read the run page, then start
Setup · Apply with its plan ID.
