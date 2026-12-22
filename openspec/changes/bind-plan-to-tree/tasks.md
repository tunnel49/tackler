## 1. Test list: plan-run

- [ ] 1.1 Scenario: The run's number is missing or malformed
- [ ] 1.2 Scenario: The checkout's tree can't be read
- [ ] 1.3 Scenario: A different seal gives a different plan ID (the tree in place of the commit)
- [ ] 1.4 Scenario: The same files at another commit give the same plan ID
- [ ] 1.5 Scenario: The plan ID on the run page

## 2. Test list: plan-id

- [ ] 2.1 Scenario: The record tells Apply what was planned
- [ ] 2.2 Scenario: Apply runs at another commit (with other files)
- [ ] 2.3 Scenario: Another commit with the same files is accepted
- [ ] 2.4 Scenario: Main has moved since the plan (to other files)
- [ ] 2.5 Scenario: GitHub can't be read (a run that names no tree)
- [ ] 2.6 Scenario: Apply's own files can't be read
- [ ] 2.7 Scenario: Only the plan ID's run is read
- [ ] 2.8 Scenario: A setting is missing

## 3. Documentation

- [ ] 3.1 Update docs/design.md and CLAUDE.md
