# Tasks

Behaviour tests (`tests/behaviour/stages/`, Go, running `tofu test` with `mock_provider` on a
temporary copy of the stage and config, plus text checks of the stage's code; design.md
Decisions 1 and 7) check outcomes only: who may do what in stage 0's plan, what is refused, what
is named from inputs. No test calls Google Cloud, GitHub or Gandi or holds a credential. Run the
whole suite (`go test ./...`, and `go test -count=1 ./tests/...` with `tofu` on PATH) before
marking any task done. The stage is never planned or applied for real.

## 1. Behaviour tests first

- [x] 1.1 Behaviour tests for every scenario written, failing: a separate subagent writes, from this change's specs (`stage-access`, `stage-code`), design.md (Decisions 1, 6, 7, 8, 9 and 10 for the test inputs, the addresses and the messages) and `internal/testsupport` only, without reading any stage code: the Go harness `tests/behaviour/stages/stages_test.go` (temporary tree, `tofu init -backend=false`, `tofu test`, plugin cache, `TF_ENCRYPTION` for tests, environment without `GOOGLE_*`, `CLOUDSDK_*`, `TF_VAR_*`), one `.tftest.hcl` per scenario under `tests/behaviour/stages/0-bootstrap/` with a `// Scenario: <name>` (or `# Scenario:`) line naming it, and the text checks; `go test -count=1 ./tests/...` fails for every new test for the expected reason (no `tofu/0-bootstrap/`), and every other test still passes; commit them

## 2. stage-code: A stage reads nothing live while it is planned

- [x] 2.1 Config data: `config/gcp/org.yaml` with main's `approver_github_id` and `stages:` (main's `roots:` `-rw` entries, unchanged; no `-ro` entry); verified by comparing with `git show origin/main:config/gcp/org.yaml`
- [x] 2.2 Scenario "Stage 0 has no data source" passes (`versions.tf`, `variables.tf`, `locals.tf` with no `data` block)
- [x] 2.3 Scenario "The seed project's number comes from an input" passes
- [x] 2.4 Scenario "A missing input stops the plan" passes

## 3. stage-code: Kept objects are named from inputs, never anew

- [x] 3.1 Scenario "Keys, ring, bucket and project come from the inputs" passes (`seed.tf`)
- [x] 3.2 Scenario "Accounts, pool, provider and secrets have main's names" passes
- [x] 3.3 Scenario "A key name that is not opaque is refused" passes (variable validations, design.md Decision 3)
- [x] 3.4 Scenario "Objects are marked as stage 0's" passes

## 4. stage-code: Permanent objects can't be destroyed by a plan

- [x] 4.1 Scenario "Destroying a key or the bucket fails" passes

## 5. stage-access: A read-only identity reaches only its own stage's state

- [x] 5.1 Scenario "A read-only identity reads its own state with its own key" passes (`access.tf`)
- [x] 5.2 Scenario "A read-only identity holds no role on a project, folder, the organization or billing" passes
- [x] 5.3 Scenario "A read-only identity can't read the bucket's settings or another stage's state" passes
- [x] 5.4 Scenario "A read-only identity can create, replace or delete nothing" passes

## 6. stage-access: Only stage 2's read-only identity reads the values stage 1 hands on

- [x] 6.1 Scenario "Stage 2's read-only identity reads the handed-on values" passes
- [x] 6.2 Scenario "Earlier read-only identities don't read the handed-on values" passes

## 7. stage-access: The plan environment can act only as the read-only identities

- [x] 7.1 Scenario "The plan environment acts as each read-only identity" passes
- [x] 7.2 Scenario "The plan environment holds nothing else" passes

## 8. stage-access: Only approved runs act as a read-write identity, sign with an App's key or read a Gandi token

- [x] 8.1 Scenario "Approved Apply runs act as every read-write identity" passes
- [x] 8.2 Scenario "Approved Apply runs sign with every App's key and read both Gandi tokens" passes
- [x] 8.3 Scenario "Approved app-import runs import App keys and never touch a state key" passes (custom roles in `seed.tf`)
- [x] 8.4 Scenario "A run counts as approved only when the approver started its first attempt" passes
- [x] 8.5 Scenario "Only this repository's main branch is trusted" passes

## 9. stage-access: Read-write identities keep main's access

- [x] 9.1 Scenario "A read-write identity reads and writes its own state" passes
- [x] 9.2 Scenario "Stage 1 writes the handed-on values and stage 2 reads them" passes
- [ ] 9.3 Scenario "Configured roles reach the read-write identities" passes

## 10. stage-access: The configuration cannot widen a read-only identity

- [ ] 10.1 Scenario "A role for a read-only identity is refused" passes (`checks.tf`, design.md Decision 8)
- [ ] 10.2 Scenario "A role for an unknown identity is refused" passes
- [ ] 10.3 Scenario "The repository's configuration gives no read-only identity a role" passes

## 11. stage-code: A stage's access is tested without Google Cloud

- [ ] 11.1 Scenario "The stage tests run without credentials" passes; every grant resource in `tofu/0-bootstrap/` is one of design.md Decision 6's addresses (text check of Decision 7 green)

## 12. Documentation

- [ ] 12.1 `docs/design.md`: new sections "Access" (who may do what, the table of design.md Decision 6 in words, what is not carried over from main) and "Stage 0" (what it holds, its inputs, that it is built and tested only, applied to nothing and adopts nothing until request 6, that main's extra grants are not removed by it); "Tests" gains the stage tests
- [ ] 12.2 `docs/owner-review.md`: a section "Change 5a: stage 0 access (`stage-0-access`)" listing every design.md decision marked "(decided, owner to review)" (Decisions 2, 3, 4, 6 a to c, 8), and the cut-over items: main's `-ro` viewer roles, the `plan` environment's ring viewer, signer on the read-only App's key and `gandi-read`, stage 1's `-ro` `outputs/` read, and roles main may have given `resman-ro` on the `units` folder, all left in place by additive grants (for 5c and the owner); and that nothing in stage 0 is adopted yet
- [ ] 12.3 `CLAUDE.md`: layout (`tofu/0-bootstrap/`, `config/gcp/org.yaml`, `tests/behaviour/stages/`) and how the stage tests run (`tofu test` with `mock_provider`, provider from the registry)
