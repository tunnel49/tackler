## 1. Test list: `cancel-plans` (spec cancel-plans)

- [x] 1.1 Scenario "Wrong arguments to cancel-plans": `cancel-plans 12` and `cancel-plans --all`
- [x] 1.2 Scenario "Settings are missing or malformed": no `GITHUB_TOKEN`, `GITHUB_REPOSITORY=tackler`
- [x] 1.3 Scenario "Settings are missing or malformed": `GITHUB_API_URL=example-api`
- [x] 1.4 The fake GitHub API lists a workflow's runs by status and cancels a run (for Scenario "Unfinished Plan runs are cancelled")
- [x] 1.5 Scenario "Unfinished Plan runs are cancelled"
- [x] 1.6 Scenario "No Plan run to cancel"
- [x] 1.7 Scenario "A Plan run finishes before it is cancelled" (409)
- [x] 1.8 Scenario "GitHub refuses to list the Plan runs"
- [x] 1.9 Scenario "GitHub refuses to cancel a Plan run"
- [x] 1.10 Scenario "GitHub can't be reached"

## 2. Test list: Apply's workflow (spec stage-apply)

- [x] 2.1 Scenarios "Apply's steps run in order", "Apply installs Tackler's provider from the checked-out code" and "Apply builds the image before signing in" read the job `apply` alone
- [x] 2.2 Scenario "Apply's workflow holds no GitHub or Gandi credential": the job `cancel-plans`'s permissions
- [ ] 2.3 Scenario "Apply's first job cancels the Plan runs"
- [ ] 2.4 Scenario "Plan and Apply never run at the same time": the group at the job `apply`'s level

## 3. Documentation

- [ ] 3.1 Update CLAUDE.md and docs/design.md so they reflect the change
