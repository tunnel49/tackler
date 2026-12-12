# Tasks

## 1. Behaviour tests first

- [x] 1.1 Behaviour tests for every scenario written, failing: a subagent, from this change's
  specs and design.md Decision 2 and the test helpers only (not `tofu/0-bootstrap/*.tf`),
  (a) adds the stand-in values to every `.tftest.hcl` in `tests/behaviour/stages/0-bootstrap/`
  that reads a planned grant, and to `tofu/0-bootstrap/tests/*.tftest.hcl` where they read
  one, as a separate, explained commit; `go test -count=1 ./tests/...` still passes with them
  (current code ignores the attributes); (b) updates the test of scenario "A read-only identity
  can't read the bucket's settings or another stage's state" (no listing allowance) and adds
  `tests/behaviour/stages/0-bootstrap/read-only-no-list.tftest.hcl` with its entry in
  `access_test.go` for "A read-only identity can't list the state bucket"; both fail on today's
  listing clause, checked by running them

## 2. Grants by reference (no scenario changes: refactor under green tests)

- [x] 2.1 `tofu/0-bootstrap/tests/references.tftest.hcl` (design.md Decision 3) written and seen
  failing against the current grants (red)
- [x] 2.2 Grants in `tofu/0-bootstrap/access.tf` take members and objects from the resources as in
  design.md Decision 1, order-only `depends_on` removed, `depends_on = [terraform_data.config]`
  kept on the config-driven grants, unused locals in `locals.tf` removed; verified by 2.1 passing
  and `go test -count=1 ./tests/behaviour/stages/...` passing unchanged (the refusal scenarios
  "A role for a read-only identity is refused" and "A role for an unknown identity is refused"
  included)

## 3. Requirement: A read-only identity reaches only its own stage's state

- [x] 3.1 Scenario "A read-only identity can't read the bucket's settings or another stage's
  state" passes: read-only bucket conditions without the bucket-level clause (design.md
  Decision 4), read-write ones unchanged
- [x] 3.2 Scenario "A read-only identity can't list the state bucket" passes
- [x] 3.3 Scenarios "A read-only identity reads its own state with its own key", "A read-only
  identity holds no role on a project, folder, the organization or billing" and "A read-only
  identity can create, replace or delete nothing" still pass, and "A read-write identity reads
  and writes its own state" still passes with the clause kept for `-rw`
- [x] 3.4 Whole suite green: `go test ./cmd/... ./internal/...` and `go test -count=1 ./tests/...`
  (with `tofu` on PATH), `openspec validate --all --strict`

## 4. Documentation

- [x] 4.1 `docs/design.md`: "Access" says read-only identities read their stage's objects with
  no listing (read-write identities keep it), and notes the bootstrap program's condition still
  allows listing until its own change; "Stage 0", "Inputs, no lookup" says grants refer to the
  resources they name (no longer "from the inputs, not from the objects' computed
  attributes"), with the pool's principals still from `seed_project_number`; the stage tests'
  description mentions the stand-in values. Checked by reading the sections against the code
- [x] 4.2 `CLAUDE.md`: the stage code and stage tests lines say grants are by reference and the
  tests give the referenced attributes stand-in values (`mock_resource` defaults /
  `override_resource`), kept short
- [x] 4.3 `docs/owner-review.md`: remove the entries "Grants use resource references" and
  "Read-only identities can't list the state bucket" from "Replaced, each as a change of its
  own". That section is on branch `record-owner-review` (PR 50), not yet on `spec-first`: rebase
  this branch on `spec-first` after PR 50 merges, then remove them; checked by grep finding
  neither entry
