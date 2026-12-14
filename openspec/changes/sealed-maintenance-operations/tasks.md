## 1. Operations (spec plan-run, "Maintenance operations are read and checked before anything is called")

- [x] 1.1 Scenario "Operations one per line or separated by semicolons": the four kinds read, blank ones ignored, canonical form
- [x] 1.2 Scenario "A malformed operation": each malformed case refused, quoted
- [x] 1.3 Scenario "One address, one operation"
- [ ] 1.5 Scenario "A malformed operation": forget of an instance key (found checking the blocks against OpenTofu 1.13)
- [x] 1.4 The run-only code: `import`, `removed` (destroy = false) and `moved` blocks; untaint gives none

## 2. Plan run (spec plan-run, stage-plan)

- [x] 2.1 Scenario "Operations without a stage"
- [x] 2.2 Scenario "A malformed operation" (the run stops before any call)
- [x] 2.3 Scenario "An earlier stage has changes"
- [x] 2.4 Scenario "Untaint of an object not in the state or not tainted"
- [x] 2.5 Scenario "Untaint is planned on a copy of the state"
- [x] 2.6 Scenario "The plan of the operations is the one sealed"
- [x] 2.7 Scenario "The record holds the operations" (with plan-id open's `operations=`)
- [x] 2.8 Scenario "Operations are sealed without other changes"
- [x] 2.9 Scenario "Other operations give another plan ID"
- [x] 2.10 Scenario "The operations on the run page"
- [x] 2.11 Scenario "Import of an object in the state or not in the code"
- [x] 2.12 Scenario "An import operation's import is kept" (stage-plan)
- [x] 2.13 Scenario "A plan that imports more than the import operations is not kept"
- [x] 2.14 Scenario "Forget of an object not in the state or still in the code"
- [x] 2.15 Scenario "Move between the wrong addresses"
- [x] 2.16 Scenario "Operations one per line or separated by semicolons" (the run seals three)
- [x] 2.17 Scenario "Later stages are not used"
- [x] 2.18 Scenario "The code adopts an object not yet in the state": the message names the import operation
- [x] 2.20 Upstream errors (spec upstream-errors): the copy's init, untaint or plan fails, and its message is in the log
- [x] 2.21 Scenario "Operations without a stage": operations that are all blank count as none
- [x] 2.22 The copy is planned with the run-only blocks and a local backend (design.md Decision 3)
- [x] 2.19 Scenario "Plan seals the untaint and a plan without the replace" (stage 2, the production case)

## 3. plan-id (spec plan-id)

- [x] 3.1 Scenario "Outputs of an opened plan" and "A stage 2 plan's modules": `operations=` empty
- [x] 3.2 Scenario "The operations of an opened plan"
- [x] 3.3 Scenario "A malformed operation in the record"

## 4. Apply (spec stage-apply)

- [x] 4.1 Scenario "Malformed operations stop Apply"
- [x] 4.2 Scenario "Untaint is done with the read-write access before the new plan"
- [x] 4.3 Scenario "Operations are checked again against the live state"
- [x] 4.4 Scenario "A failed untaint stops Apply with OpenTofu's message"
- [x] 4.5 Scenario "Plans that differ after an untaint"
- [x] 4.6 Scenario "A sealed import operation is applied"
- [x] 4.7 Scenario "The new plan adopts an object": the message names the import operation
- [x] 4.9 Upstream errors (spec upstream-errors): the live state can't be shown, and OpenTofu's message is in the log
- [x] 4.10 The run-only blocks are written for the new plan and none is left (design.md Decision 6)
- [x] 4.8 Scenario "Stage 2's tainted sign-in service is untainted and applied" (the production case)

## 5. Workflows

- [x] 5.1 Scenario "The workflow has no inputs and no conditions": the two optional inputs
- [x] 5.2 Scenario "The maintenance inputs never reach a shell line"
- [x] 5.3 Scenario "Apply is told the stage by the opened plan": `OPERATIONS` from the output `operations`

## 6. Documentation

- [x] 6.1 Update CLAUDE.md, docs/design.md, docs/bootstrap.md ("Maintenance operations", the tainted service) and docs/owner-review.md
