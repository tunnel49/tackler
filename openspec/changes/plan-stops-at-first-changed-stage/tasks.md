# Tasks

## 1. Behaviour tests first

- [ ] 1.1 Test support the behaviour tests need, test code only (no production code): `internal/testsupport/fakecli` gains `Rule.Dir` (match only when the call's working directory ends with the given path), `Rule.Times` (match only the first N calls the rule matched, counted from the call log) and `Call.Files` (content of each existing regular file an argument, or the text after its first `=`, names at the time of the call), as in design.md "Test support additions"; verified by new unit tests in `package fakecli_test` and `go test ./internal/testsupport/...` passing
- [ ] 1.2 Behaviour tests for every scenario written, failing: a separate subagent writes `tests/behaviour/stage/` tests for the `plan-run` scenarios and the new and modified `stage-plan` scenarios, and `tests/behaviour/workflows/` tests that read `.github/workflows/plan.yaml` as text, from specs/plan-run/spec.md, specs/stage-plan/spec.md, design.md and `internal/testsupport` only, one test per scenario, each naming its scenario in a `// Scenario: <name>` comment; existing `stage-plan` tests stay unchanged and passing; `go test -count=1 ./tests/...` fails for every new test because `stage plan-run`, the placeholders or `plan.yaml` don't exist yet; commit them

## 2. stage-plan: Plan one stage with `stage plan <stage>` (modified)

- [ ] 2.1 Scenario "Wrong arguments" passes (with `plan-run` no longer a wrong first argument), and "A stage with changes is planned" and "A stage without changes is planned" still pass after the single-stage plan is refactored to return its results (design.md Decision 4)

## 3. stage-plan: OpenTofu gets no GitHub or Gandi credential

- [ ] 3.1 Scenario "The token placeholders are set" passes
- [ ] 3.2 Scenario "The environment can't replace a placeholder" passes

## 4. Run the Plan with `stage plan-run`

- [ ] 4.1 Scenario "Wrong arguments to plan-run" passes
- [ ] 4.2 Scenario "A run that finds no changes succeeds" passes
- [ ] 4.3 Scenario "A run that finds changes succeeds" passes

## 5. The run's settings are checked before anything is called

- [ ] 5.1 Scenario "Run settings are missing" passes
- [ ] 5.2 Scenario "The identity provider is malformed" passes

## 6. The run becomes each stage's read-only identity only on reaching it

- [ ] 6.1 Scenario "The sign-in for a stage" passes
- [ ] 6.2 Scenario "The credential configuration names the stage's read-only account" passes
- [ ] 6.3 Scenario "No credential file is left behind" passes
- [ ] 6.4 Scenario "The request token is not shown or passed on" passes
- [ ] 6.5 Scenario "The sign-in fails" passes
- [ ] 6.6 Scenario "The sign-in does not give the stage's identity" passes

## 7. Stages are planned in order and the run stops at the first with changes

- [ ] 7.1 Scenario "Exact external calls of a run that stops at stage 1" passes
- [ ] 7.2 Scenario "All stages are planned when none has changes" passes
- [ ] 7.3 Scenario "Each stage is planned with its own key" passes
- [ ] 7.4 Scenario "The stopping stage keeps its saved plan and no other does" passes
- [ ] 7.5 Scenario "Stage 2 is planned from its state alone" passes

## 8. A later stage needs nothing before it is reached

- [ ] 8.1 Scenario "Bootstrapping, stage 0 has changes and the later stages don't exist yet" passes
- [ ] 8.2 Scenario "The key settings are not passed on" passes
- [ ] 8.3 Scenario "A reached stage has no key setting" passes
- [ ] 8.4 Scenario "A reached stage's key setting is malformed" passes
- [ ] 8.5 Scenario "A reached stage's directory is missing" passes

## 9. A stage that can't be planned fails the run

- [ ] 9.1 Scenario "A stage's plan fails" passes
- [ ] 9.2 Scenario "A reached stage has no state" passes
- [ ] 9.3 Scenario "The first stage can't be planned" passes

## 10. The run reports at most one stage to apply

- [ ] 10.1 Scenario "Outputs of a run that stops at a stage" passes
- [ ] 10.2 Scenario "Outputs of a run with nothing to apply" passes
- [ ] 10.3 Scenario "Run outputs are appended, not overwritten" passes

## 11. The run page says what was planned and what comes next

- [ ] 11.1 Scenario "The run page of a run that stops at stage 1" passes
- [ ] 11.2 Scenario "The run page of a run that stops at stage 0" passes
- [ ] 11.3 Scenario "The run page when stage 2 is to apply" passes
- [ ] 11.4 Scenario "The run page when stage 2 is to apply with changes outside any module" passes
- [ ] 11.5 Scenario "The run page when nothing changed" passes
- [ ] 11.6 Scenario "No \"root\" on the run page" passes

## 12. No setting changes which stages are planned or how

- [ ] 12.1 Scenario "Main's selection and refresh settings have no effect" passes

## 13. The Plan workflow only runs the command

- [ ] 13.1 Scenario "The workflow has no inputs and no conditions" passes (`.github/workflows/plan.yaml` written as in design.md Decision 7, with actions pinned by commit hash as in ci.yaml)
- [ ] 13.2 Scenario "The workflow holds no GitHub or Gandi credential" passes
- [ ] 13.3 Scenario "The workflow runs the command once" passes, and actionlint passes on `plan.yaml`

## 14. Whole suite and documentation

- [ ] 14.1 `go vet ./...`, `gofmt -l .` (empty), `go test ./cmd/... ./internal/...` and `go test -count=1 ./tests/...` all pass, and `openspec validate --all --strict` passes
- [ ] 14.2 Documentation reflects the change: `docs/design.md` gets a "Plan run" section (`stage plan-run`, stage order and the stop, per-stage sign-in through the credential configuration, settings including `WIF_PROVIDER` and `STATE_KEY_<STAGE>`, results, token placeholders, `plan.yaml`, what is not carried over from main) and its Plan section mentions the placeholders; CLAUDE.md lists `stage plan-run`, `.github/workflows/plan.yaml`, the new `fakecli` options and `tests/behaviour/workflows/`; README.md lists `stage plan-run` under commands; verified by reading them against specs/plan-run/spec.md and specs/stage-plan/spec.md
