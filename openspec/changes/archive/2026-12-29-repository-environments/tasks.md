# Tasks

## 1. Taking over and reading

- [x] 1.1 Scenario "A live environment is taken over without a write"
- [x] 1.2 Scenario "An environment import that finds nothing fails"
- [x] 1.3 Scenario "A setting Tackler doesn't manage is named"
- [x] 1.4 Scenario "A hidden repository fails the environment's read"
- [x] 1.5 Scenario "An environment deleted by hand is made again"

## 2. Changing

- [x] 2.1 Scenario "An environment changed by hand is set back"
- [x] 2.2 Scenario "An environment stays protected while it changes"
- [x] 2.3 Scenario "Branches are listed or left out"
- [x] 2.4 Scenario "An environment needs no reviewer"
- [x] 2.5 Scenario "A reviewer who doesn't exist changes nothing"
- [x] 2.6 Scenario "A setting GitHub didn't take fails the apply"
- [x] 2.7 Scenario "A refused environment change fails with GitHub's message"

## 3. Making, and taking out

- [x] 3.1 Scenario "A missing environment is made"
- [x] 3.2 Case: GitHub refuses a branch after the environment is made; the message says that it is open to no branch, and to delete it on GitHub before the next try
- [x] 3.3 Scenario "An existing environment is not overwritten"
- [x] 3.4 Scenario "An environment taken out of the configuration stays"

## 4. The provider and its writes

- [x] 4.1 Scenario "The provider offers only the resources listed"
- [x] 4.2 Scenario "Only updates GitHub has no smaller call for are a PUT to the GitHub API"

## 5. Documentation

- [x] 5.1 `docs/design.md` names the resource, its requests, and that an environment is never deleted
