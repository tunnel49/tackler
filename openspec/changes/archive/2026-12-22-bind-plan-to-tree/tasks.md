## 1. Test list: plan-run

- [x] 1.1 Scenario: The run's number is missing or malformed
- [x] 1.2 Scenario: The checkout's tree can't be read
- [x] 1.3 Scenario: A different seal gives a different plan ID (the tree in place of the commit)
- [x] 1.4 Scenario: The same files at another commit give the same plan ID
- [x] 1.5 Scenario: The plan ID on the run page

## 2. Test list: plan-id

- [x] 2.1 Scenario: The record tells Apply what was planned
- [x] 2.2 Scenario: Apply runs at another commit (with other files)
- [x] 2.3 Scenario: Another commit with the same files is accepted
- [x] 2.4 Scenario: Main has moved since the plan (to other files)
- [x] 2.5 Scenario: GitHub can't be read (a run that names no tree)
- [x] 2.6 Scenario: Apply's own files can't be read
- [x] 2.7 Scenario: Only the plan ID's run is read
- [x] 2.8 Scenario: A setting is missing

## 3. Documentation

- [x] 3.1 Update docs/design.md and CLAUDE.md
