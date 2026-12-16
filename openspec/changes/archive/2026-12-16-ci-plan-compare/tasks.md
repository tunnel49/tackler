# Tasks

## 1. The comparison (behaviour tests: tests/behaviour/plan-compare/, `go test ./tests/behaviour/plan-compare/`)

- [x] 1.1 Scenario "A push compares nothing"
- [x] 1.2 Scenario "A pull request that changes no planned object"
- [x] 1.3 Scenario "A pull request that adds, removes and changes planned objects"
- [x] 1.4 Scenario "A changed object names the attributes that differ" (no value on the run page or in the log)
- [x] 1.5 Scenario "A stage's scenario with several runs"
- [x] 1.6 Scenario "A refactor that changes a planned object fails"
- [x] 1.7 Scenario "A refactor that plans the same passes"
- [x] 1.8 Scenario "Another type only reports" (feat, fix naming refactor, refactoring)
- [x] 1.9 Scenario "A new stage"
- [x] 1.10 Scenario "The head's scenario doesn't fit the merge base"
- [x] 1.11 Scenario "A refactor whose stage the merge base can't plan" (new stage; scenario doesn't fit)
- [x] 1.12 Scenario "A stage without a planning scenario"
- [x] 1.13 Scenario "A stage the head can't plan"
- [x] 1.14 git failing (merge base, archive) stops with git's own message (spec upstream-errors)

## 2. The repository's stages and ci

- [x] 2.1 Tackler's provider is built per tree for a stage that requires it (behaviour test with the fake Go toolchain)
- [x] 2.2a A run limited to the bootstrap set plans the tree's own bootstrap.targets (Scenario "A stage's scenario with several runs", marker case)
- [x] 2.2 Planning scenarios for 0-bootstrap, 1-resman and 2-workloads plan at the head and at main (`go run ./cmd/plan-compare` locally against main: the same; a changed description and label listed)
- [x] 2.3 Scenario "The comparison step in ci" (tests/behaviour/workflows)
- [x] 2.4 Update CLAUDE.md (commands, layout) and docs/design.md; `go test ./...`, `openspec validate --all --strict`
