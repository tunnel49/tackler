## 1. Rules and ci's track (spec state-maintenance)

- [x] 1.1 Scenario "A description in its place is accepted"; and "An import in a stage's maintenance.tf is accepted" with its description
- [x] 1.2 Scenario "A description in the wrong place or with the wrong name is refused": a module's `imports/`, no date, an impossible date, `.yaml`
- [x] 1.3 Scenario "A description not in the form is refused": not JSON, no `provider`, an extra key, a `to` that is not a literal resource address
- [x] 1.4 Scenario "An import block without a description"
- [x] 1.5 Scenario "A description without an import block": no block; the block in another stage
- [x] 1.6 Scenario "A description with another ID": another literal; `var.audit_id`
- [x] 1.7 Scenario "Two descriptions of one object"
- [x] 1.8 Scenario "The repository's stage code meets the rules" still passes
- [x] 1.9 Scenario "A pull request that adds an import block with its description" takes the maintenance track
- [x] 1.10 Scenario "A JSON file elsewhere is another file" takes the normal track
- [x] 1.11 Scenario "Added blocks pass" with the import's description
- [x] 1.12 Scenario "An added import block without its description is refused"
- [x] 1.13 Scenario "A changed description is refused"
- [x] 1.14 Scenario "An added description that breaks a rule is refused"
- [x] 1.15 Scenario "The added descriptions are listed": file, `to`, `id`; no attribute value
- [x] 1.16 Scenarios "A description in the wrong place or with the wrong name is refused" and "A description not in the form is refused", found at verify: a description or `imports/` that is a link, and a `to` or `id` with a control character (a line break would break out of the run pages' Markdown), are refused
- [x] 1.17 Scenario "A description not in the form" (stage-import), found at verify: a `to` with white space (a label like `good first issue`) is refused at the form check, saying such an address can't be imported this way (the seal's lists are separated by white space, so `plan-id open` would refuse the record later)
- [x] 1.18 Scenario "The added descriptions are listed", found at verify: the maintenance listing puts each path, address and ID in a code span a backtick can't break (`annotate.Span`, moved from `internal/stage`)

## 2. Plan: finding and checking descriptions (specs stage-import, stage-plan)

- [x] 2.1 Scenario "The code adopts an object not yet in the state" (stage-plan, modified): `no description` and `tofu/1-resman/imports/`
- [x] 2.2 Scenarios "Every object to adopt is named", "Import blocks in every kind of code file count" (modified wording) still pass
- [x] 2.3 Scenario "An import block with a computed ID": `"folders/${var.units_id}"`, `local.units_id`
- [x] 2.4 Scenario "A description not in the form": each case, before any call
- [x] 2.5 Scenario "A description without an import block": no block; a second description
- [x] 2.6 Scenario "A description that doesn't match its block"
- [x] 2.7 Scenario "Two descriptions of one object"
- [x] 2.8 Scenario "An import without a description" (stage-import): stage 2, no `sealed-plan/`
- [x] 2.9 Scenario "A reached stage would adopt an object" (plan-run, modified)
- [x] 2.10 Scenario "A missing or unknown attribute"
- [x] 2.11 Scenario "Another schema version"
- [x] 2.12 Scenario "A type the stage's providers don't have"
- [x] 2.13 Scenario "A type with a sensitive attribute is refused": no value shown
- [x] 2.14 Scenario "OpenTofu's error reaches Plan's log during an import": reading the schema fails; reading the state fails

## 3. Plan: the seeded copy (spec stage-import)

- [x] 3.1 Scenario "The plan is made against the seeded copy": the object as described, under the description's provider; the other object as in the state
- [x] 3.2 Scenario "The plan is made against the seeded copy": only stage 2's read-only access, only `key-2`
- [x] 3.3 Scenario "An object inside a module, with an index": module path; a key joining an existing `for_each` resource
- [x] 3.4 Scenario "The stage's state is left as it was by an import"; and "No writing command is called" (stage-plan, modified)
- [x] 3.5 Scenario "The copy is removed when an import run stops"
- [x] 3.6 Scenario "OpenTofu's error reaches Plan's log during an import": writing the copy fails; the plan against it fails
- [x] 3.7 Scenario "A saved plan made against the copy that still imports is not kept"
- [x] 3.8 Scenario "A description of an object already in the state is left alone"
- [x] 3.9 Scenario "An import with no other change is sealed" and "An import with its description is planned"
- [x] 3.10 Scenario "`stage plan` keeps the plan of an import alone"
- [x] 3.11 Scenario "The code's change to an imported object is planned and sealed"
- [x] 3.12 Scenario "An import in an earlier stage stops the run there"
- [x] 3.13 Scenario "Untaint and import in one stage"
- [x] 3.14 Scenario "The objects to import above the plan"
- [x] 3.15 Scenario "The import beside other changes"
- [x] 3.16 Scenario "No import list without objects to import"
- [x] 3.17 Scenario "Values are not shown by Plan": a run that succeeds; one that stops on a missing attribute

## 4. The seal and plan-id (specs stage-import, plan-id)

- [x] 4.1 Scenario "The record lists the imports": `plan-id open` reports `imports=google_cloud_run_v2_service.tackler`
- [x] 4.2 Scenario "A run without imports seals an empty list"
- [x] 4.3 Scenario "The plan ID covers the descriptions": a byte changed; the file renamed
- [x] 4.4 Scenarios "Outputs of an opened plan", "A stage 2 plan's modules", "An opened plan's objects to untaint": `imports=` added to the exact lines
- [x] 4.5 Scenario "An opened plan's objects to import"
- [x] 4.6 Scenario "A record with a malformed import list is refused": no list; not a list of objects; a `data.` address; an address twice
- [x] 4.7 Scenario "A description that changed since the plan is refused": a byte changed; the file missing; nothing output or placed
- [x] 4.8 Scenario "A refused open names no object to import"

## 5. Apply (specs stage-import, stage-apply)

- [x] 5.1 Scenario "Apply's import list is malformed"
- [x] 5.2 Scenario "An object to import without its block or description"
- [x] 5.3 Scenario "A live object that matches is imported" and "Import only, no other change"
- [x] 5.4 Scenario "The objects are imported with the apply": `fresh.tfplan` once, read-write access, `key-2`, no other write; `Imported:` on the run page
- [x] 5.5 Scenario "Stage 2 imports an existing service with read credentials only" (the production-like case)
- [x] 5.6 Scenario "Import in a stage without module credentials"
- [x] 5.7 Scenario "The new plan imports an object not sealed"
- [x] 5.8 Scenario "A sealed import the new plan doesn't make"
- [x] 5.9 Scenario "The approved plan imports an object"
- [x] 5.10 Scenarios of "Apply adopts only the sealed imports" (stage-apply, renamed): `needs a description`; the approved plan; stage 2 gets no write access
- [x] 5.11 Scenario "Apply without objects to import refuses an import"
- [x] 5.12 Scenario "A live object that differs from its description": names, run page, no value, no write token, tokens revoked
- [x] 5.13 Scenario "An attribute the live object has and the description doesn't"
- [x] 5.14 Scenario "Null and empty are different"
- [x] 5.15 Scenario "Another provider"
- [x] 5.15a Scenario "Untaint and import in one stage at Apply" (the untaint is written first; documented in proposal, design and owner-review)
- [x] 5.16 Scenario "Import with a change the approver saw"
- [x] 5.17 Scenario "Import with a change the approver didn't see"
- [x] 5.18 Scenario "A sealed import agrees with the import that makes it" (stage-apply, modified)
- [x] 5.19 Scenario "The object to import doesn't exist"
- [x] 5.20 Scenario "The apply that imports fails"
- [x] 5.21 Scenario "Values are not shown by Apply": success; a live object that differs
- [x] 5.22 Every other scenario of `stage-apply` and `stage-untaint` still passes unchanged (no import given)

## 6. Workflow (spec stage-import)

- [x] 6.1 Scenario "The imports never reach a shell line"
- [x] 6.2 Scenario "Apply is told the objects to import by the opened plan"

## 7. Real OpenTofu (spec stage-import)

- [x] 7.1 Scenario "A seeded label plans as the created one": `liveStage` with Tackler's provider against the fake GitHub API, seeded with Plan's own seeding

## 8. Documentation

- [x] 8.1 Update CLAUDE.md (descriptions in `tofu/<stage>/imports/`, Plan's seeded copy, `plan-id open`'s `imports` output, Apply's checks and `IMPORTS`, the rules and maintenance track with descriptions), docs/design.md (Decisions 1 to 5) and docs/bootstrap.md "Maintain the state" (how to import: the block and its description, with the resource's code in a normal pull request when it is new; what a description holds and that it must be complete and hold no sensitive type; reading the listed imports on Plan's run page; what to do when Apply says the live object differs); check with `openspec validate --all --strict` and a read-through
- [x] 8.2 Add an entry to docs/owner-review.md for change `import-declared-state`: the description's form and place and pairing by address (design.md Decision 1); types with a sensitive attribute refused; the `provider` given in the description and checked at Apply; the schema check at Plan (Decision 3); `plan-id open` checking the descriptions' hashes (Decision 4); null and empty compared as different (Decision 5); and, under "To check on the first real run", that a seeded state plans with `hashicorp/google` as the imported object does
