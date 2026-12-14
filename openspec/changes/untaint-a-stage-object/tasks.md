## 1. Test list: `stage untaint` (tests/behaviour/stage/untaint_test.go)

- [x] 1.1 Scenario "A tainted object is untainted"
- [x] 1.2 Scenario "Wrong arguments to untaint"
- [x] 1.3 Scenario "A malformed address is refused"
- [x] 1.4 Scenario "Unknown stage to untaint"
- [x] 1.5 Scenario "Untaint settings are missing or malformed"
- [x] 1.6 Scenario "An address not in the state is refused"
- [x] 1.7 Scenario "An object that isn't tainted is refused"
- [x] 1.8 Scenario "The stage has no state"
- [x] 1.9 Scenario "The object is untainted with the stage's read-write access"
- [x] 1.10 Scenario "Only an approved run can act as the stage"
- [x] 1.11 Scenario "Untaint's key is missing or the ring can't be listed"
- [x] 1.12 Scenario "OpenTofu's error reaches the log"
- [x] 1.13 Scenario "The state is never shown"
- [x] 1.14 Scenario "Stage 2's object is untainted without GitHub settings or an image" (tackler#132's production case)

## 2. Test list: the workflow (tests/behaviour/workflows/untaint_test.go)

- [x] 2.1 Scenario "Untaint starts by hand with a stage and an address"
- [x] 2.2 Scenario "Untaint's workflow holds no GitHub or Gandi credential"
- [x] 2.3 Scenario "Untaint's steps run in order"
- [x] 2.4 Scenario "The inputs never reach a shell line"
- [x] 2.5 Scenario "Untaint never runs beside Plan or Apply"
- [x] 2.6 Scenario "Untaint gets the seed project, bucket and key ring from repository variables"
- [x] 2.7 Case: the checkout prints no default-branch hint (tests/behaviour/workflows/quiet_test.go, as the other workflows)

## 3. Test list: stage 0 (tests/behaviour/stages/0-bootstrap/)

- [ ] 3.1 Scenario "An approved untaint run counts as an approved Apply run"

## 4. Documentation

- [ ] 4.1 CLAUDE.md (commands, layout), docs/design.md (Access, the untaint run), docs/bootstrap.md ("When an Apply leaves an object tainted")
