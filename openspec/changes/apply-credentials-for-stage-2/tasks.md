# Tasks

Behaviour tests (`tests/behaviour/`, built binaries with the fakes) check outcomes only: which
module got which credential from which App with which permissions, when write access exists,
what is masked, revoked, refused and shown. The mechanics in design.md (the JWT, the KMS and
Secret Manager calls, the GitHub requests, the order of Decision 5, the module table) get unit
tests in `internal/apptoken` and `internal/stage`, written red first during TDD in the task of
the scenario they serve (design.md Decision 12). No test mints a real token or calls Google
Cloud, GitHub or Gandi. Run the whole suite (`go test ./...`, and `go test -count=1
./tests/...`) before marking any task done.

## 1. Test support and behaviour tests first

- [x] 1.1 Fake GitHub Apps, test code only: `githubapi.SetApp`, JWT acceptance by client ID and KMS signature, `GET /orgs/{org}/installation`, `POST /app/installations/{id}/access_tokens` (permissions checked against the App's, 422 otherwise), `DELETE /installation/token`, `RefuseToken`, `FailRevoke` and `Tokens()` (design.md Decision 12); verified by new unit tests in `package githubapi_test` and the existing ones still passing
- [x] 1.2 `fakecli` `Answer.ArgFiles`, test code only: content written to the path an argument such as `--signature-file=<path>` names; verified by a new unit test in `package fakecli_test` and the existing ones still passing
- [x] 1.3 Config data: main's `config/github/apps/readonly.json`, `repos.json`, `labels.json` and `planning.json` added unchanged (`git show origin/main:config/github/apps/<role>.json`); verified by `diff` against `origin/main`
- [x] 1.4 Behaviour tests for every scenario written, failing: a separate subagent writes, from this change's specs/stage-apply/spec.md, design.md (Decision 1 for "a valid stage 2 apply", Decisions 4 to 7 and 10 for the calls and files the fakes must answer, Decision 12) and `internal/testsupport` only, without reading the implementation: a shared helper for a valid stage 2 apply and one test per new or changed command scenario in `tests/behaviour/stage/` (named `credentials_test.go` or alike), and the changed workflow scenarios in `tests/behaviour/workflows/apply_test.go`; it removes the test of the removed scenario "Stage 2 is refused"; each test names its scenario in a `// Scenario: <name>` comment; `go test -count=1 ./tests/...` fails for every new or changed test, for the reason expected (stage 2 still refused, no `KEYRING` in `apply.yaml`), and every other test still passes; commit them

## 2. Mechanics, unit tests (design.md Decision 12)

- [x] 2.1 Unit tests in `internal/apptoken` for the login: JWT header and claims with an injected clock, base64url without padding; the KMS key lookup by label (one, none, two keys), the highest enabled version, the `asymmetric-sign` call and its argument order, the temporary input file (mode `0600` in a `0700` directory, removed afterwards), a refused signature
- [x] 2.2 Unit tests in `internal/apptoken` for tokens: the installation and token requests (method, path, headers, body, 30-second timeout, no redirect followed) against an `httptest.Server`; an answer with other permissions than asked is refused and that token revoked; revocation requests and their failures; no error carries a response body, a token or a login
- [x] 2.3 Unit tests in `internal/stage` for the module table (Decision 4): the read half of each manifest, the write permissions, the inputs `TF_VAR_token_<module>` and `TF_VAR_token_gandi`, modules without a row getting nothing; W from the approved plan only, ignoring every setting
- [ ] 2.4 Unit tests in `internal/stage` for the order of Decision 5: no write credential and no `gandi-write` read before the comparison agrees, `gandi-write` only when `dns` ∈ W; `TofuEnvironment` with credentials (each value only in its own input, `tofu show` with placeholders only, every dropped prefix still dropped); revocation armed on every path once the first token is asked for
- [ ] 2.5 Unit tests in `internal/stage` for the stage 2 settings and config checks (Decision 10), the stop messages and the warning (Decisions 8, 9), and the run page section with sorted lists and `none`

## 3. stage-apply: Stage 2's settings are checked before anything is called

- [x] 3.1 Scenario "Stage 2's settings are missing or malformed" passes (with unit test 2.5)
- [x] 3.2 Scenario "An App's manifest or client ID is missing" passes

## 4. stage-apply: Stage 2 is not applied yet (removed)

- [x] 4.1 The stage 2 refusal is gone from `internal/stage/apply.go` together with its unit test, and the removed scenario's behaviour test is gone (task 1.4); verified by `grep -rn "can't be applied yet" internal tests` finding nothing and every other test still passing

## 5. stage-apply: Stage 2 is applied with a credential for each module

- [ ] 5.1 Scenario "Stage 2 is applied" passes (new `internal/apptoken`, used by `internal/stage`; with unit tests 2.1 to 2.4)
- [ ] 5.2 Scenario "The new plan reads every module with read access" passes
- [ ] 5.3 Scenario "Changed modules are applied with write access" passes

## 6. stage-apply: Write access only for the modules the approved plan changes, after the plans agree

- [ ] 6.1 Scenario "Nothing set when Apply starts widens write access" passes (with unit test 2.3)
- [ ] 6.2 Scenario "A plan that changes no credentialed module gives no write access" passes
- [ ] 6.3 Scenario "Plans that differ give no write access" passes (with unit test 2.4)

## 7. stage-apply: A module's credential reaches only that module

- [ ] 7.1 Scenario "Each credential reaches one module only" passes
- [ ] 7.2 Scenario "Stages 0 and 1 get no module credential" passes

## 8. stage-apply: App keys stay in Cloud KMS

- [ ] 8.1 Scenario "Each App's login is signed by its own key" passes (with unit test 2.1)
- [ ] 8.2 Scenario "No private key reaches the job" passes

## 9. stage-apply: Module credentials never show

- [ ] 9.1 Scenario "Module credentials are masked and not shown" passes
- [ ] 9.2 Scenario "Module credentials are not shown when Apply fails" passes

## 10. stage-apply: Every GitHub token the run made is revoked

- [ ] 10.1 Scenario "Tokens are revoked after an apply" passes (with unit test 2.2)
- [ ] 10.2 Scenario "Tokens are revoked when the plans differ" passes
- [ ] 10.3 Scenario "Tokens are revoked when the apply fails" passes
- [ ] 10.4 Scenario "A token that can't be revoked is a warning" passes

## 11. stage-apply: A credential that can't be obtained stops Apply before anything is written

- [ ] 11.1 Scenario "A read credential can't be obtained" passes (with unit test 2.5)
- [ ] 11.2 Scenario "A write credential can't be obtained" passes
- [ ] 11.3 Scenario "An App's login can't be signed" passes

## 12. stage-apply: The run page names the modules given write access

- [ ] 12.1 Scenario "The run page lists write access" passes
- [ ] 12.2 Scenario "The write access section stays when the apply fails" passes
- [ ] 12.3 Scenario "No write access is said too" passes

## 13. stage-apply: Apply uses only the stage's read-write access (modified)

- [ ] 13.1 Scenario "Stage 2 is applied with its read-write access" passes, and the four unchanged scenarios of this requirement still pass

## 14. stage-apply: The Apply workflow only runs the commands (modified)

- [ ] 14.1 Scenario "Apply's workflow holds no GitHub or Gandi credential" passes as modified (`apply.yaml`'s header reworded as design.md Decision 11)
- [ ] 14.2 Scenario "Apply is told the stage by the opened plan" passes as modified
- [ ] 14.3 Scenario "Apply gets the same inputs as Plan" passes as modified (`KEYRING: ${{ vars.GCP_KMS_KEYRING }}` in the `stage apply` step), the four unchanged scenarios still pass, and actionlint passes on `apply.yaml`

## 15. Whole suite and documentation

- [ ] 15.1 `go vet ./...`, `gofmt -l .` (empty), `go test ./cmd/... ./internal/...`, `go test -count=1 ./tests/...` and actionlint all pass, and `openspec validate --all --strict` passes
- [ ] 15.2 `docs/design.md`'s "Apply" section describes stage 2's credentials (the module table; read access for the new plan, write access only after the plans agree, from the approved plan's modules; logins signed by Cloud KMS, keys found by label; Gandi tokens from Secret Manager; masking; revocation and its warning; stops naming the module; the "write access" run page section), drops "Stage 2 is refused for now", and lists main's mint actions under "not carried over"; verified by reading it against this change's spec and design
- [ ] 15.3 CLAUDE.md names `internal/apptoken`, the fake GitHub API's Apps and tokens, `fakecli`'s `ArgFiles` and `config/github/apps/`; README.md says `stage apply` applies every stage, stage 2 with a credential per module; verified by reading them
- [ ] 15.4 `docs/owner-review.md` gets a "Change 4b: apply credentials for stage 2 (`apply-credentials-for-stage-2`)" heading with design.md's Open Questions 1 to 9, each as one short entry (what was decided, the alternative, what changing it touches), and Open Question 10 as still open from main; change 4's entry 3 ("Stage 2 is refused") is marked as replaced by this change; verified by reading it against design.md Open Questions

## Workflow follow-up

- When archiving, add design.md Decision 1's conventions ("a valid stage 2 apply" and the
  token terms) to the Purpose of `openspec/specs/stage-apply/spec.md`, and say there that Apply
  obtains stage 2's module credentials itself; then `openspec validate --all --strict`.
