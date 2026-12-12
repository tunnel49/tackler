# Tasks

Behaviour tests (`tests/behaviour/stage/`, Go, running the built `stage` binary with the fake
`gcloud` and `tofu` from `internal/testsupport/fakecli` and, for stage 2, the fake GitHub API)
check outcomes only. The stage's code in each test is written as files under the temporary
`tofu/<stage>/`; the fake `tofu` answers `show -json` (the state, no plan file) and
`show -json plan.tfplan` separately. No test calls Google Cloud, GitHub or Gandi or holds a
credential. Each task is done when its scenario's test list is empty and its behaviour test
passes unchanged, and `go test ./...` and `go test -count=1 ./tests/...` (with `tofu` on PATH)
pass. Plan and Apply are never run for real.

## 1. Behaviour tests first

- [x] 1.1 Behaviour tests for every scenario written, failing: a separate subagent writes, from this change's specs (`stage-plan`, `plan-run`, `stage-apply` deltas), design.md (Decisions 1 and 6 for the call order and messages) and `internal/testsupport` only, without reading `internal/stage` or `cmd/stage`, one test per scenario, each naming its scenario; `go test -count=1 ./tests/...` fails for each new test for the expected reason (Plan goes on to `tofu plan`, Apply applies or reports a difference) and every other test still passes; commit them

## 2. stage-plan: A stage that would adopt an object is not planned

Each scenario by strict TDD from a test list (red, green, refactor, one case at a time), with unit
tests next to the code for the block finder (design.md Decision 2: files and `.tofu` precedence,
comments, strings, heredocs, nested blocks, JSON forms, literal addresses, unreadable files) and
the state's addresses (Decision 4).

- [x] 2.1 Scenario "The code adopts an object not yet in the state" passes
- [x] 2.2 Scenario "Every object to adopt is named" passes
- [x] 2.3 Scenario "An object already in the state is not adopted again" passes
- [x] 2.4 Scenario "Import blocks in every kind of code file count" passes
- [x] 2.5 Scenario "A commented-out import block does not count" passes
- [x] 2.6 Scenario "The state can't be read for the check" passes

## 3. stage-plan: An adoption Plan can't check is refused

- [ ] 3.1 Scenario "An import block with for_each or a computed address" passes (design.md Decision 3)
- [ ] 3.2 Scenario "A code file Plan can't read" passes (design.md Decision 2)

## 4. stage-plan: A saved plan that adopts is never kept

- [ ] 4.1 Scenario "A saved plan that adopts is not kept" passes (design.md Decision 5)

## 5. plan-run: A stage that can't be planned fails the run

- [ ] 5.1 Scenario "A reached stage would adopt an object" passes; the scenarios "A stage's plan fails", "A reached stage has no state" and "The first stage can't be planned" still pass unchanged

## 6. plan-run: An adoption in a stage not reached does not stop the run

- [ ] 6.1 Scenario "A later stage's adoption waits for that stage" passes

## 7. stage-apply: Apply adopts nothing

- [ ] 7.1 Scenario "The new plan adopts an object" passes (design.md Decision 7)
- [ ] 7.2 Scenario "The approved plan adopts an object" passes
- [ ] 7.3 Scenario "Stage 2 gets no write access for a plan that adopts" passes

## 8. stage-apply: Plans that propose the same changes agree

- [ ] 8.1 Scenarios "Changes outside Tackler to what the code doesn't set are ignored", "An empty map where the state had none is ignored" and "Values known only after apply agree" still pass unchanged (the requirement text only drops import; no code change)

## 9. Documentation

- [ ] 9.1 `docs/design.md`: "Plan" gains the adoption check (the finder, the state listing only when there are `import` blocks, the stop and its message, the backstop on the saved plan) in its external calls and stops, and "What Plan never does" says Plan never adopts; "Plan run" says a reached stage that would adopt stops the run and an unreached one doesn't; "Apply" says Apply stops for a plan that imports, before any write access, and that the comparison no longer agrees on imports
- [ ] 9.2 `docs/owner-review.md`: a section "Change 5b: Plan refuses adoption (`plan-refuses-adoption`)" listing design.md's decisions marked "(decided, owner to review)" (1 with the "refuse every import block" fallback, 2, 3 and its consequence for request 6, 7, 8), and the stop `can't read the code of stage <stage>` for a code file the finder can't read
- [ ] 9.3 `CLAUDE.md`: the `cmd/stage` description says `stage plan` refuses a stage whose code would adopt an object not in its state (and that `stage apply` refuses a plan that imports); verify the whole suite passes and `openspec validate --all --strict` is clean
