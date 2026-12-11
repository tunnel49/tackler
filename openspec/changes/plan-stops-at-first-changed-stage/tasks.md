# Tasks

## 1. Behaviour tests first

- [ ] 1.1 Test support the behaviour tests need, test code only (no production code): `internal/testsupport/fakecli` gains `Rule.Dir` (match only when the call's working directory ends with the given path), as in design.md "Test support additions"; verified by new unit tests in `package fakecli_test` and `go test ./internal/testsupport/...` passing
- [ ] 1.2 Behaviour tests for every scenario written, failing: a separate subagent writes `tests/behaviour/stage/` tests for the `plan-run` scenarios and the new and modified `stage-plan` scenarios, and `tests/behaviour/workflows/` tests that read `.github/workflows/plan.yaml` as text, from specs/plan-run/spec.md, specs/stage-plan/spec.md, design.md and `internal/testsupport` only, one test per scenario, each naming its scenario in a `// Scenario: <name>` comment; existing `stage-plan` tests of the modified and removed requirements are rewritten to the modified and added scenarios (impersonation, new call order), the others stay unchanged and passing; `go test -count=1 ./tests/...` fails for every new or rewritten test because impersonation, `stage plan-run`, the placeholders or `plan.yaml` don't exist yet; commit them

## 2. stage-plan: Plan one stage with `stage plan <stage>` (modified)

- [ ] 2.1 Scenario "Wrong arguments" passes (with `plan-run` no longer a wrong first argument), and "A stage with changes is planned" and "A stage without changes is planned" still pass after the single-stage plan is refactored to return its results (design.md Decision 4)

## 3. stage-plan: The plan acts as the stage's read-only account by impersonation (added, replacing the removed active-account check), and the modified call order

- [ ] 3.1 Scenario "The token is minted by impersonating the stage's read-only account" passes (`gcloud auth list` replaced by `gcloud auth print-access-token --impersonate-service-account=<ro>`, design.md Decision 2)
- [ ] 3.2 Scenario "The account follows the stage" passes
- [ ] 3.3 Scenario "gcloud's active account is not checked" passes
- [ ] 3.4 Scenario "The impersonation fails" passes
- [ ] 3.5 Scenarios "Exact external calls of a plan with changes" and "... without changes" pass (token first, then the impersonated state read)
- [ ] 3.6 Scenario "No writing command is called" passes, and "No lock is taken" still passes
- [ ] 3.7 Scenarios "The stage has no state yet" and "The state can't be read" pass, and the other scenarios of "A plan that can't be trusted stops with its cause and no result" still pass

## 4. stage-plan: OpenTofu gets no GitHub or Gandi credential

- [ ] 4.1 Scenario "The token placeholders are set" passes
- [ ] 4.2 Scenario "The environment can't replace a placeholder" passes

## 5. Run the Plan with `stage plan-run`

- [ ] 5.1 Scenario "Wrong arguments to plan-run" passes
- [ ] 5.2 Scenario "A run that finds no changes succeeds" passes
- [ ] 5.3 Scenario "A run that finds changes succeeds" passes

## 6. The run's settings are checked before anything is called

- [ ] 6.1 Scenario "Run settings are missing" passes
- [ ] 6.2 Scenario "A run setting is malformed" passes

## 7. The run acts as each stage's read-only account only on reaching it

- [ ] 7.1 Scenario "Each stage's calls impersonate its read-only account" passes
- [ ] 7.2 Scenario "OpenTofu gets the token of the stage it plans" passes
- [ ] 7.3 Scenario "The run only mints tokens and reads state" passes
- [ ] 7.4 Scenario "The job's sign-in is not passed to OpenTofu" passes
- [ ] 7.5 Scenario "The impersonation fails" passes
- [ ] 7.6 Scenario "The impersonation gives no token" passes

## 8. Stages are planned in order and the run stops at the first with changes

- [ ] 8.1 Scenario "Exact external calls of a run that stops at stage 1" passes
- [ ] 8.2 Scenario "All stages are planned when none has changes" passes
- [ ] 8.3 Scenario "Each stage is planned with its own key" passes
- [ ] 8.4 Scenario "The stopping stage keeps its saved plan and no other does" passes
- [ ] 8.5 Scenario "Stage 2 is planned from its state alone" passes

## 9. A later stage needs nothing before it is reached

- [ ] 9.1 Scenario "Bootstrapping, stage 0 has changes and the later stages don't exist yet" passes
- [ ] 9.2 Scenario "The key settings are not passed on" passes
- [ ] 9.3 Scenario "A reached stage has no key setting" passes
- [ ] 9.4 Scenario "A reached stage's key setting is malformed" passes
- [ ] 9.5 Scenario "A reached stage's directory is missing" passes

## 10. A stage that can't be planned fails the run

- [ ] 10.1 Scenario "A stage's plan fails" passes
- [ ] 10.2 Scenario "A reached stage has no state" passes
- [ ] 10.3 Scenario "The first stage can't be planned" passes

## 11. The run reports at most one stage to apply

- [ ] 11.1 Scenario "Outputs of a run that stops at a stage" passes
- [ ] 11.2 Scenario "Outputs of a run with nothing to apply" passes
- [ ] 11.3 Scenario "Run outputs are appended, not overwritten" passes

## 12. The run page says what was planned and what comes next

- [ ] 12.1 Scenario "The run page of a run that stops at stage 1" passes
- [ ] 12.2 Scenario "The run page of a run that stops at stage 0" passes
- [ ] 12.3 Scenario "The run page when stage 2 is to apply" passes
- [ ] 12.4 Scenario "The run page when stage 2 is to apply with changes outside any module" passes
- [ ] 12.5 Scenario "The run page when nothing changed" passes
- [ ] 12.6 Scenario "No \"root\" on the run page" passes

## 13. No setting changes which stages are planned or how

- [ ] 13.1 Scenario "Main's selection and refresh settings have no effect" passes

## 14. The Plan workflow only runs the command

- [ ] 14.1 Scenario "The workflow has no inputs and no conditions" passes (`.github/workflows/plan.yaml` written as in design.md Decision 7, with actions pinned by commit hash as in ci.yaml)
- [ ] 14.2 Scenario "The workflow holds no GitHub or Gandi credential" passes
- [ ] 14.3 Scenario "The workflow runs the command once" passes
- [ ] 14.4 Scenario "The workflow signs in once, as the plan environment" passes (`google-github-actions/auth` pinned by commit hash as on main), and actionlint passes on `plan.yaml`

## 15. Whole suite and documentation

- [ ] 15.1 `go vet ./...`, `gofmt -l .` (empty), `go test ./cmd/... ./internal/...` and `go test -count=1 ./tests/...` all pass, and `openspec validate --all --strict` passes
- [ ] 15.2 Documentation reflects the change: `docs/design.md` gets a "Plan run" section (`stage plan-run`, stage order and the stop, acting as each stage's `-ro` by impersonation after the job's single sign-in, settings including `STATE_KEY_<STAGE>`, results, token placeholders, `plan.yaml`, what is not carried over from main), and its Plan section's job description, external calls (impersonated token first, impersonated state read, no `gcloud auth list`), stops and "awaiting the owner" paragraph (impersonation recommended, pending the owner) and the placeholders are updated; CLAUDE.md lists `stage plan-run`, `.github/workflows/plan.yaml`, the `fakecli` option `Dir` and `tests/behaviour/workflows/`; README.md lists `stage plan-run` under commands; verified by reading them against specs/plan-run/spec.md and specs/stage-plan/spec.md
- [ ] 15.3 At archive, the `stage-plan` spec's Purpose conventions no longer say `gcloud` answers an active account: they say `gcloud auth print-access-token --impersonate-service-account=tackler-resman-ro@example-seed.iam.gserviceaccount.com` prints `ya29.example-token` (a delta can't change a Purpose; design.md Risks)
