## 1. sweep-branches

- [x] 1.1 Scenario "Wrong arguments to sweep-branches": behaviour test passes
- [x] 1.2 Scenario "sweep-branches's settings are missing or malformed": behaviour test passes
- [x] 1.3 Scenario "Nothing to delete": the fake GitHub API serves branches and pull requests; test passes
- [x] 1.4 Scenario "Merged pull requests' branches are deleted": the fake GitHub API deletes branches; test passes
- [x] 1.5 Scenario "The run page names every branch": test passes
- [ ] 1.6 Scenario "More than a hundred branches and pull requests": the fake GitHub API pages; test passes
- [ ] 1.7 Scenario "GitHub refuses to list the pull requests": test passes
- [ ] 1.8 Scenario "GitHub refuses to delete a branch": test passes
- [ ] 1.9 Scenario "GitHub can't be reached by sweep-branches": test passes

## 2. The workflow

- [ ] 2.1 Scenario "The sweep runs after a merge, daily and by hand": workflow test passes
- [ ] 2.2 Scenario "The sweep job holds only what it needs": workflow test passes

## 3. Documentation

- [ ] 3.1 `docs/design.md` and `CLAUDE.md` (commands, workflows, fake GitHub API) describe the change; `openspec validate --all --strict` passes
