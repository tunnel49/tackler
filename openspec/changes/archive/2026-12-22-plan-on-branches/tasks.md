## 1. Test list: plan-run

- [x] 1.1 Scenario: The workflow has no inputs and no conditions (any branch)
- [x] 1.2 Scenario: The workflow keeps the sealed plan for seven days
- [x] 1.3 Scenario: The workflow restores no cache
- [x] 1.4 Scenario: The run's branch is missing
- [x] 1.5 Scenario: The plan ID on the run page (seven days)
- [x] 1.6 Scenario: The plan ID on a branch's run page

## 2. Test list: stage-apply

- [x] 2.1 Scenario: Plan and Apply never run at the same time (on main; a branch's Plan apart)

## 3. Test list: manual-steps-issue

- [x] 3.1 Scenario: A branch's run leaves the issue alone
- [x] 3.2 Scenario: A setting is missing (GITHUB_REF among them)

## 4. Documentation

- [x] 4.1 Update docs/design.md and CLAUDE.md
