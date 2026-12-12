# Tasks

Behaviour tests (`tests/behaviour/gcp-bootstrap/`, the built `./cmd/gcp-bootstrap` run with
`internal/testsupport/clitest` against the fake `gcloud` of `internal/testsupport/fakecli`;
design.md Decision 6) check outcomes only. Mechanics get unit tests in `internal/bootstrap`
(design.md Decision 7). No test calls Google Cloud or holds a credential. Each implementation
task is strict TDD from a test list (openspec/config.yaml, `operations.apply.guidance`): one
case red, green, refactor, next case. Run the whole suite (`go test ./...` and
`go test -count=1 ./tests/...`) before marking any task done. Nobody runs the program for real.

## 1. Behaviour tests first

- [x] 1.1 Behaviour tests for every scenario written, failing: a separate subagent, from this change's spec delta (`bootstrap-program`), design.md (Decisions 1, 2, 4 and 6, and the archived `bootstrap-minimal-access` design's Decisions 2 to 7 for what is unchanged) and `internal/testsupport` only, without reading the implementation: grows the "set up from main" fixture (folder `units`, the other two read-only accounts, the stage 1 and 2 grants, the custom role), rewrites the tests of the removed and modified scenarios and adds the new ones, each naming its scenario in a `// Scenario: <name>` comment; `go test -count=1 ./tests/...` fails for each new or changed test for the expected reason (the program doesn't read the folder or the other accounts yet, keeps the bucket-level clause, removes `tacklerKeyLister`) and every other test passes; commit them

## 2. bootstrap-program: The bootstrap program stops rather than guess

- [x] 2.1 Scenario "A kept object that can't be found stops it" passes (keys of stages 1 and 2, folder `units`, the two other read-only accounts; design.md Decision 2)
- [x] 2.2 Scenario "A kept object found twice stops it" passes (two folders named `units`)
- [x] 2.3 Scenario "A missing key listing role stops it" passes (not found and `deleted: true`; unit tests for the role check, design.md Decision 3)
- [x] 2.4 Scenario "A key listing role that allows more stops it" passes (unit test for a missing permission too)
- [x] 2.5 Scenarios "A missing setting stops it before any call", "A failed read stops it before any change" and "A failed change stops it" still pass with the new reads

## 3. bootstrap-program: Each read-only identity ends with its stage access and no more

- [x] 3.1 Scenario "Missing stage access is given" passes (wanted table of design.md Decision 1; unit tests pin each condition's text to stage 0's, no bucket-level clause)
- [x] 3.2 Scenario "An organization set up from main loses the read-only identities' extra access" passes (folder object and its command forms, `--condition=None`)
- [x] 3.3 Scenario "Any other grant naming a read-only identity is removed" passes
- [x] 3.4 Scenario "Minimal access is left as it is" passes

## 4. bootstrap-program: The plan environment ends able to act as the read-only identities and list the keys, and holding nothing else

- [x] 4.1 Scenario "Main's extra grants to the plan environment are removed" passes (`tacklerKeyLister` added before `roles/cloudkms.viewer` is removed)
- [x] 4.2 Scenario "The plan environment is let act as the read-only identities" passes
- [x] 4.3 Scenario "The plan environment is given the key listing" passes

## 5. bootstrap-program: The bootstrap program leaves other access alone

- [x] 5.1 Scenario "Other identities and principals keep their grants" passes (the read-write identities on folder `units` and the stage 1 and 2 keys included)
- [x] 5.2 Scenario "The plan environment of another repository is not touched" passes

## 6. bootstrap-program: The preview shows the changes and makes none

- [x] 6.1 Scenario "The preview lists the removals" passes
- [x] 6.2 Scenario "The preview lists the additions" passes
- [x] 6.3 Scenario "The preview of minimal access shows no changes" passes
- [x] 6.4 Scenario "A run prints what the preview showed" passes

## 7. bootstrap-program: The bootstrap program changes one grant at a time

- [x] 7.1 Scenario "A run adds and removes single grants only" passes (design.md Decision 4; unit test that only add and remove commands of one binding are built)

## 8. bootstrap-program: The bootstrap program is tested without Google Cloud

- [x] 8.1 Scenario "The bootstrap tests run without credentials" still passes with the grown fixture

## 9. Documentation

- [ ] 9.1 `docs/bootstrap.md`: what it does now (all three read-only identities, the `units` folder, the `plan` environment's `tacklerKeyLister`, no bucket listing) and when to run it (after stage 0's first apply by the rebuild; it stops without `tacklerKeyLister`); `docs/design.md`'s bootstrap program section; `CLAUDE.md`'s `cmd/gcp-bootstrap` line ("the access of the three read-only identities and the `plan` environment"); checked by reading them against the spec delta
- [ ] 9.2 `docs/owner-review.md`: remove "The bootstrap program cleans up all three read-only identities" from the Replaced list; in "To check on the first real run", replace the item saying the program must grant `tacklerKeyLister` before the first Plan with the cut-over order (Plan lists with main's `roles/cloudkms.viewer` until stage 0 is applied; the program runs after that) and add the real gcloud output of `iam roles describe` and `resource-manager folders list`/`get-iam-policy` and `--condition=None` on a folder; checked by reading it
- [ ] 9.3 `OPENSPEC_TELEMETRY=0 npx -y @fission-ai/openspec@2.3.0 validate --all --strict` passes

## Workflow follow-up

- At archive, update `openspec/specs/bootstrap-program/spec.md`'s Purpose (a delta can't): the
  program leaves the three read-only identities and the `plan` environment with the access
  `stage-access` states.
