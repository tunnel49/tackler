# Tasks

Behaviour tests (`tests/behaviour/`, built binary with the fakes) check outcomes only: which
stages were planned, with whose access, what the run reports, exit status, run page and outputs.
The mechanics in design.md Decision 9 (exact calls and their order, impersonation, masking, the
environment given to `tofu`) get unit tests next to the code in `internal/stage`, written red
first during TDD in the task of the scenario they serve.

## 1. Behaviour tests first

- [x] 1.1 Test support the behaviour tests need, test code only (no production code): `internal/testsupport/fakecli` gains `Rule.Dir` (match only when the call's working directory ends with the given path), as in design.md "Test support additions"; verified by new unit tests in `package fakecli_test` and `go test ./internal/testsupport/...` passing
- [x] 1.2 Behaviour tests for every scenario written, failing: a separate subagent writes `tests/behaviour/stage/` tests for the `plan-run` scenarios and the new and modified `stage-plan` scenarios, and `tests/behaviour/workflows/` tests that read `.github/workflows/plan.yaml` as text, from specs/plan-run/spec.md, specs/stage-plan/spec.md, design.md and `internal/testsupport` only, one test per scenario, each naming its scenario in a `// Scenario: <name>` comment; they check outcomes as design.md Decision 8 describes (whose access from the fake's per-account tokens), not exact call lists; existing `stage-plan` tests of the modified and removed requirements are rewritten to the modified and added scenarios (the exact-calls and active-account tests are dropped from the behaviour suite, their call shapes going to unit tests in 2.x), the others stay unchanged and passing; `go test -count=1 ./tests/...` fails for every new or rewritten test because impersonation, `stage plan-run`, the placeholders or `plan.yaml` don't exist yet; commit them

## 2. Mechanics, unit tests in `internal/stage` (design.md Decision 9)

- [x] 2.1 Unit tests for the calls of one stage: exactly `gcloud auth print-access-token --impersonate-service-account=<ro>`, then the state describe with `--impersonate-service-account=<ro>`, then `tofu init/plan/show` with their exact arguments; no `gcloud auth list` or any other `gcloud` call; each `gcloud` call names `<ro>` exactly once; `tofu show` only when `tofu plan` exits 2; a stop after the token or the state read makes none of the later calls
- [x] 2.2 Unit tests for the impersonation failure: a non-zero exit or an empty token from call 1 gives the message `can't act as <ro>; check that the job is signed in and that stage 0-bootstrap lets it impersonate <ro>` and no further call
- [x] 2.3 Unit tests for token masking: `::add-mask::<token>` on stdout right after the token is minted and before any `tofu` call; the token in no call argument, output or summary
- [x] 2.4 Unit tests for the environment given to `tofu` (`TofuEnvironment`): `GOOGLE_OAUTH_ACCESS_TOKEN` is the stage's token; `GOOGLE_*`, `CLOUDSDK_*`, `ACTIONS_ID_TOKEN_REQUEST_*`, `TF_VAR_token_*`, `GANDI_*`, `GITHUB_TOKEN`, `GH_TOKEN` and `STATE_KEY*` removed; `TF_VAR_token_repos`, `TF_VAR_token_labels`, `TF_VAR_token_planning`, `TF_VAR_token_gandi` set to `none` exactly once each, even with duplicates in the input
- [x] 2.5 Unit tests for the environment given to `gcloud`: the job's sign-in variables kept (`CLOUDSDK_AUTH_CREDENTIAL_FILE_OVERRIDE`), every `STATE_KEY*` removed
- [x] 2.6 Unit tests for the run's calls: the calls of each reached stage one stage after the other, stopping after the first stage with changes; no call before stage S's first call names S's account, state object, key (`key-<n>`) or directory; no later stage's account is named in a run that stops early or fails

## 3. stage-plan: Plan one stage with `stage plan <stage>` (modified)

- [x] 3.1 Scenario "Wrong arguments" passes (with `plan-run` no longer a wrong first argument), and "A stage with changes is planned" and "A stage without changes is planned" still pass after the single-stage plan is refactored to return its results (design.md Decision 4)

## 4. stage-plan: The plan uses only the stage's read-only access (added, replacing the removed active-account check)

- [x] 4.1 Scenario "A stage is planned with its read-only access" passes (with unit tests 2.1, 2.3, 2.4)
- [x] 4.2 Scenario "The read-only access follows the stage" passes
- [x] 4.3 Scenario "The job need not be signed in as the read-only account" passes
- [x] 4.4 Scenario "The read-only access can't be obtained" passes (with unit test 2.2)

## 5. stage-plan: The plan reads nothing but its own stage's state (added, replacing the removed exact-calls requirement)

- [x] 5.1 Scenario "Only the stage's own state is read" passes
- [x] 5.2 Scenario "Another stage's state is not read" passes

## 6. stage-plan: Plan creates and changes nothing (modified)

- [x] 6.1 Scenario "No writing command is called" passes, and "No lock is taken" still passes

## 7. stage-plan: A stage with no state is not planned, and a plan that can't be trusted stops (modified)

- [x] 7.1 Scenario "The stage has no state yet" passes
- [x] 7.2 Scenario "The state can't be read" passes, and the other scenarios of "A plan that can't be trusted stops with its cause and no result" still pass

## 8. stage-plan: OpenTofu gets no GitHub or Gandi credential

- [x] 8.1 Scenario "The token placeholders are set" passes (with unit test 2.4)
- [x] 8.2 Scenario "The environment can't replace a placeholder" passes

## 9. Run the Plan with `stage plan-run`

- [x] 9.1 Scenario "Wrong arguments to plan-run" passes
- [x] 9.2 Scenario "A run that finds no changes succeeds" passes
- [x] 9.3 Scenario "A run that finds changes succeeds" passes

## 10. The run's settings are checked before anything is called

- [x] 10.1 Scenario "Run settings are missing" passes
- [x] 10.2 Scenario "A run setting is malformed" passes

## 11. Stages are planned in order and the run stops at the first with changes

- [x] 11.1 Scenario "Planning stops at the first stage with changes" passes (with unit test 2.6)
- [x] 11.2 Scenario "All stages are planned when none has changes" passes
- [x] 11.3 Scenario "Each stage is planned with its own key" passes
- [x] 11.4 Scenario "The stopping stage keeps its saved plan and no other does" passes
- [x] 11.5 Scenario "Stage 2 is planned from its state alone" passes

## 12. Each stage is planned with only its own read-only access

- [x] 12.1 Scenario "Each stage is planned with only that stage's read-only access" passes
- [x] 12.2 Scenario "A later stage's access is not used before that stage is reached" passes (with unit test 2.6)
- [x] 12.3 Scenario "The job's sign-in is left as it was" passes
- [x] 12.4 Scenario "The job's own credentials don't reach OpenTofu" passes (with unit tests 2.4, 2.5)
- [x] 12.5 Scenario "A stage's read-only access can't be obtained" passes

## 13. A later stage needs nothing before it is reached

- [x] 13.1 Scenario "Bootstrapping, stage 0 has changes and the later stages don't exist yet" passes
- [x] 13.2 Scenario "A reached stage has no key setting" passes
- [x] 13.3 Scenario "A reached stage's key setting is malformed" passes
- [x] 13.4 Scenario "A reached stage's directory is missing" passes

## 14. A stage that can't be planned fails the run

- [x] 14.1 Scenario "A stage's plan fails" passes
- [x] 14.2 Scenario "A reached stage has no state" passes
- [x] 14.3 Scenario "The first stage can't be planned" passes

## 15. The run reports at most one stage to apply

- [x] 15.1 Scenario "Outputs of a run that stops at a stage" passes
- [x] 15.2 Scenario "Outputs of a run with nothing to apply" passes
- [x] 15.3 Scenario "Run outputs are appended, not overwritten" passes

## 16. The run page says what was planned and what comes next

- [x] 16.1 Scenario "The run page of a run that stops at stage 1" passes
- [x] 16.2 Scenario "The run page of a run that stops at stage 0" passes
- [x] 16.3 Scenario "The run page when stage 2 is to apply" passes
- [x] 16.4 Scenario "The run page when stage 2 is to apply with changes outside any module" passes
- [x] 16.5 Scenario "The run page when nothing changed" passes
- [x] 16.6 Scenario "No \"root\" on the run page" passes

## 17. No setting changes which stages are planned or how

- [x] 17.1 Scenario "Main's selection and refresh settings have no effect" passes

## 18. The Plan workflow only runs the command

- [x] 18.1 Scenario "The workflow has no inputs and no conditions" passes (`.github/workflows/plan.yaml` written as in design.md Decision 7, with actions pinned by commit hash as in ci.yaml)
- [x] 18.2 Scenario "The workflow holds no GitHub or Gandi credential" passes
- [x] 18.3 Scenario "The workflow runs the command once" passes
- [x] 18.4 Scenario "The workflow signs in once, as the plan environment" passes (`google-github-actions/auth` pinned by commit hash as on main), and actionlint passes on `plan.yaml`

## 19. Whole suite and documentation

- [x] 19.1 `go vet ./...`, `gofmt -l .` (empty), `go test ./cmd/... ./internal/...` and `go test -count=1 ./tests/...` all pass, and `openspec validate --all --strict` passes
- [x] 19.2 Documentation reflects the change: `docs/design.md` gets a "Plan run" section (`stage plan-run`, stage order and the stop, each stage planned with its own read-only access, obtained by impersonation after the job's single sign-in, settings including `STATE_KEY_<STAGE>`, results, token placeholders, `plan.yaml`, what is not carried over from main), and its Plan section's job description, external calls (impersonated token first, impersonated state read, no `gcloud auth list`), stops, its "awaiting the owner" paragraph (now: impersonation, decided) and the placeholders are updated; CLAUDE.md lists `stage plan-run`, `.github/workflows/plan.yaml`, the `fakecli` option `Dir` and `tests/behaviour/workflows/`, and says behaviour tests check outcomes while call mechanics get unit tests; README.md lists `stage plan-run` under commands; verified by reading them against specs/plan-run/spec.md, specs/stage-plan/spec.md and design.md
- [x] 19.3 At archive, the `stage-plan` spec's Purpose conventions no longer say `gcloud` answers an active account: they say the stage's read-only access can be obtained (a delta can't change a Purpose; design.md Risks)
