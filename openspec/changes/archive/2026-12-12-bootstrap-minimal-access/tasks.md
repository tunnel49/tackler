# Tasks

Behaviour tests (`tests/behaviour/gcp-bootstrap/`, Go, the built `./cmd/gcp-bootstrap` run with
`internal/testsupport/clitest` against the fake `gcloud` of `internal/testsupport/fakecli`;
design.md Decision 7) check outcomes only: who holds what after a run, what the preview prints,
that the preview and every refusal change nothing. Mechanics (command forms, the comparison,
condition flags) get unit tests in `internal/bootstrap` (design.md Decision 8). No test calls
Google Cloud or holds a credential. Each implementation task is strict TDD from a test list
(openspec/config.yaml, `operations.apply.guidance`): one case red, green, refactor, next case.
Run the whole suite (`go test ./...` and `go test -count=1 ./tests/...`) before marking any task
done. Nobody runs the program for real.

## 1. Behaviour tests first

- [x] 1.1 Behaviour tests for every scenario written, failing: a separate subagent writes, from this change's spec (`bootstrap-program`), design.md (Decisions 2 to 7 for settings, reads, the two members and wanted bindings, command forms, output lines and the "set up from main" fixture) and `internal/testsupport` only, without reading any implementation: `tests/behaviour/gcp-bootstrap/` with the fixture, the replay helper ("afterwards X holds Y") and one test per scenario, each naming its scenario in a `// Scenario: <name>` comment; `go test -count=1 ./tests/...` fails for every new test for the expected reason (no `./cmd/gcp-bootstrap`) and every other test still passes; commit them

## 2. bootstrap-program: The bootstrap program stops rather than guess

- [x] 2.1 Scenario "A missing setting stops it before any call" passes (`cmd/gcp-bootstrap`, `internal/bootstrap` settings, design.md Decision 2; unit tests for the message and exit 2)
- [x] 2.2 Scenario "A kept object that can't be found stops it" passes (reads of design.md Decision 3 through `internal/run`, `CLOUDSDK_CORE_PROJECT`; unit test for the not-found test)
- [x] 2.3 Scenario "A kept object found twice stops it" passes
- [x] 2.4 Scenario "A failed read stops it before any change" passes (every read before any change)
- [x] 2.5 Scenario "A failed change stops it" passes (exit 1, `Stopped:` naming the grant, no later change; needs the changes of group 3, so done after 3.2)

## 3. bootstrap-program: The first stage's read-only identity ends with its stage access and no more

- [x] 3.1 Scenario "Missing stage access is given" passes (wanted bindings of design.md Decision 4; additions of Decision 5; unit test pins the bucket condition's text to stage 0's)
- [x] 3.2 Scenario "An organization set up from main loses the read-only identity's extra access" passes (removals, `--condition=None` and inline conditions; unit tests for the policy comparison)
- [x] 3.3 Scenario "Any other grant naming the read-only identity is removed" passes (unit test for `--condition-from-file` with a comma in a condition)
- [x] 3.4 Scenario "Minimal access is left as it is" passes

## 4. bootstrap-program: The plan environment ends able to act as the first stage's read-only identity and holding nothing else

- [x] 4.1 Scenario "Main's extra grants to the plan environment are removed" passes (the `plan` member from the project number and `REPO`)
- [x] 4.2 Scenario "The plan environment is let act as the first stage's read-only identity" passes

## 5. bootstrap-program: The bootstrap program leaves other access alone

- [x] 5.1 Scenario "Other identities and principals keep their grants" passes
- [x] 5.2 Scenario "The plan environment of another repository is not touched" passes

## 6. bootstrap-program: The preview shows the changes and makes none

- [x] 6.1 Scenario "The preview lists the removals" passes (`PLAN=1`, lines and endings of design.md Decision 6)
- [x] 6.2 Scenario "The preview lists the additions" passes
- [x] 6.3 Scenario "The preview of minimal access shows no changes" passes
- [x] 6.4 Scenario "A run prints what the preview showed" passes (additions before removals)

## 7. bootstrap-program: The bootstrap program is tested without Google Cloud

- [x] 7.1 Scenario "The bootstrap tests run without credentials" passes: the bootstrap tests run in CI's existing behaviour step with no Google credential, and no recorded call is unscripted except where a test expects it

## 8. Documentation

- [x] 8.1 `docs/bootstrap.md` (new on spec-first): what the bootstrap program does now (only the access of `tackler-bootstrap-ro` and the `plan` environment; creates nothing), that it is a cut-over step run after the rebuild's Plan replaces main's, and how to run it in Cloud Shell (sign in for the clone only, shallow clone, `PROJECT`/`ORG`/`BILLING` read with gcloud as on main, `PLAN=1` first, then a run); what main's program did that waits for a later change
- [x] 8.2 `docs/design.md`: a section "Bootstrap program (spec: `bootstrap-program`)": the two members it manages exactly, the sweep, reads before changes, the preview, and what is left; "Access" says main's extra grants of the first stage's `-ro` and of the `plan` environment are removed by it and the rest is on the owner's list; "Tests" gains the bootstrap tests
- [x] 8.3 `docs/owner-review.md`: a section "Change 5c: bootstrap minimal access (`bootstrap-minimal-access`)" listing every design.md decision marked "(decided, owner to review)" (Decisions 1, 4 a to c, 5, 9), anything settled while building it, and the updated cut-over list: what 5a's list now leaves to the owner (the first-state and lock grants of `resman-ro` and `workloads-ro`, `resman-ro`'s `outputs/` read, `resman-ro`'s `units` folder roles), and that running the program is itself a cut-over step that breaks main's Plan
- [x] 8.4 `CLAUDE.md`: commands (`cmd/gcp-bootstrap`, logic in `internal/bootstrap`, `PLAN=1` preview) and layout (`tests/behaviour/gcp-bootstrap/`)
