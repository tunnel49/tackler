# Proposal

## Why

The rebuild's first real run is the cut-over of the live Google Cloud organization, which main
set up and only part-applied. Main's three OpenTofu states can't be read by the rebuild (other
encryption names, other addresses, objects main's bootstrap program made outside any state,
objects the rebuild no longer manages), so the rebuild's first Plan would show false creates and
destroys, among them the folder holding the seed project. The owner decided (2026-12-12): "Cut
over but use a one off to take over old object/rewrite old state." This replaces the adopt mode of
Setup · Apply settled earlier for main's objects (tackler#48); Plan still refuses `import` blocks.

## What Changes

- A third job of `gcp-bootstrap`, `cutover`, run once by hand in Cloud Shell by an organization
  admin. It takes main's objects over by rewriting only the states, so the rebuild's normal
  Plan then shows only the real differences (mapping:
  `/mnt/project-files/tackler/cutover/mapping.md`).
- Per stage it moves main's entries to the rebuild's addresses, imports into stage 0's state the
  objects the rebuild declares that are live but in no state, keeps in the state the objects the
  rebuild doesn't manage, so the first Apply deletes them, visible in Plan (except the folder
  `foundation`, the organization policies and the administrator groups' grants, which leave the
  state and stay live), keeps in the state main's grants that the
  rebuild drops (the first stage 0 Apply removes them, visible in Plan), and refreshes stage 0's
  rewritten state against the live objects.
- Each state is written back to the same object, encrypted with the rebuild's encryption and the
  same key; main's state stays as the object's previous version. Missing states of `1-resman` and
  `2-workloads` are created empty. Each written state is read back.
- `PLAN=1` previews: per stage the moves, imports, removals from state, the objects the first
  Apply will create, the expected in-place changes and every replacement or destroy (flagged),
  then where each state will be written. It changes nothing. A run makes exactly the previewed
  changes, or stops.
- It refuses, changing nothing, when the first Plan would replace or destroy anything other than
  a grant, when a state key or an account the first Plan and Apply run as is missing or doubled
  (it never creates a Google object), when an address in main's state can't be placed, when a
  state is locked, unreadable or changed since the preview, or when the bucket keeps no previous
  versions.
- Picked up by running again; run again after it finished, it says so and changes nothing.
- Docs: `docs/bootstrap.md` (cut-over section with the order), `docs/design.md`,
  `docs/owner-review.md` (O-1 to O-6 as made), `CLAUDE.md`.

## Capabilities

### New Capabilities

- `cutover`: the one-off that takes over main's objects and rewrites main's states into the
  rebuild's layout: preview, refusals, the rewrite, the backup, pick-up.
  Added requirements: "The cut-over takes main's states over", "Live objects in no state are
  imported", "Objects the rebuild doesn't manage stay in the state to be deleted", "Objects that must stay live leave the state", "Grants the
  rebuild drops stay in the state", "Stage 0's rewritten state matches the live objects", "The
  cut-over changes only states", "The cut-over preview shows every change and makes none", "A run
  makes exactly the previewed changes", "A replacement or destroy other than a grant stops it",
  "Missing keys or accounts stop it", "A state that can't be taken over safely stops it",
  "Main's states are kept as previous versions", "The other stages' states are rewritten or
  started", "Every written state is read back", "A stopped cut-over is picked up", "The cut-over
  needs its settings and the pinned OpenTofu".

### Modified Capabilities

- `bootstrap-program`:
  - Modified: "The program's argument names its job" (adds `cutover`), "The bootstrap program is
    tested without Google Cloud" (every job, not both).

## Impact

- Code: `internal/bootstrap`, `cmd/gcp-bootstrap`; reuses the pinned-tofu download, settings,
  label lookups and the work directory `~/.tackler-bootstrap/<PROJECT>/`.
- Tests: `tests/behaviour/gcp-bootstrap/` against the fixture "set up from main", with fake
  `gcloud` and `tofu` (their scripted state lists and plans).
- Not touched: `tofu/*` stage code, `cmd/stage` (Plan keeps refusing `import` blocks), the
  workflows. Nothing is planned or applied for real; the live run is the operator's.
