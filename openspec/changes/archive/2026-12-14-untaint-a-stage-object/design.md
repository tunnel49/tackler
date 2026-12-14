## Context

A create that fails after the object exists leaves it tainted in the stage's state (tackler#132:
`google_cloud_run_v2_service.tackler` in stage `2-workloads`). Plan then proposes a replace,
which the provider refuses for an object with deletion protection. `tofu untaint` clears the
taint and touches nothing live. It needs the stage's state, so it needs the stage's read-write
access and key, as Apply has them.

## Goals / Non-Goals

**Goals:** one approver-started run that clears one taint in one stage and changes nothing else;
the same access, key lookup and encryption as Apply; refuse anything but a tainted object in the
state before any write.

**Non-Goals:** removing objects from a state, adopting objects (tackler#48), several addresses
in one run.

## Decisions

### Decision 1: The untaint run is an approved run of environment `apply`

The identity provider's `approved` attribute (stage 0, `locals.tf`) names a run approved for its
environment only when its workflow is the one named after the environment (`apply.yaml` for
`apply`). A run of `untaint.yaml` in environment `apply` would get `none` and could not act as a
read-write identity. The mapping is widened so that a run of `untaint.yaml` on main in
environment `apply` counts as approved for `apply`, under the same checks (the approver, the
first attempt, a manual run, no reusable workflow).

Alternative considered: an environment `untaint` with its own grants (each read-write identity's
impersonation and the key listing). It would give the untaint run less than an Apply run has
(no App key, no Gandi token), but needs a new GitHub environment set up by hand and four more
grants in stage 0. tackler#132 asks for environment `apply`, and the untaint run is as trusted as
Apply (the approver's own first attempt of a reviewed workflow on main), so the mapping is
widened instead. The workflow uses none of Apply's other grants. Stage 0 is planned and applied
once before the first untaint run.

### Decision 2: The calls

In order, after the settings, the stage and the address are checked:

1. The key ring is listed with the job's own sign-in and the stage's key found by its label
   (as Apply).
2. `gcloud auth print-access-token --impersonate-service-account=tackler-<name>-rw@<seed>…`;
   the token is masked.
3. `gcloud storage objects describe gs://<bucket>/<stage>/default.tfstate` with that account: a
   missing state stops before `tofu init`, whose gcs backend would write an empty state.
4. `tofu init -input=false -no-color -lock=false -backend-config=bucket=<bucket>
   -backend-config=prefix=<stage>` in `tofu/<stage>/`, as Plan's. Init installs the stage's
   providers, so stage 2 needs Tackler's provider from the mirror: the workflow runs
   `build-provider` first. Init needs no variable, so the stage gets none of its declared
   settings (and no `SIGNIN_IMAGE`: the image isn't built).
5. `tofu show -json` (the state; captured, never printed): the address must be a managed object
   of the state with `"tainted": true`.
6. `tofu untaint -no-color <address>`, which takes the state lock. Its standard error is passed
   through; its standard output is not.

Every `tofu` call gets `TofuEnvironment` with the read-write token, the stage's encryption and
`none` for each module token, and none of the stage table's inputs.

### Decision 3: The address

The address is an argument after the stage; the workflow passes it through `env:` and quotes it
in the shell line. An argument starting with `-` is a usage error (exit 2), as Apply's stage. The
address must be one literal resource address, as `import` blocks' `to` (`LiteralAddress`), with
no whitespace.

## Risks / Trade-offs

- Untainting an object that is really broken hides a needed replace → the approver chooses the
  address after reading the failed Apply; the next Plan shows what is left.
- Untaint runs get Apply's other grants (Decision 1) → the workflow is on main, started only by
  the approver, and calls nothing but `stage untaint`.
