## 1. Test list (spec stage-apply)

- [x] 1.1 Scenario "The state records the live objects": stage 2, the approved plan has no change to the service, the new plan updates its `template`; the live objects are recorded with the read tokens, no `fresh.tfplan` applied, exit 1, the message
- [x] 1.2 Scenario "Recording the live objects fails": OpenTofu's error and "may not have been updated" in the stop
- [x] 1.3 Scenario "Other stops record nothing": the state changed since the plan, the new plan fails, the new plan adopts an object
- [ ] 1.4 Scenario "The live objects are recorded after an untaint"
- [ ] 1.5 Scenario "The log lists the differences"
- [ ] 1.6 Scenario "The message says what to do next" (the run page no longer says to apply the same plan ID again)

## 2. Documentation

- [ ] 2.1 CLAUDE.md (`stage apply`), docs/design.md, docs/bootstrap.md, docs/owner-review.md
