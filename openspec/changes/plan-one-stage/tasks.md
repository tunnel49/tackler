# Tasks

## 1. Test support and behaviour tests

- [x] 1.1 Fake gcloud/tofu and clitest helpers in `internal/testsupport`, with their own unit tests passing (`go test ./internal/testsupport/...`)
- [x] 1.2 Behaviour tests for every scenario written, failing (written by a separate subagent from specs/stage-plan/spec.md and design.md; `go test ./tests/...` fails because `cmd/stage` doesn't exist or doesn't behave yet)

## 2. Settings are checked before anything runs

- [ ] 2.1 Scenario "A setting is missing" passes
- [ ] 2.2 Scenario "The key ring is not a key ring path" passes
- [ ] 2.3 Scenario "Unknown stage" passes
- [ ] 2.4 Scenario "Wrong number of arguments" passes

## 3. A plan compares the code with the state only

- [ ] 3.1 Scenario "Only plan is offered" passes
- [ ] 3.2 Scenario "Refresh is off and no lock is taken" passes
- [ ] 3.3 Scenario "A refresh setting is ignored" passes

## 4. State and plan are encrypted with the stage's own key

- [ ] 4.1 Scenario "The key is found by label" passes
- [ ] 4.2 Scenario "No key or more than one" passes

## 5. A stage is planned as its read-only identity

- [ ] 5.1 Scenario "OpenTofu runs with the stage's read-only token" passes
- [ ] 5.2 Scenario "The token is masked" passes
- [ ] 5.3 Scenario "The identity can't be used" passes

## 6. The plan records which state it was made against

- [ ] 6.1 Scenario "A state exists" passes
- [ ] 6.2 Scenario "No state yet" passes
- [ ] 6.3 Scenario "The state can't be read" passes

## 7. The plan's result is reported to the job and the run page

- [ ] 7.1 Scenario "A plan with changes" passes
- [ ] 7.2 Scenario "A plan without changes" passes
- [ ] 7.3 Scenario "Modules are listed once, top level only, sorted" passes
- [ ] 7.4 Scenario "Plan text too long for the run page" passes
- [ ] 7.5 Scenario "OpenTofu fails" passes

## 8. Documentation

- [ ] 8.1 README.md and CLAUDE.md describe `stage plan` and the test support, and `docs/design.md` has a short "Planning a stage" section; verify each command they show runs as written

## Workflow follow-up

- Run `openspec-verify-change`, then archive the change and tell the analyst thread.
