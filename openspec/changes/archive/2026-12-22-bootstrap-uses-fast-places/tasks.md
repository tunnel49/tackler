## 1. Stage 0's state

- [x] 1.1 Scenario "The state ends in the bucket, readable with the stage's key alone": moved to, read back from and looked up at `0-org-setup/` in the bucket labelled `iac-org-state`
- [x] 1.2 Scenario "The state's bucket can't be found"
- [x] 1.3 Scenario "A state already in the bucket is never overwritten" and the other picked-up runs, at the new place
- [x] 1.4 Scenario "The preview shows the plan and applies nothing": the place by its label

## 2. The other stages' states

- [x] 2.1 Scenario "A new organization's run starts both states": each at its own place, none for `1-resman`
- [x] 2.2 Scenarios "A state already there is left as it is", "A state that can't be looked up is not created", "A failed creation is picked up"
- [x] 2.3 Scenarios "The preview names the states a run would start", "The preview of a picked-up run names only the missing states"

## 3. Documentation

- [x] 3.1 `docs/bootstrap.md`, `docs/design.md` and `CLAUDE.md` name the places; `openspec validate --all --strict` passes
