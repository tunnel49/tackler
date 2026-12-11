# Tasks

## 1. Test support and behaviour tests

- [x] 1.1 Fake gcloud/tofu and clitest helpers in `internal/testsupport`, with their own unit tests passing (`go test ./internal/testsupport/...`)
- [x] 1.2 Behaviour tests for every scenario written, failing (written by a separate subagent from specs/stage-plan/spec.md and design.md; `go test ./tests/...` fails because `cmd/stage` doesn't exist or doesn't behave yet)

## 2. Settings are checked before anything runs

- [x] 2.1 Scenario "A setting is missing" passes
- [x] 2.2 Scenario "The key ring is not a key ring path" passes (replaced by 8.3)
- [x] 2.3 Scenario "Unknown stage" passes
- [x] 2.4 Scenario "Wrong number of arguments" passes

## 3. A plan compares the code with the state only

- [x] 3.1 Scenario "Only plan is offered" passes
- [x] 3.2 Scenario "Refresh is off and no lock is taken" passes
- [x] 3.3 Scenario "A refresh setting is ignored" passes

## 4. State and plan are encrypted with the stage's own key

- [x] 4.1 Scenario "The key is found by label" passes (replaced by 8.2)
- [x] 4.2 Scenario "No key or more than one" passes (replaced by 8.3)

## 5. A stage is planned as its read-only identity

- [x] 5.1 Scenario "OpenTofu runs with the stage's read-only token" passes
- [x] 5.2 Scenario "The token is masked" passes
- [x] 5.3 Scenario "The identity can't be used" passes

## 6. The plan records which state it was made against

- [x] 6.1 Scenario "A state exists" passes
- [x] 6.2 Scenario "No state yet" passes (replaced by 8.5)
- [x] 6.3 Scenario "The state can't be read" passes

## 7. The plan's result is reported to the job and the run page

- [x] 7.1 Scenario "A plan with changes" passes
- [x] 7.2 Scenario "A plan without changes" passes
- [x] 7.3 Scenario "Modules are listed once, top level only, sorted" passes
- [x] 7.4 Scenario "Plan text too long for the run page" passes
- [x] 7.5 Scenario "OpenTofu fails" passes

## 8. Minimum read (owner decision after the first build: key as a setting, no state stops Plan)

- [ ] 8.1 Behaviour tests updated for the changed and new scenarios, failing where behaviour changes (separate subagent, from the updated spec and design)
- [ ] 8.2 Scenario "The key comes from the setting" passes
- [ ] 8.3 Scenario "The key setting is not a key" passes
- [ ] 8.4 Scenario "The only gcloud calls" passes
- [ ] 8.5 Scenario "The stage has no state yet" passes
- [ ] 8.6 Scenarios "A setting is missing" and "The state can't be read" pass with the new wording

## 9. Documentation

- [ ] 9.1 README.md and CLAUDE.md describe `stage plan` and the test support, and `docs/design.md` has a short "Planning a stage" section; verify each command they show runs as written

## Workflow follow-up

- Run `openspec-verify-change`, then archive the change and tell the analyst thread.
