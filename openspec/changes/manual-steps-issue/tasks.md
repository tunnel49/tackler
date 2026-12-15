## 1. Reasons point at the sign-in page (stage-plan, stage-apply)

- [x] 1.1 Scenario "A module left out for its client ID"
- [x] 1.2 Scenario "A module left out for its key"
- [x] 1.3 Scenario "A module left out for its manifest"
- [x] 1.4 Scenario "The sign-in page's address can't be read"
- [x] 1.5 Scenario "The run page names the modules left out" (Apply)

## 2. Plan hands the steps on (plan-run)

- [x] 2.1 Scenario "Stage 2 planned with nothing left out"
- [x] 2.2 Scenario "Stage 2 planned with a module left out"
- [x] 2.3 Scenario "Stage 2 not reached"
- [x] 2.4 Scenario "A stopped run leaves no steps"

## 3. The issue (manual-steps-issue)

- [x] 3.1 Scenario "Stage 2 not reached"
- [x] 3.2 Scenario "A setting is missing"
- [x] 3.3 Scenario "Steps that can't be read"
- [x] 3.4 Scenario "No issue yet"
- [x] 3.5 Scenario "Two modules keep their order"
- [x] 3.6 Scenario "The label doesn't exist yet"
- [x] 3.7 Scenario "The issue is updated"
- [x] 3.8 Scenario "Nothing left out closes the issue"
- [x] 3.9 Scenario "Nothing left out and no issue"
- [x] 3.10 Scenario "Someone else's issue with the title"
- [x] 3.11 Scenario "Someone else's issue is not closed"
- [x] 3.12 Scenario "GitHub refuses to open the issue"

## 4. The Plan workflow (plan-run)

- [x] 4.1 Scenario "The workflow holds no GitHub or Gandi credential" (`issues: write`)
- [x] 4.2 Scenario "The workflow keeps the steps issue"

## 5. The label and documentation

- [x] 5.1 Scenario "Stage 2 is planned with Tackler's provider and no network" (`tackler:manual` in `config/github/labels.yaml`)
- [x] 5.2 Update docs/design.md, docs/bootstrap.md and CLAUDE.md
