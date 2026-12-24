# Tasks

## 1. Adding

- [ ] 1.1 Scenario "The provider offers its ten resources only"
- [ ] 1.2 Scenario "Missing repositories are added"
- [ ] 1.3 Scenario "A repository already there is taken as it is"
- [ ] 1.4 Case: the fake answers 304 instead of 204, and the apply passes too
- [ ] 1.5 Scenario "A repository that can't be seen is not added"

## 2. Planning

- [ ] 2.1 Scenario "An unchanged installation plans no change"
- [ ] 2.2 Scenario "A hidden repository stays in the state"
- [ ] 2.3 Scenario "Planning installations from the state alone makes no request"

## 3. Removing

- [ ] 3.1 Scenario "A repository taken out is removed"
- [ ] 3.2 Scenario "Another repository replaces the first"
- [ ] 3.3 Case: another `installation` replaces it in the same way
- [ ] 3.4 Scenario "A refused removal keeps the repository in the state"

## 4. Refusals and writes

- [ ] 4.1 Scenario "A refused token for an installation"
- [ ] 4.2 Scenario "A missing permission for an installation"
- [ ] 4.3 Scenario "Only three updates are a PUT to the GitHub API"

## 5. Documentation

- [ ] 5.1 `docs/design.md` names the resource, its two requests and what isn't noticed
