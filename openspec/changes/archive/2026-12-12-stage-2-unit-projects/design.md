## Context

See proposal.md (Why). Stage 2 today has Tackler's GitHub provider only; this change brings in
`hashicorp/google`, `hashicorp/random` and a data source reading `outputs/1-resman.json`, as stage 1 reads stage 0's
object. Main makes the random part of a project ID with `hashicorp/random`'s `random_string`.

## Goals / Non-Goals

**Goals:** the rules a first project follows (spec `unit-projects`), with the labels part and
Apply's per-module credentials unchanged.

**Non-Goals:** adding a real project (the owner's to add); adopting existing projects (tackler
issue 48); IAM inside projects.

## Decisions

### 1. The random ID comes from `hashicorp/random`, as on main

The six characters are main's `random_string` (6, lowercase letters and digits, no special
characters), one per project, made at the first apply and kept in stage 2's state; the project's
`project_id` refers to it. `hashicorp/random` is pinned exactly to main's 3.9.1; the lock file
carries the OpenTofu registry's hashes for it (from the registry's metadata, as stage 0's lock
does for `hashicorp/google`). The local test mirror holds it too (container-local).

- Over a built-in `terraform_data` with `uuid()`: that would only give hexadecimal characters,
  departing from main's ID alphabet to avoid a provider; IDs are what is expensive to change.
- No live project exists on main, so there is no state to carry over.

### 2. A missing hand-on stops `stage plan`; a missing unit only warns

`stage plan 2-workloads` checks `outputs/1-resman.json` with stage 2's read-only access before
OpenTofu, like stage 1's check of stage 0's object: without it there is nothing to plan against.
A unit missing from that object is not an error: the rest of stage 2 (labels, other units) must
still be planned and applied, and the unit's projects come in the run after stage 1's Apply. The
plan names it in its output (a warning, not a failure), so it shows in the Plan run's summary.

### 3. Access is unchanged

`tackler-workloads-ro` and `-rw` already read every object under `outputs/` (spec stage-access,
main's grant), which covers `outputs/1-resman.json`; `-rw` already has its roles on each unit
folder and the billing account. Narrowing `-ro` to that one object is left out: it would change
stage 0, which the cut-over adopts as main left it.

### 4. One module per project, inside its unit's

`modules/unit` (one per unit, its folder and the checks of its entries) calls `modules/project`
once per project entry: its random ID, the project and its APIs. A rename then needs one `moved`
block for the entry (`module.unit["<unit>"].module.project["<old>"]` to `["<new>"]`), which
moves all three; with the three resources keyed by name in `modules/unit`, a rename would need a
block for each (the ID's forgotten, the project would be replaced, which `prevent_destroy`
refuses).

- Over one flat `module "project"` at the top, keyed `<unit>/<name>`: the unit's folder and the
  checks naming the unit stay with the unit. The cost is test-side: OpenTofu 1.13's `tofu test`
  gives an apply run's assertions a nested module's outputs as unknown, so a scenario reads
  them in a plan run after the apply.

## Risks / Trade-offs

- Redoing stage 2's state loses the random IDs → from the first real project on, that needs the
  adopt mode (issue 48); noted in docs.
- Stage 2's labels tests now need a stand-in Google provider and a handed-on value → the harness
  gives them one; the labels scenarios themselves don't change.
- Owner review: the stop on a missing `outputs/1-resman.json` and the named warning are new
  compared with main.
