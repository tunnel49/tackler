## 1. Test list (spec plan-run)

- [x] 1.1 Scenario "The repository's address is missing or malformed": `GITHUB_SERVER_URL` unset and `GITHUB_REPOSITORY=tackler`
- [x] 1.2 Scenario "The repository's address is missing or malformed": `GITHUB_SERVER_URL=github.com` and `GITHUB_REPOSITORY` unset
- [x] 1.3 Scenario "The plan ID on the run page": the ID alone in its own code block after `Plan ID:`
- [x] 1.4 Scenario "The plan ID on the run page": the link to Setup · Apply right after the block
- [ ] 1.5 Scenario "The plan ID is shown once": the ID appears exactly once in the summary

## 2. Documentation

- [ ] 2.1 Update CLAUDE.md, docs/ and the plan-run spec's conventions (a valid run's settings) so they reflect the change
