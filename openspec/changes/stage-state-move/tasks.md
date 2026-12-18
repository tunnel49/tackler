## 1. The place

- [x] 1.1 Scenario "A malformed place stops the plan before any call" (and the same stop in Apply)
- [x] 1.2 A stage without `state-place.json` keeps today's place (existing Plan and Apply scenarios still pass)

## 2. Plan

- [x] 2.1 Scenario "Plan seals a move"
- [x] 2.2 Scenario "A move already done is not sealed again"

## 3. Apply

- [x] 3.1 Scenario "Apply moves the state, then applies"
- [ ] 3.2 Scenario "The state changed between Plan and Apply"
- [ ] 3.3 Scenario "A failed copy applies nothing"

## 4. Documentation

- [ ] 4.1 CLAUDE.md, docs/design.md, docs/fast.md (the place file as FAST's providers file's counterpart)
