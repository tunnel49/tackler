## 1. Test list (rough; the loop adds, removes and reorders items)

- [ ] 1.1 Scenario "A new organization's run starts both states": the state of `1-resman` is written by OpenTofu under its prefix with its stage's encryption
- [ ] 1.2 Scenario "A new organization's run starts both states": `2-workloads` too
- [ ] 1.3 Scenario "A new organization's run starts both states": each is read back with that encryption alone before the run says it is set up
- [ ] 1.4 Scenario "Each state uses its own stage's key only"
- [ ] 1.5 Scenario "A state already there is left as it is"
- [ ] 1.6 Scenario "A state that can't be looked up is not created"
- [ ] 1.7 Scenario "A failed creation is picked up"
- [ ] 1.8 Scenario "A finished run starts no state"
- [ ] 1.9 Scenario "The preview names the states a run would start"
- [ ] 1.10 Scenario "The preview of a picked-up run names only the missing states"
- [ ] 1.11 Scenario "The new-organization run changes objects only through stage 0's code": still passes with the states started (every `gcloud` call only reads)

## 2. Documentation

- [ ] 2.1 Update `docs/bootstrap.md`, `docs/design.md` (Bootstrap program) and `CLAUDE.md` (`cmd/gcp-bootstrap`) for the stages' states the run starts
