# Proposal

## Why

Plan now runs as each stage's read-only identity, which (after change 5a) can read nothing but its
own state. An OpenTofu `import` block for an object that is not yet in the state makes `tofu plan`
read that live object even with refresh off (checked with OpenTofu 1.13.11), so a stage whose code
asks to adopt something would either read a live object during Plan, which change request 5
(points 5 and 6) forbids, or fail with a provider permission error that says nothing about why.
Adoption is the job of a separate approved run that reads the live objects (request 6, not built);
this change makes Plan stop before OpenTofu tries, and say so. It is change request 5's point 6,
split as 5b (5a, stage 0's access, is merged; 5c, the bootstrap program, comes later).

## What Changes

- **Plan refuses a stage whose code adopts an object not yet in its state.** Before `tofu plan`
  is called, `stage plan <stage>` (and so `stage plan-run` for each stage it reaches) finds the
  `import` blocks in the stage's code; for each, it checks against the stage's state (read with
  the read-only access Plan already uses, and nothing live) whether the object is already there.
  When any is not, Plan stops: it names the stage and the objects, says the stage needs an
  approved run that reads the live objects, calls no `tofu plan`, and leaves no saved plan, no
  outputs and nothing sealed. An `import` block for an object already in the state is inert, as
  OpenTofu treats it, and does not stop Plan.
- **An adoption Plan can't check is refused too.** An `import` block whose target is not written
  as one literal address (`for_each`, or an expression in `to`) can't be checked without
  evaluating the code against live data, so Plan stops for it with a message that says to name
  each object in its own block.
- **A plan that adopts anyway is never kept.** If OpenTofu's saved plan still shows an object
  being imported, Plan stops with the same message and discards it, so nothing that adopts can be
  sealed for Apply.
- **Apply adopts nothing either.** `stage apply <stage>` stops, before applying and before any
  write access is obtained, when the approved plan or its own new plan imports an object, and
  says that adopting needs the approved run that reads the live objects. The comparison of plans
  no longer lists "import" among the changes two plans may agree on.
- Not in this change: the approved run that adopts (request 6), the bootstrap program (5c), any
  `import` block in stage code (stage 0 has none), and any change to the read-only grants.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-plan`: ADDED requirement "A stage that would adopt an object is not planned"
  (scenarios: "The code adopts an object not yet in the state", "Every object to adopt is named",
  "An object already in the state is not adopted again", "Import blocks in every kind of code file
  count", "A commented-out import block does not count", "The state can't be read for the
  check"); ADDED requirement "An adoption Plan can't check is refused" (scenarios "An import
  block with for_each or a computed address", "A code file Plan can't read"); ADDED requirement
  "A saved plan that adopts is never kept" (scenario "A saved plan that adopts is not kept").
- `plan-run`: MODIFIED requirement "A stage that can't be planned fails the run" (adds scenario
  "A reached stage would adopt an object"); ADDED requirement "An adoption in a stage not
  reached does not stop the run" (scenario "A later stage's adoption waits for that stage").
- `stage-apply`: ADDED requirement "Apply adopts nothing" (scenarios: "The new plan adopts an
  object", "The approved plan adopts an object", "Stage 2 gets no write access for a plan that
  adopts"); MODIFIED requirement "Plans that propose the same changes agree" (no longer lists
  import among the changes two plans may agree on; scenarios unchanged).

## Impact

- Code: `internal/stage` (the stage plan before `tofu plan`: find `import` blocks in the stage
  directory's `.tf`, `.tf.json`, `.tofu` and `.tofu.json` files, read the state's addresses with
  `tofu show -json` only when there are any, check the saved plan for imports; Apply's check of
  both plans before comparing). `cmd/stage` unchanged. Standard library only.
- Tests: behaviour tests in `tests/behaviour/stage/` with the fake `tofu` and `gcloud`; unit
  tests next to the code for the block finder and address parsing.
- Workflows, stage code, config and grants: unchanged.
- Docs: `docs/design.md` (Plan, Plan run and Apply sections), `docs/owner-review.md` (a "Change
  5b" section), `CLAUDE.md` (the command's description).
