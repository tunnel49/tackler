# Tasks

## 1. Behaviour tests first

- [x] 1.1 Behaviour tests for every scenario written, failing: a subagent, from this change's
  specs, design.md Decisions 2 to 5 and the test helpers only (not `tofu/` or the commands'
  code), writes `tests/behaviour/object-writes/` (scenarios "No program holds a whole-policy
  call" and "No program replaces a whole object over the GitHub API"), the scenario "No stage
  uses an authoritative IAM or ACL resource" in `tests/behaviour/stages/code_test.go`, and the
  fakecli test of "A whole-policy call fails under test"; each check is first run against a
  copy with a planted violation (Decision 5) and seen failing for that reason, and the fakecli
  test fails because the fake answers the scripted `set-iam-policy`

## 2. Requirement: Tackler never replaces a whole policy or object (`object-writes`)

- [x] 2.1 Scenario "No program holds a whole-policy call" passes: on the repository and failing
  on each planted copy (Go, workflow, action, `.tf`); fails if it read no `.go` file or no
  workflow
- [x] 2.2 Scenario "No program replaces a whole object over the GitHub API" passes: on the
  repository and failing on planted `http.MethodPut`, `"PUT"` and `gh api -X PUT` /
  `--method=PUT` copies
- [x] 2.3 Scenario "A whole-policy call fails under test" passes: `fakecli` refuses
  `gcloud … set-iam-policy` before scripted rules, exit `RefusedExit`, `Call.Refused` set,
  stderr naming spec `object-writes` (Decision 4); every existing suite still passes

## 3. Requirement: Stage code grants access one member at a time (`stage-code`)

- [x] 3.1 Scenario "No stage uses an authoritative IAM or ACL resource" passes: every pattern of
  design.md Decision 2 refused in a planted copy (one case each), modules included, and the
  check fails when it finds no `_iam_member` in `0-bootstrap`

## 4. Whole suite

- [x] 4.1 `go test ./cmd/... ./internal/...`, `go test -count=1 ./tests/...` (with `tofu` on PATH)
  and `openspec validate --all --strict` pass

## 5. Documentation

- [x] 5.1 `CLAUDE.md`: a Rules line: no whole-object overwrites (no `set-iam-policy`, no GitHub
  `PUT`, stage code only `google_*_iam_member` grants), checked by `tests/behaviour/object-writes/`,
  the stage text check and the stand-in `gcloud`; the layout lists
  `tests/behaviour/object-writes/`; the `fakecli` description mentions the refusal. Kept short
- [x] 5.2 `docs/design.md`: a section "Object writes (spec: `object-writes`)" with the rule, what
  each check reads and why `PUT` is banned outright; "Stage 0" notes grants are per member and
  why. Checked by reading against the tests
- [x] 5.3 `docs/owner-review.md`: the "No whole-object overwrites" entry leaves the "Replaced,
  each as a change of its own" list; checked by grep not finding it
