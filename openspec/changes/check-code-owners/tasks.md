# Tasks

The workflow file is not part of these tasks: a person adds it (see the proposal).

## 1. What a copy is compared with

- [ ] 1.1 Scenario "A branch without the file" (the fake GitHub API serves the default branch and files)
- [ ] 1.2 Scenario "A branch with another file"
- [ ] 1.3 Scenario "No file on the default branch"
- [ ] 1.4 Scenario "The same content in another place is in order"
- [ ] 1.5 Scenario "The file GitHub uses is the one compared"
- [ ] 1.6 Scenario "A branch name with special characters"

## 2. Which repositories and branches

- [ ] 2.1 Scenario "Only covered branches are checked"
- [ ] 2.2 Scenario "A branch added to the ruleset is checked from the next run"
- [ ] 2.3 Scenario "A branch a repository doesn't have is passed over"
- [ ] 2.4 Scenario "More than a hundred branches"
- [ ] 2.5 Scenario "Which branches an entry covers", each row of its table
- [ ] 2.6 Scenario "An excluded branch isn't covered"
- [ ] 2.7 Scenario "An entry the command doesn't know"
- [ ] 2.8 Scenario "The repositories are read from the list"
- [ ] 2.9 Scenario "A line of the list that can't be read"

## 3. What can't be read

- [ ] 3.1 Scenario "GitHub refuses to show the ruleset"
- [ ] 3.2 Case: GitHub can't be reached for the ruleset, and the message holds the reason
- [ ] 3.3 Scenario "A ruleset without branches"
- [ ] 3.4 Scenario "A repository that can't be read"
- [ ] 3.5 Scenario "Branches that can't be listed"
- [ ] 3.6 Scenario "A branch's file that can't be read"
- [ ] 3.7 Scenario "The default branch's file can't be read"
- [ ] 3.8 Scenario "What isn't checked keeps the issue open"

## 4. The issue

- [ ] 4.1 Scenario "The issue is opened"
- [ ] 4.2 Scenario "The issue is updated"
- [ ] 4.3 Scenario "The issue is closed"
- [ ] 4.4 Scenario "Nothing to say"
- [ ] 4.5 Scenario "GitHub refuses to open the issue"
- [ ] 4.6 Scenario "Only the issue is written"
- [ ] 4.7 Scenario "Someone else's issue with the title"

## 5. How it is started

- [ ] 5.1 Scenario "A branch's run leaves the issue alone"
- [ ] 5.2 Scenario "Settings are missing"
- [ ] 5.3 Scenario "Wrong arguments"

## 6. Documentation

- [ ] 6.1 `docs/design.md` describes the command, the issue it keeps, what the fake GitHub API now answers, and that a
  workflow a person adds runs it; `docs/settings-by-hand.md` says at `protected-branches` that the command finds the
  ruleset by its number and which patterns it can read
