# Tasks

## 1. Behaviour tests first

- [x] 1.1 Test support the behaviour tests need, test code only (no production code): `internal/testsupport/fakecli` (fake `gcloud`/`tofu` that record argv, directory and environment, answer as scripted, fail with exit 99 on an unscripted call) and `internal/testsupport/clitest` (build `./cmd/<command>`, run it in a temp directory with only the fakes on PATH and temp `GITHUB_OUTPUT`/`GITHUB_STEP_SUMMARY`), as in design.md "Test support"; verified by their own unit tests passing with `go test ./internal/testsupport/...`
- [x] 1.2 Behaviour tests for every scenario written, failing: a separate subagent writes `tests/behaviour/stage/` from specs/stage-plan/spec.md, design.md and `internal/testsupport` only, one test per scenario, each naming its scenario; `go test -count=1 ./tests/...` fails for every test because `cmd/stage` does not exist or does not behave yet; commit them

## 2. Plan one stage with `stage plan <stage>`

- [ ] 2.1 Scenario "Wrong arguments" passes
- [ ] 2.2 Scenario "A stage without changes is planned" passes
- [ ] 2.3 Scenario "A stage with changes is planned" passes

## 3. Settings and the stage are checked before anything is called

- [ ] 3.1 Scenario "A setting is missing" passes
- [ ] 3.2 Scenario "Several settings are missing" passes
- [ ] 3.3 Scenario "The state key is malformed" passes
- [ ] 3.4 Scenario "The seed project or bucket is malformed" passes
- [ ] 3.5 Scenario "Unknown stage" passes

## 4. The plan runs as the stage's read-only identity

- [ ] 4.1 Scenario "Signed in as the stage's read-only identity" passes
- [ ] 4.2 Scenario "The account follows the stage" passes
- [ ] 4.3 Scenario "Signed in as another identity" passes
- [ ] 4.4 Scenario "The identity can't be used" passes

## 5. OpenTofu gets no other Google credential

- [ ] 5.1 Scenario "Ambient credentials are not passed on" passes

## 6. The credential never shows in the log or the results

- [ ] 6.1 Scenario "The token is masked and not printed" passes

## 7. The plan never reads the objects Tackler manages

- [ ] 7.1 Scenario "Refresh is always off" passes
- [ ] 7.2 Scenario "OpenTofu's argument variables are not passed on" passes
- [ ] 7.3 Scenario "Main's refresh settings have no effect" passes

## 8. Plan reads only its own stage's state, with the key it is given

- [ ] 8.1 Scenario "Exact external calls of a plan with changes" passes
- [ ] 8.2 Scenario "Exact external calls of a plan without changes" passes

## 9. Plan creates and changes nothing

- [ ] 9.1 Scenario "No lock is taken" passes
- [ ] 9.2 Scenario "No writing command is called" passes

## 10. The state and the saved plan are encrypted with the stage's key

- [ ] 10.1 Scenario "Encryption uses the stage's key and is enforced" passes
- [ ] 10.2 Scenario "A caller's encryption configuration is replaced" passes
- [ ] 10.3 Scenario "No key, no run" passes

## 11. A stage with no state is not planned

- [ ] 11.1 Scenario "The stage has no state yet" passes

## 12. The result is reported for the workflow and the person

- [ ] 12.1 Scenario "Outputs of a plan with changes" passes
- [ ] 12.2 Scenario "Changes outside any module" passes
- [ ] 12.3 Scenario "Outputs of a plan without changes" passes
- [ ] 12.4 Scenario "The plan's text is shown under the stage's name" passes
- [ ] 12.5 Scenario "The summary of a plan without changes" passes
- [ ] 12.6 Scenario "The summary of changes outside any module" passes
- [ ] 12.7 Scenario "Results are appended, not overwritten" passes

## 13. A plan that can't be trusted stops with its cause and no result

- [ ] 13.1 Scenario "The state can't be read" passes
- [ ] 13.2 Scenario "OpenTofu init fails" passes
- [ ] 13.3 Scenario "OpenTofu plan fails" passes
- [ ] 13.4 Scenario "Reading the saved plan fails" passes
- [ ] 13.5 Scenario "A saved plan from an earlier run is not left behind" passes

## 14. People read "stage", never "root"

- [ ] 14.1 Scenario "No \"root\" in Tackler's own text" passes

## 15. Whole suite and documentation

- [ ] 15.1 `go vet ./...`, `gofmt -l .` (empty), `go test ./cmd/... ./internal/...` and `go test -count=1 ./tests/...` all pass, and `openspec validate --all --strict` passes
- [ ] 15.2 Documentation reflects the change: `docs/design.md` gets a Plan section (command, settings, external calls, results, what Plan never does); CLAUDE.md lists `cmd/stage` (`stage plan <stage>`), `internal/stage`, `internal/run` and the test support `internal/testsupport/fakecli` and `clitest`; README.md says how to run the tests; verified by reading them against specs/stage-plan/spec.md
