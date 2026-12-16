# Tasks

## 1. The comparison (behaviour tests: tests/behaviour/plan-compare/, `go test ./tests/behaviour/plan-compare/`)

- [x] 1.1 Scenario "A push compares nothing"
- [ ] 1.2 Scenario "A pull request that changes no planned object"
- [ ] 1.3 Scenario "A pull request that adds, removes and changes planned objects"
- [ ] 1.4 Scenario "A changed object names the attributes that differ" (no value on the run page or in the log)
- [ ] 1.5 Scenario "A stage's scenario with several runs"
- [ ] 1.6 Scenario "A refactor that changes a planned object fails"
- [ ] 1.7 Scenario "A refactor that plans the same passes"
- [ ] 1.8 Scenario "Another type only reports" (feat, fix naming refactor, refactoring)
- [ ] 1.9 Scenario "A new stage"
- [ ] 1.10 Scenario "The head's scenario doesn't fit the merge base"
- [ ] 1.11 Scenario "A refactor whose stage the merge base can't plan" (new stage; scenario doesn't fit)
- [ ] 1.12 Scenario "A stage without a planning scenario"
- [ ] 1.13 Scenario "A stage the head can't plan"
- [ ] 1.14 git failing (merge base, archive) stops with git's own message (spec upstream-errors)

## 2. The repository's stages and ci

- [ ] 2.1 Tackler's provider is built per tree for a stage that requires it (unit test with the fake Go toolchain)
- [ ] 2.2 Planning scenarios for 0-bootstrap, 1-resman and 2-workloads plan at the head (`go run ./cmd/plan-compare` locally against main)
- [ ] 2.3 Scenario "The comparison step in ci" (tests/behaviour/workflows)
- [ ] 2.4 Update CLAUDE.md (commands, layout) and docs/design.md; `go test ./...`, `openspec validate --all --strict`
