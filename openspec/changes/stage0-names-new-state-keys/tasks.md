## 1. Stage 0 names a missing state key

- [x] 1.1 Scenario "A state key the inputs don't name is named anew": planned with no `2-workloads` key, that key is `t49-` and six random characters, kept in the state
- [x] 1.2 Scenario "The logs project's ID is the only random name": besides `random_string.state_key`, only `random_string.logs`; every key keeps the inputs' name
- [x] 1.3 Scenario "Stage 0's own key must be named": `state_keys` without `0-bootstrap` is refused

## 2. Plan and Apply hand on the keys they find

- [x] 2.1 Scenarios "A later stage's missing key is left out" and "A doubled key stops it"
- [x] 2.2 Scenario "A key stage 0 names is missing": no App key, or no key of stage 0's own, still stops

## 3. Docs

- [ ] 3.1 Update docs/design.md and CLAUDE.md
