## Why

An `import` block in a stage's `maintenance.tf` (spec `state-maintenance`) can't be used yet:
Plan refuses a stage whose code would adopt an object not in its state, and Apply refuses a plan
that imports (tackler#134, the part left open by #135). Plan stays state-only by design: it never
reads a live object, and its read-only identities can read only state. The owner's rule: if we
don't know what we are importing, we have no business importing it. So every import comes with a
complete description of the live object as it is now, committed beside the block, and the import
goes through the same seal and approval as any other change.

## What Changes

- An `import` block for an object not in the stage's state needs a **description**: a file
  committed in the same pull request, in the stage's `imports/` directory, holding the object's
  address, its import ID, the provider and the object's attributes exactly as OpenTofu's state
  would hold them. How the description is made (by hand, by a helper) is usage, not part of this
  change.
- Plan checks each needed description (present, well formed, matching its block, complete for
  the resource type as the provider's schema gives it, no sensitive attribute) and stops, sealing
  nothing, when one is missing, wrong, or has no import block. It then plans the stage against a
  copy of its state that holds the described objects (the sealed-untaint mechanism: a scratch
  copy beside the stage, refresh off), so the sealed plan shows exactly what the import leads to,
  including any change the code makes to the object, and holds no import. Plan still reads no
  live object and writes no state.
- A stage with objects to import has something to apply even when the code changes nothing else.
  The run page lists the objects Apply will import (address and ID) above the plan; the seal
  records them with each description's SHA-256, so the plan ID covers them; `plan-id open`
  checks the checkout's descriptions against the record and hands the addresses to Apply.
- Apply, after every existing check, plans against the live objects with the import blocks. It
  stops, changing nothing, when that plan imports anything not sealed or misses a sealed import,
  or when an imported object's live state differs from its description (names only, never
  values). Otherwise it compares with the sealed plan as today, the sealed imports counting as
  agreeing, and applies its own plan, which performs the imports. Nothing is written to the
  state before every check has passed, with one exception, as `sealed-untaint` decided: an
  untaint in the same stage is part of the approved plan and is written before the new plan, so
  a later stop (a live object that differs, say) says what was untainted and that nothing was
  imported.
- A maintenance pull request may also add description files (new files only); ci's rules check
  pairs every description with an import block and every import block with a description, and
  the maintenance run page lists the added descriptions.
- An import without a description is refused as before, now with a message that says a
  description is missing.

## Capabilities

### New Capabilities

- `stage-import`: adopting an existing object through a committed description. Requirements
  added: "Each object to import needs a description", "A description is complete for its
  resource type", "The stage is planned against a copy of its state that holds the described
  objects", "Plan changes no state when it plans an import", "Objects to import are something to
  apply", "The run page lists the objects to import", "The imports are sealed with the plan",
  "The sealed imports reach Apply only through the opened plan", "Apply checks the sealed imports
  before calling anything", "Apply's new plan imports exactly the sealed objects", "A live object
  must match its description", "A sealed import agrees with the new plan's import", "Apply
  imports by applying its own plan", "Descriptions and the state are never shown", "OpenTofu's
  own error reaches the log during an import", "The Apply workflow passes the sealed imports
  through the environment", "A described object plans as the object OpenTofu recorded".

### Modified Capabilities

- `stage-plan`: "A stage that would adopt an object is not planned" (renamed "A stage that would
  adopt an undescribed object is not planned": only an import without a description stops it);
  "An adoption Plan can't check is refused" (the block's `id` must be one literal string too);
  "Plan creates and changes nothing" (a stage with objects to import may pull its state and push
  it to its scratch copy only, and read the provider's schema).
- `stage-apply`: "Apply adopts nothing" (renamed "Apply adopts only the sealed imports");
  "Plans that propose the same changes agree" (a sealed import counts as agreeing).
- `plan-run`: "A stage that can't be planned fails the run" (the adoption case is an import
  without a description).
- `plan-id`: "An opened plan tells Apply its stage, state generation and modules and is laid over
  the checkout" (also the objects to import, after checking the checkout's descriptions).
- `state-maintenance`: added "Descriptions live only in a stage's imports directory", "Import
  blocks and descriptions come in pairs" and "A maintenance pull request adds descriptions only
  as new files"; modified "Import blocks only in a stage's own directory" (each with a description);
  "ci takes the maintenance track only for a pull request that changes only maintenance.tf
  files" (description files count); "A maintenance pull request only adds blocks" (and new
  description files); "A maintenance pull request's run page lists the blocks it adds" (and the
  descriptions).

## Impact

`internal/stage` (the description reader and checks, the seeded copy, the record's imports,
Apply's checks and comparison), `internal/planid` (the record's imports, the description check
at open), `internal/citrack` (descriptions in the rules and the maintenance track),
`.github/workflows/apply.yaml` (one more value from `plan-id open` to `stage apply`), their unit,
behaviour and workflow tests, a real-OpenTofu stage test with Tackler's provider, CLAUDE.md,
docs/design.md, docs/bootstrap.md ("Maintain the state") and docs/owner-review.md. No stage
code and no access change: Plan's read-only identities already read and encrypt the stage's
state, Apply's read-write identities already read live objects and write the state.
Tackler's `github_label` has no import (spec `github-provider`); importing a label needs that
first, in a change of its own.
