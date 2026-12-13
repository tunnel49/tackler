## 1. Stage 0: Plan may list key versions (stage-access)

- [x] 1.1 Scenario "The plan environment lists the keys and nothing more" (now their versions too)
- [x] 1.2 Scenarios "The plan environment holds nothing else" and the approved-run scenarios still hold
- [x] 1.3 Scenario "A key listing role that allows more stops it" (bootstrap-program: the access sweep accepts exactly the two permissions)

## 2. Stage 2 at Plan (stage-plan)

- [x] 2.1 Scenario "Every App is ready" (the fixtures of a valid stage 2 plan gain manifests, client IDs and enabled App key versions)
- [x] 2.2 Scenario "A module's App isn't ready": no client ID
- [x] 2.3 Scenario "A module's App isn't ready": no enabled version (pending import, disabled, destroyed)
- [x] 2.4 Scenario "A module's App isn't ready": no key carries the label
- [x] 2.5 Scenario "The read-only App isn't ready"
- [x] 2.6 Scenario "A module left out reports no changes"
- [x] 2.7 Scenario "Other stages check no App"
- [x] 2.8 Scenario "Stage 2 reads only the App keys' versions"
- [x] 2.9 Scenario "An App key's versions can't be listed"
- [x] 2.10 Scenario "A module left out for its client ID"
- [x] 2.11 Scenario "A module left out for its key"
- [x] 2.12 Scenario "Modules left out for the read-only App"
- [x] 2.13 Scenario "No section when nothing is left out"

## 3. The Plan run (plan-run)

- [x] 3.1 Scenario "Modules left out when stage 2 is to apply"
- [x] 3.2 Scenario "Modules left out when nothing changed"
- [x] 3.3 Scenario "No line when nothing is left out"
- [x] 3.4 Scenario "Every module left out and nothing else changes"
- [x] 3.5 Scenario "Every module left out and a project changes"
- [x] 3.6 Scenario "Different modules left out give a different plan ID" (plan-id: stage 2's record of the modules left out is a sealed path)
- [ ] 3.7 Scenario "The modules left out are sealed for Apply"

## 4. Apply (stage-apply)

- [x] 4.1 Scenario "A module left out at Plan is left out at Apply"
- [ ] 4.2 Scenario "A module whose App became ready since Plan stays left out"
- [ ] 4.3 Scenario "A module that was planned still needs its credential"
- [ ] 4.4 Scenario "A sealed plan that left nothing out" (also a seal with no record)
- [ ] 4.5 Scenario "The run page names the modules left out"
- [ ] 4.6 Scenario "No section when nothing was left out"

## 5. Documentation

- [ ] 5.1 Update docs/design.md (stage 2 at Plan and Apply, the seal, the `plan` environment's access), docs/bootstrap.md (a missing App blocks only its modules; where the run page says what to do) and CLAUDE.md; the conventions of the `stage-plan`, `plan-run` and `stage-apply` specs name the App fixtures of a valid stage 2 run
