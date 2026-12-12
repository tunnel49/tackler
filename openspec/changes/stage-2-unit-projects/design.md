## Context

See proposal.md (Why). Stage 2 today has Tackler's GitHub provider only; this change brings in
`hashicorp/google` and a data source reading `outputs/1-resman.json`, as stage 1 reads stage 0's
object. Main makes the random part of a project ID with `hashicorp/random`'s `random_string`.

## Goals / Non-Goals

**Goals:** the rules a first project follows (spec `unit-projects`), with the labels part and
Apply's per-module credentials unchanged.

**Non-Goals:** adding a real project (the owner's to add); adopting existing projects (tackler
issue 48); IAM inside projects.

## Decisions

### 1. The random ID comes from OpenTofu itself, not from `hashicorp/random`

The six characters are made by a built-in `terraform_data` object whose input is taken from
`uuid()` and then ignored for changes, so the value is made once at the first apply and kept in
stage 2's state (checked by hand with tofu 1.13: a second plan shows no change).

- Over `random_string` (main): no third provider in stage 2, so nothing more to pin, lock, mirror
  for local runs or carry in the sealed plan; the registry is not reachable locally, and the local
  mirror holds `hashicorp/google` only.
- Cost: the characters are hexadecimal (`[0-9a-f]`, about 16.7 million IDs) instead of main's
  `[a-z0-9]`; still within the spec's "lowercase letters or digits". A taken ID makes Google
  refuse the create, and the kept value would then need its `terraform_data` replaced by hand
  (`-replace`), as main's `random_string` would.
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

## Risks / Trade-offs

- Redoing stage 2's state loses the random IDs → from the first real project on, that needs the
  adopt mode (issue 48); noted in docs.
- Stage 2's labels tests now need a stand-in Google provider and a handed-on value → the harness
  gives them one; the labels scenarios themselves don't change.
- Owner review: the stop on a missing `outputs/1-resman.json` and the named warning are new
  compared with main; the hexadecimal ID alphabet departs from main.
