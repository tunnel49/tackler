## 1. Plan: the untaint inputs (spec stage-untaint)

- [x] 1.1 Scenario "A run without untaint inputs is as before": inputs unset, both empty, and stage `none` with no addresses give the same calls, outputs, run page and seal
- [x] 1.2 Scenario "Unknown stage to untaint in": `3-nothing` and `resman`, no stage used, an earlier `sealed-plan/` removed
- [x] 1.3 Scenario "Not a resource address": `google_cloud_run_v2_service`, a `data.` address, `module.labels`, a `[*]` index, `-lock=false`
- [x] 1.4 Scenario "An address given twice"
- [x] 1.5 Scenario "A stage without addresses or addresses without a stage": stage alone; address with the stage unset, empty, `none`
- [x] 1.6 Scenario "The untaint inputs can't add lines to the log"

## 2. Plan: reaching the named stage (spec stage-untaint)

- [x] 2.1 Scenario "An earlier stage has changes": stops naming `1-resman`, stage 2 not used, no `sealed-plan/`
- [x] 2.2 Scenario "An address not in the state"
- [x] 2.3 Scenario "An object that isn't tainted"
- [x] 2.4 Scenario "Every refused address is named"
- [x] 2.5 Scenario "OpenTofu's own error reaches Plan's log": reading the state fails
- [x] 2.6 Scenario "The state is never shown by Plan": a run that stops because an address is not tainted

## 3. Plan: the untainted copy and the seal (spec stage-untaint)

- [x] 3.1 Scenario "An untaint with no other changes is sealed": outputs `stage=2-workloads`, `changes=true`, `modules=`, the state generation; stage 2 sealed
- [x] 3.2 Scenario "The plan is made against the untainted copy": two addresses, refresh off, the untainted project as in the state
- [x] 3.3 Scenario "The plan is made against the untainted copy": only stage 2's read-only access, only `key-2`
- [x] 3.4 Scenario "Only the given objects are untainted in the copy"
- [x] 3.5 Scenario "The stage's state is left as it was": only reading `gcloud` calls, no lock, no write with the stage's own backend
- [x] 3.6 Scenario "The stage's state is left as it was": no copy left under `tofu/`, the stage directory holds only its own files and `plan.tfplan`
- [x] 3.7 Scenario "The copy is removed when the run stops": the plan against the copy fails
- [x] 3.8 Scenario "OpenTofu's own error reaches Plan's log": preparing the copy fails, the plan against it fails; no copy left
- [x] 3.9 Scenario "The state is never shown by Plan": an untaint run that succeeds
- [x] 3.10 Scenario "The plan's other changes are sealed with the untaint": `modules=labels`
- [x] 3.11 Scenario "The run stops at the named stage": untaint in `1-resman`, stage 2 not used
- [x] 3.12 Scenario "Untaint in the first stage": untaint in `0-bootstrap`, later stages not used
- [x] 3.13 Scenario "The record tells Apply what to untaint": `plan-id open` reports the addresses in the order given
- [x] 3.14 Scenario "A run without untaint inputs is as before": `plan-id open` reports `untaint=`
- [x] 3.15 Scenario "The plan ID covers the objects to untaint": one address, two, two in the other order
- [x] 3.16 Scenario "The objects to untaint above the plan": `Changes: untaint only`, the list before the plan's text, the "Stage to apply" section as for any seal
- [x] 3.17 Scenario "The untaint beside other changes"
- [x] 3.18 Scenario "No untaint list without untaint inputs"

## 4. plan-id (specs plan-id, stage-untaint)

- [x] 4.1 Scenario "Outputs of an opened plan": `untaint=` added to the exact lines
- [x] 4.2 Scenario "A stage 2 plan's modules": `untaint=` added to the exact lines
- [x] 4.3 Scenario "An opened plan's objects to untaint"
- [x] 4.4 Scenario "A record with a malformed untaint list is refused": no untaint list
- [x] 4.5 Scenario "A record with a malformed untaint list is refused": not a list of strings
- [x] 4.6 Scenario "A record with a malformed untaint list is refused": a `data.` address, an address twice
- [x] 4.7 Scenario "A refused open names no object to untaint"

## 5. Apply (specs stage-untaint, stage-apply)

- [x] 5.1 Scenario "Apply without objects to untaint untaints nothing"
- [x] 5.2 Scenario "Apply's untaint list is malformed": a `data.` address, `-lock=false`, an address twice; nothing called
- [x] 5.3 Scenario "Apply's existing checks come first": another state generation; the read-write access refused
- [x] 5.4 Scenario "An object no longer in the state": nothing untainted, no write token, tokens revoked
- [x] 5.5 Scenario "An object no longer tainted"
- [x] 5.6 Scenario "The objects are untainted, then planned and applied": untainted once, with the read-write access and `key-2`, after the generation check and before the new plan
- [x] 5.7 Scenario "The objects are untainted, then planned and applied": applied from the new plan, the untainted section before `applied`, the other tainted object untouched
- [x] 5.8 Scenario "Several objects are untainted": in the order given
- [x] 5.9 Scenario "The untaint waits for the read credentials"
- [x] 5.10 Scenario "Untaint in a stage without module credentials": stage `1-resman`
- [x] 5.11 Scenario "The new plan differs after the untaint": message and `not applied` section say what was untainted; no write token; tokens revoked
- [x] 5.12 Scenario "OpenTofu's error reaches Apply's log": reading the state fails; clearing the taint fails
- [x] 5.13 Scenario "A later untaint fails": the first named as untainted, no new plan
- [x] 5.13a Scenario "A stop after the untaint says what was untainted": the new plan fails; applying it fails
- [x] 5.14 Scenario "The state is never shown by Apply": an apply that succeeds, and one that stops because the object is no longer tainted
- [x] 5.15 Scenarios of stage-apply's "Plans that propose different changes stop Apply" still pass unchanged (no untaint given)

## 6. Workflows (specs plan-run, stage-untaint)

- [x] 6.1 Scenario "Plan's untaint inputs": the two inputs, neither required, the choice with default `none`, the string with an empty default
- [x] 6.2 Scenario "The workflow has no inputs and no conditions" (plan-run, modified): the untaint inputs are the only inputs
- [x] 6.3 Scenario "The untaint inputs never reach a shell line"
- [x] 6.4 Scenario "Apply is told the objects to untaint by the opened plan"

## 7. Documentation

- [x] 7.1 Update CLAUDE.md (plan-run's untaint inputs, plan-id open's `untaint` output, Apply's untaint), docs/design.md (the sealed untaint, Decisions 1 to 4) and docs/bootstrap.md (how to untaint: Setup · Plan with the stage and addresses, read the run page, Setup · Apply with the plan ID; what to do when Apply's plans disagree after the untaint), and README.md if it names Plan's inputs; check each with `openspec validate --all --strict` and a read-through
- [x] 7.2 Add an entry to docs/owner-review.md for change `sealed-untaint`: Apply untaints the real state before its new plan, so plans that disagree leave the objects untainted (design.md, Decision 2); and that an earlier stage with changes stops the untaint run instead of being sealed (Decision 4)
