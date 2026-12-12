## 1. Test list (rough; the loop adds, removes and reorders items)

- [x] 1.1 Scenario "A new organization's run starts both states": the state of `1-resman` is written by OpenTofu under its prefix with its stage's encryption
- [x] 1.2 Scenario "A new organization's run starts both states": `2-workloads` too
- [x] 1.3 Scenario "A new organization's run starts both states": each is read back with that encryption alone before the run says it is set up
- [x] 1.4 Scenario "Each state uses its own stage's key only"
- [x] 1.5 Scenario "A state already there is left as it is"
- [x] 1.6 Scenario "A state that can't be looked up is not created"
- [x] 1.7 Scenario "A failed creation is picked up"
- [x] 1.8 Scenario "A finished run starts no state"
- [x] 1.9 Scenario "The preview names the states a run would start"
- [x] 1.10 Scenario "The preview of a picked-up run names only the missing states"
- [x] 1.11 Scenario "The new-organization run changes objects only through stage 0's code": still passes with the states started (every `gcloud` call only reads)
- [x] 1.12 Scenario "A failed creation is picked up" (found in 1.1): a run picked up after stage 0's state moved (`TestStateInBucketIsNeverOverwritten`'s case) still starts the missing states; for now only a run that moves stage 0's state itself starts one, and that test's no-apply check then has to be about stage 0's state only
- [x] 1.13 Scenario "Each state uses its own stage's key only" (found in 1.1): the empty state's `tofu` calls still get stage 0's inputs (`TF_VAR_*`, among them the names of every state key); give them none
- [x] 1.14 Scenario "A new organization's run starts both states" (found in 1.3): the read-back only needs `tofu state list` to succeed; a started state that holds a resource (the spec's "hold no resource") should stop the run naming the stage (the fake answers stage 0's resources in every directory by default, so the fixture needs an empty answer in the stages' directories)

## 2. Documentation

- [ ] 2.1 Update `docs/bootstrap.md`, `docs/design.md` (Bootstrap program) and `CLAUDE.md` (`cmd/gcp-bootstrap`) for the stages' states the run starts
