# Tasks

Behaviour tests (`tests/behaviour/`, built binaries with the fakes) check outcomes only: what is
sealed and kept, the plan ID on the run page, what `plan-id` accepts, refuses and reports. The
mechanics in design.md (record format, hash, ID parsing, the GitHub request, the order of
`open`'s checks, file modes) get unit tests in `internal/planid` and `internal/stage`, written
red first during TDD in the task of the scenario they serve (design.md Decision 8). Run the
whole suite (`go test ./...`, and `go test -count=1 ./tests/...`) before marking any task done.

## 1. Test support and behaviour tests first

- [x] 1.1 Fake GitHub API, test code only: `internal/testsupport/githubapi` as in design.md Decision 7 (an `httptest.Server` serving `GET /repos/{owner}/{repo}/actions/runs/{id}` from runs the test sets, 404 for unknown runs and other paths, a failure mode with status and body, every request recorded with method, path and bearer token), standard library only; verified by its unit tests in `package githubapi_test` and `go test ./internal/testsupport/...` passing
- [x] 1.2 `clitest.Options.Prepare` (design.md Decision 7), test code only, run in the working directory after `Dirs` and `Files` and before the command; verified by a new unit test in `package clitest_test` that makes a symbolic link and a copied file with it
- [x] 1.3 Behaviour tests for every scenario written, failing: a separate subagent writes, from specs/plan-id/spec.md, specs/plan-run/spec.md, design.md (Decisions 5 to 7 for setting names, the sealed paths and how the fakes are used) and `internal/testsupport` only, without reading the implementation: `tests/behaviour/plan-id/` (one test per `plan-id` scenario; "a sealed plan" made by running the built `stage plan-run` with the fakes and copying its `sealed-plan/` with `Prepare`, the plan ID read from its run page), the new `plan-run` scenarios in `tests/behaviour/stage/`, and the new workflow scenario in `tests/behaviour/workflows/`; each test names its scenario in a `// Scenario: <name>` comment; the existing plan-run tests' valid run gains `GITHUB_RUN_ID=555` and `GITHUB_SHA=aaaabbbbccccddddeeeeffff0000111122223333` (the modified convention) and stay otherwise unchanged and passing; `go test -count=1 ./tests/...` fails for every new test because `plan-id`, the seal and the upload step don't exist yet, and for the reason expected; commit them

## 2. Mechanics, unit tests (design.md Decision 8)

- [x] 2.1 Unit tests in `internal/planid` for the hash: line format `<path>\x00<sha256 hex>\n`, sorted by path, first 16 hex digits; the same files give the same hash whatever the listing order; a changed byte, an added, removed or renamed file each change it; modes and times don't
- [x] 2.2 Unit tests for plan ID parsing and its message: white space and upper case forgiven; leading zero, missing or extra digits, non-hex, a leading dash refused; the value quoted with `%q` and cut to 80 characters, so the message is one line
- [ ] 2.3 Unit tests for the seal: sealed paths rule; only the stage's `plan.tfplan` (required), `.terraform.lock.hcl` and `.terraform/**` (optional) copied, links followed; the record's exact JSON (field names, two-space indent, final newline, `[]` for no modules)
- [ ] 2.4 Unit tests for the run check given a decoded run: the order and message of each check in design.md Decision 6's table; and for the request against an `httptest.Server`: method, path, the three headers, no redirect followed, timeout, 404 versus other statuses, a body that isn't JSON or names another run
- [ ] 2.5 Unit tests for `open`: the order of its nine steps; the `Lstat` walk refusing links, other files and directories outside the stage directory, and ignoring empty directories inside it; the strict record reading; files placed with mode 0644 and 0755 under `.terraform/providers/`; nothing placed or written when any step before the last fails
- [ ] 2.6 Unit tests in `internal/stage` for the run's part: `sealed-plan/` removed at the start and on every stop, written only when a stage has changes, after the last stage is planned and before the results; a failure writing the results removes it

## 3. plan-run: The run's settings are checked before anything is called (modified)

- [ ] 3.1 Scenario "The run's number or commit is missing or malformed" passes, and "Run settings are missing" and "A run setting is malformed" still pass

## 4. plan-run: A run with a stage to apply seals it for Apply

- [ ] 4.1 Scenario "The stage to apply is sealed" passes (with unit tests 2.3, 2.6)
- [ ] 4.2 Scenario "The record tells Apply what was planned" passes (needs `plan-id open`, 9.4)
- [ ] 4.3 Scenario "A stale sealed plan is replaced" passes

## 5. plan-run: The run page shows the plan ID and how to apply it

- [ ] 5.1 Scenario "The plan ID on the run page" passes (with unit test 2.1)
- [ ] 5.2 Scenario "The plan ID is shown once" passes

## 6. plan-run: Nothing is kept for Apply when there is nothing to apply

- [ ] 6.1 Scenario "No plan ID when nothing changed" passes
- [ ] 6.2 Scenario "No plan ID when the run stops" passes

## 7. plan-run: The plan ID changes with anything sealed

- [ ] 7.1 Scenario "The same seal gives the same plan ID" passes
- [ ] 7.2 Scenario "A different seal gives a different plan ID" passes

## 8. plan-run: The Plan workflow only runs the command (modified)

- [ ] 8.1 Scenario "The workflow keeps the sealed plan for a day" passes (upload step as in design.md Decision 5, `actions/upload-artifact` pinned by commit hash of a release checked against its releases page, not memory), the four existing workflow scenarios still pass, and actionlint passes on `plan.yaml`

## 9. plan-id: Check a plan ID with `plan-id check-run` and `plan-id open <dir>`

- [ ] 9.1 Scenario "Wrong arguments to plan-id" passes (`cmd/plan-id` thin, logic in `internal/planid`)
- [ ] 9.2 Scenario "A setting is missing" passes
- [ ] 9.3 Scenario "An acceptable run is accepted" passes
- [ ] 9.4 Scenario "A sealed plan is opened" passes

## 10. plan-id: A plan ID is read as people type it

- [ ] 10.1 Scenario "A pasted plan ID with spaces and upper case is checked" passes (with unit test 2.2)
- [ ] 10.2 Scenario "A pasted plan ID with spaces and upper case is opened" passes

## 11. plan-id: Something that is not a plan ID is refused

- [ ] 11.1 Scenario "Not a plan ID" passes (with unit test 2.2)
- [ ] 11.2 Scenario "Not a plan ID when opening" passes
- [ ] 11.3 Scenario "A plan ID can't add lines to the log" passes

## 12. plan-id: The Plan run is checked before anything is fetched

- [ ] 12.1 Scenario "Only the plan ID's run is read" passes (with unit test 2.4)
- [ ] 12.2 Scenario "The token is not shown" passes

## 13. plan-id: Each way a Plan run is unacceptable is refused with its own message

- [ ] 13.1 Scenario "A run started by hand is accepted" passes
- [ ] 13.2 Scenario "The run is not found" passes
- [ ] 13.3 Scenario "The run is of another repository" passes
- [ ] 13.4 Scenario "The run is not a Plan run" passes
- [ ] 13.5 Scenario "The run did not plan main" passes
- [ ] 13.6 Scenario "The run was not started by a merge or by hand" passes
- [ ] 13.7 Scenario "The run has not finished" passes
- [ ] 13.8 Scenario "The run did not succeed" passes
- [ ] 13.9 Scenario "Main has moved since the plan" passes
- [ ] 13.10 Scenario "GitHub can't be read" passes

## 14. plan-id: The fetched files are opened only if they are exactly what the plan ID names

- [ ] 14.1 Scenario "A changed sealed file is refused" passes (with unit test 2.1)
- [ ] 14.2 Scenario "A removed sealed file is refused" passes
- [ ] 14.3 Scenario "An added file is refused" passes
- [ ] 14.4 Scenario "Another hash is refused" passes
- [ ] 14.5 Scenario "An empty or missing directory is refused" passes

## 15. plan-id: Nothing outside the seal is accepted

- [ ] 15.1 Scenario "A file outside the seal is refused" passes (with unit test 2.5)
- [ ] 15.2 Scenario "A symbolic link is refused" passes

## 16. plan-id: The record must belong to the plan ID's run and Apply's commit

- [ ] 16.1 Scenario "The files of another run" passes
- [ ] 16.2 Scenario "Apply runs at another commit" passes

## 17. plan-id: An opened plan tells Apply its stage, state generation and modules and is laid over the checkout

- [ ] 17.1 Scenario "Outputs of an opened plan" passes
- [ ] 17.2 Scenario "The sealed files are laid over the checkout" passes (with unit test 2.5)
- [ ] 17.3 Scenario "A stage 2 plan's modules" passes

## 18. plan-id: A refused plan tells Apply nothing

- [ ] 18.1 Scenario "A refused open reports and places nothing" passes
- [ ] 18.2 Scenario "A refused check reports nothing" passes

## 19. Whole suite and documentation

- [ ] 19.1 `go vet ./...`, `gofmt -l .` (empty), `go test ./cmd/... ./internal/...`, `go test -count=1 ./tests/...` and actionlint all pass, and `openspec validate --all --strict` passes
- [ ] 19.2 `docs/design.md` gets a "Seal and plan ID" section (what `stage plan-run` seals and when, `sealed-plan/` and the artifact `plan` kept one day, the plan ID's form, `plan-id check-run` and `plan-id open` and what each refuses, nothing outside the seal accepted as a correction to main, how Apply is meant to wire them, what is not carried over from main), and its "Plan run" section names the two new settings and the plan ID on the run page; verified by reading it against specs/plan-id/spec.md, specs/plan-run/spec.md and design.md
- [ ] 19.3 CLAUDE.md lists `cmd/plan-id` (`plan-id check-run`, `plan-id open <dir>`) with logic in `internal/planid`, `internal/testsupport/githubapi` (the fake GitHub API) and `clitest.Options.Prepare`; README.md lists `plan-id` under commands and says `stage plan-run` seals the stage to apply; verified by reading them
- [ ] 19.4 `docs/owner-review.md` gets a "Change 3: seal the plan (`seal-the-plan`)" heading with design.md's Open Questions 1 to 9, each as one short entry (what was decided, the alternative, what changing it touches); verified by reading it against design.md Open Questions

## Workflow follow-up

- At archive, the `plan-run` spec's Purpose conventions gain what the modified and added
  requirements state for every scenario: a valid run has `GITHUB_RUN_ID=555` and
  `GITHUB_SHA=aaaabbbbccccddddeeeeffff0000111122223333`, `tofu init` leaves a dependency lock and
  a provider binary naming the stage, and "stops" also leaves no `sealed-plan/` (a delta can't
  change a Purpose; design.md Risks).
