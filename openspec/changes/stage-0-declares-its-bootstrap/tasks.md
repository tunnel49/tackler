# Tasks

## 1. Behaviour tests

- [x] 1.1 Behaviour tests for every scenario written, failing: a separate subagent writes them from this change's specs and `internal/testsupport` / `tests/behaviour/stages/` helpers only (scenario files in `tests/behaviour/stages/0-bootstrap/`, Go tests in `tests/behaviour/stages/`), each naming its scenario; run `go test -count=1 ./tests/...` and check each new test fails for the expected reason (no `bootstrap.targets`, no APIs, no folder), then commit them

## 2. Stage 0 names its bootstrap set in a committed file (`bootstrap-targets`)

- [x] 2.1 Scenario "Every entry names a resource of stage 0" passes (`tofu/0-bootstrap/bootstrap.targets` as design.md Decision 1; the text check of Decision 5)
- [x] 2.2 Scenario "An entry that names nothing is refused" passes (the check on a temporary copy with one stale line fails naming it)

## 3. Stage 0 turns on the seed project's APIs its objects use (`stage-code`)

- [x] 3.1 Scenario "The APIs stage 0 uses are turned on in the seed project" passes (`google_project_service.seed`, design.md Decision 3)
- [x] 3.2 Scenario "An API stage 0 stops managing stays on" passes; `depends_on` on the APIs for every seed project resource, checked by a mechanics test in `tofu/0-bootstrap/tests/`

## 4. Stage 0 makes the `units` folder (`stage-code`, `stage-access`)

- [x] 4.1 Scenario "The units folder is made under the organization" passes (`tofu/0-bootstrap/organization.tf`, design.md Decision 4)
- [x] 4.2 Scenario "Stage 0 needs no units folder input" passes (input `units_folder` and its validation removed; the line removed from every scenario and mechanics test file's `variables`)
- [x] 4.3 Scenario "Configured roles reach the read-write identities" passes, with `resman-rw`'s grant on `google_folder.units` by reference (stand-in `name` for the folder, design.md Decision 5)

## 5. The bootstrap set lets Plan and Apply run stage 0 (`bootstrap-targets`)

- [x] 5.1 The harness writes `bootstrap.targets` into the targeted scenario files' `plan_options { target = … }` (design.md Decision 5), unit-tested next to the harness
- [x] 5.2 Scenario "Plan's identities and access are in the bootstrap set" passes
- [x] 5.3 Scenario "Plan finds every key stage 0 names" passes
- [x] 5.4 Scenario "Approved Apply runs act as the read-write identities and find the keys" passes
- [x] 5.5 Scenario "The bootstrap read-write identity gets its configured roles" passes

## 6. The bootstrap set turns on its APIs, is marked and keeps the check (`bootstrap-targets`)

- [x] 6.1 Scenario "The seed project's APIs are in the bootstrap set" passes
- [x] 6.2 Scenario "Created objects carry stage 0's labels" passes
- [x] 6.3 Scenario "A role for a read-only identity is refused in a limited plan" passes

## 7. Whole suite

- [ ] 7.1 `go test ./cmd/... ./internal/...` and `go test -count=1 ./tests/...` (with `tofu` on PATH) pass, every earlier stage scenario unchanged except the removed `units_folder` line and the folder stand-in; `npx -y @fission-ai/openspec@2.3.0 validate --all --strict` passes

## 8. Documentation

- [ ] 8.1 `docs/design.md` (Stage 0: APIs, folder `units`, inputs without `units_folder`; a "Bootstrap set" paragraph pointing at spec `bootstrap-targets`; Tests: the targeted scenarios), `docs/bootstrap.md` ("What main's program did that waits for a later change": the APIs and folder now in stage 0, the first run through `bootstrap.targets` coming in follow-up 1) and `CLAUDE.md` (layout: `tofu/0-bootstrap/` with `organization.tf` and `bootstrap.targets`) describe the change; checked by reading them against the specs
