# Tasks

Behaviour tests (`tests/behaviour/`, built binaries with the fakes) check outcomes only: whether
the stage was applied, with whose access, what is refused and why, what the run page and the
log show. The mechanics in design.md (the exact calls, no `init`, the comparison's rules, the
operator request, the run page table) get unit tests in `internal/stage` and
`internal/operator`, written red first during TDD in the task of the scenario they serve
(design.md Decision 12). Run the whole suite (`go test ./...`, and `go test -count=1
./tests/...`) before marking any task done.

## 1. Test support and behaviour tests first

- [ ] 1.1 Fake GitHub API roles, test code only: `githubapi.SetRole(repo, login, role)` serving `GET /repos/{owner}/{repo}/collaborators/{login}/permission` with `role_name`, 404 for an unknown login, recorded like every request (design.md Decision 12); verified by new unit tests in `package githubapi_test` and the existing ones still passing
- [ ] 1.2 New `internal/testsupport/tofuplan`, test code only: builds `tofu show -json` documents (resource changes with address, actions, before, after, after_unknown, importing, previous_address; output changes) with OpenTofu's field names; verified by its unit tests in `package tofuplan_test` checking the JSON against a document written by hand from OpenTofu's JSON output format
- [ ] 1.3 The workflow tests' line reader moved from `tests/behaviour/workflows/plan_test.go` to a shared helper taking the workflow's file name; verified by every existing workflow test passing unchanged
- [ ] 1.4 Behaviour tests for every scenario written, failing: a separate subagent writes, from specs/stage-apply/spec.md, specs/require-operator/spec.md, specs/stage-plan/spec.md, design.md (Decisions 3, 10, 11 and 12 for setting names, the workflow's shape and how the fakes are used) and `internal/testsupport` only, without reading the implementation: `tests/behaviour/stage/apply_test.go` (one test per `stage-apply` command scenario; the stage directory made with `clitest` `Files` as `plan-id open` leaves it; the approved and new plans made with `tofuplan`), `tests/behaviour/require-operator/` (one test per scenario, with the fake GitHub API), `tests/behaviour/workflows/apply_test.go` (one test per workflow scenario), and the modified "Wrong arguments" of `stage-plan`; each test names its scenario in a `// Scenario: <name>` comment; `go test -count=1 ./tests/...` fails for every new test, and for the reason expected (no `stage apply`, no `require-operator`, no `apply.yaml`); commit them

## 2. Mechanics, unit tests (design.md Decision 12)

- [ ] 2.1 Unit tests in `internal/stage` for the comparison: leaf flattening with `null`, `{}`, `[]` and absent alike; the `after_unknown` overlay; the changed-path rule; creates, updates, deletes, both replace orders, imports, moves, forgets and deposed objects; data sources and no-ops ignored; outputs; differences report top-level attribute names only and no value; malformed JSON is an error
- [ ] 2.2 Unit tests in `internal/stage` for Apply's calls: exactly Decision 4's calls in order, every `gcloud` call impersonating the `-rw` account and none the `-ro`; no `tofu init`; no `-refresh*`, `-lock*` or `-target` argument; the new plan's stdout not passed through and its stderr passed through; `fresh.tfplan` removed at the start once the stage is known, on every stop and after success
- [ ] 2.3 Unit tests in `internal/stage` for Apply's settings order (Decision 3), its messages (Decisions 2, 4, 7, 9) and the run page sections, with `|` and backticks escaped in addresses
- [ ] 2.4 Unit tests in `internal/operator`: the login form; the request (method, path, headers, no redirect followed, timeout) against an `httptest.Server`; 404 as `none`; other statuses, non-JSON and a missing `role_name` as "can't read"; `admin` and `maintain` only; the messages, with a malformed login quoted

## 3. stage-plan: Plan one stage with `stage plan <stage>` (modified)

- [ ] 3.1 Scenario "Wrong arguments" passes as modified (`apply` is no longer a wrong first argument), and every other `stage-plan` scenario still passes

## 4. stage-apply: Apply one stage with `stage apply <stage>`

- [ ] 4.1 Scenario "Plans that agree are applied" passes (with unit tests 2.1, 2.2)
- [ ] 4.2 Scenario "Wrong arguments to apply" passes

## 5. stage-apply: Settings and the approved plan are checked before anything is called

- [ ] 5.1 Scenario "Apply settings are missing" passes (with unit test 2.3)
- [ ] 5.2 Scenario "An apply setting is malformed" passes
- [ ] 5.3 Scenario "Only the stage's own key is needed" passes
- [ ] 5.4 Scenario "Unknown stage to apply" passes
- [ ] 5.5 Scenario "No approved plan in the stage" passes

## 6. stage-apply: Stage 2 is not applied yet

- [ ] 6.1 Scenario "Stage 2 is refused" passes

## 7. stage-apply: Apply uses only the stage's read-write access

- [ ] 7.1 Scenario "The stage is applied with its read-write access" passes (with unit test 2.2)
- [ ] 7.2 Scenario "The job's own credentials don't reach OpenTofu during Apply" passes
- [ ] 7.3 Scenario "The read-write token is masked and not shown" passes
- [ ] 7.4 Scenario "Only the approver's own first run can act as the stage" passes

## 8. stage-apply: Apply goes on only from the state version that was planned

- [ ] 8.1 Scenario "The state has changed since the plan" passes
- [ ] 8.2 Scenario "The state is gone" passes
- [ ] 8.3 Scenario "The state's version can't be read" passes

## 9. stage-apply: Apply plans again against the live objects with the sealed providers

- [ ] 9.1 Scenario "The new plan reads the live objects" passes
- [ ] 9.2 Scenario "The sealed providers are used" passes
- [ ] 9.3 Scenario "The new plan fails" passes
- [ ] 9.4 Scenario "A plan can't be read" passes

## 10. stage-apply: Plans that propose the same changes agree

- [ ] 10.1 Scenario "Changes outside Tackler to what the code doesn't set are ignored" passes (with unit test 2.1)
- [ ] 10.2 Scenario "An empty map where the state had none is ignored" passes
- [ ] 10.3 Scenario "Values known only after apply agree" passes

## 11. stage-apply: Plans that propose different changes stop Apply

- [ ] 11.1 Scenario "The live objects need a change the approver did not see" passes
- [ ] 11.2 Scenario "The live objects no longer need a change the approver saw" passes
- [ ] 11.3 Scenario "An attribute the code sets was changed outside Tackler" passes
- [ ] 11.4 Scenario "Another action on the same object" passes
- [ ] 11.5 Scenario "Another planned value" passes
- [ ] 11.6 Scenario "Another output change" passes

## 12. stage-apply: A difference is shown by name, never by value

- [ ] 12.1 Scenario "The run page lists the differences" passes (with unit test 2.3)
- [ ] 12.2 Scenario "No value is shown" passes
- [ ] 12.3 Scenario "The message says what to do next" passes

## 13. stage-apply: Apply applies its own plan, never the sealed one

- [ ] 13.1 Scenario "The new plan is what is applied" passes
- [ ] 13.2 Scenario "The state lock is held" passes
- [ ] 13.3 Scenario "The run page says the stage was applied" passes

## 14. stage-apply: A failed apply says what was done

- [ ] 14.1 Scenario "The apply fails" passes

## 15. stage-apply: The state and plans are encrypted with the stage's key

- [ ] 15.1 Scenario "Apply's encryption uses the stage's key" passes

## 16. stage-apply: People read "stage", never "root", in Apply's text

- [ ] 16.1 Scenario "No \"root\" in Apply's text" passes

## 17. require-operator: Check the person who started the run with `require-operator`

- [ ] 17.1 Scenario "An operator is let through" passes (`cmd/require-operator` thin, logic in `internal/operator`; with unit test 2.4)
- [ ] 17.2 Scenario "Wrong arguments to require-operator" passes
- [ ] 17.3 Scenario "A setting is missing for the operator check" passes

## 18. require-operator: Only an Admin or Maintainer may go on

- [ ] 18.1 Scenario "A Maintainer is let through" passes
- [ ] 18.2 Scenario "Someone without the role is stopped" passes
- [ ] 18.3 Scenario "Someone GitHub doesn't know is stopped" passes
- [ ] 18.4 Scenario "A bot is stopped without asking" passes

## 19. require-operator: Only the person's role is read, with the job's token

- [ ] 19.1 Scenario "Only the role is read" passes
- [ ] 19.2 Scenario "The token is not shown by the operator check" passes

## 20. require-operator: A role that can't be read stops the run

- [ ] 20.1 Scenario "GitHub can't be read for the role" passes

## 21. stage-apply: The Apply workflow only runs the commands

- [ ] 21.1 Scenario "Apply starts by hand with a plan ID" passes (`.github/workflows/apply.yaml` as in design.md Decision 11, block style)
- [ ] 21.2 Scenario "Apply's workflow holds no GitHub or Gandi credential" passes
- [ ] 21.3 Scenario "Apply's steps run in order" passes (`actions/download-artifact` pinned by the commit hash of a release checked against its releases page, not memory; `checkout` and `google-github-actions/auth` pinned as in `plan.yaml`)
- [ ] 21.4 Scenario "The plan ID never reaches a shell line" passes
- [ ] 21.5 Scenario "Apply is told the stage by the opened plan" passes
- [ ] 21.6 Scenario "Plan and Apply never run at the same time" passes
- [ ] 21.7 Scenario "Apply gets the same inputs as Plan" passes, and actionlint passes on `apply.yaml`

## 22. Whole suite and documentation

- [ ] 22.1 `go vet ./...`, `gofmt -l .` (empty), `go test ./cmd/... ./internal/...`, `go test -count=1 ./tests/...` and actionlint all pass, and `openspec validate --all --strict` passes
- [ ] 22.2 `docs/design.md` gets an "Apply" section (the workflow's order: operator, plan ID, fetch, open, sign-in, `stage apply`; the `-rw` account by impersonation and who Google gives it to; the state version check; the new plan against the live objects with the sealed providers; the comparison and issue 35's case; what is shown and never shown; applying the new plan with the lock; a failed apply; stage 2 refused until module tokens exist; `require-operator`; the shared concurrency group; what is not carried over from main), and "Seal and plan ID"'s "How Apply is meant to wire them" points at it; verified by reading it against specs/stage-apply/spec.md, specs/require-operator/spec.md and design.md
- [ ] 22.3 CLAUDE.md lists `stage apply <stage>` (logic in `internal/stage`), `cmd/require-operator` (logic in `internal/operator`), `.github/workflows/apply.yaml`, `githubapi` roles and `internal/testsupport/tofuplan`; README.md lists `stage apply` and `require-operator` under commands; verified by reading them
- [ ] 22.4 `docs/owner-review.md` gets a "Change 4: apply verifies the plan (`apply-verifies-the-plan`)" heading with design.md's Open Questions 1 to 8, each as one short entry (what was decided, the alternative, what changing it touches), and a line that stage 2's module tokens are the follow-up change; verified by reading it against design.md Open Questions

## Workflow follow-up

- The follow-up change (request point 8) mints each changed module's App token and the Gandi
  write token, gives every other module read access for the new plan, revokes them all when the
  run ends, and removes the requirement "Stage 2 is not applied yet".
