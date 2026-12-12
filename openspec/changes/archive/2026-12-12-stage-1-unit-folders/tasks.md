## 1. Test list (one red-green-refactor cycle each, in this order; the list changes as the design emerges)

- [x] 1.1 unit-folders, Scenario "Each unit gets a folder inside units" (stage 1 planned in the stage test harness with stand-in providers)
- [x] 1.2 unit-folders, Scenario "Main's unit stays" (repository's `config/gcp/units.yaml`)
- [x] 1.3 stage-code, Scenario "Stage 1 reads only what stage 0 handed on"
- [x] 1.4 unit-folders, Scenario "The four roles on each unit folder"
- [x] 1.5 unit-folders, Scenario "Stage 1 grants nothing outside unit folders"
- [x] 1.6 unit-folders, Scenario "Stage 2's read-only identity gets no role on a unit folder"
- [x] 1.7 unit-folders, Scenario "The unit folders' IDs are handed on"
- [x] 1.8 unit-folders, Scenario "Stage 1 hands on nothing else"
- [x] 1.9 unit-folders, Scenario "A unit taken out of the configuration"
- [x] 1.10 stage-code, Scenario "The stage tests run without credentials" (stage 1's tests run with no credential); existing "No stage uses an authoritative IAM or ACL resource" already covers `tofu/1-resman/` (it reads every stage under `tofu/`; seen failing on a planted `google_folder_iam_binding` there), so it needs no new test
- [x] 1.11 stage-access, Scenario "Stage 1 writes the handed-on values and stage 2 reads them" (resman-rw writes only `outputs/1-resman.json`: an exact-object clause in its existing `state` grant, so no new grant address; this also drops its read of `outputs/0-bootstrap.json` until 1.12)
- [x] 1.12 stage-access, Scenario "Stage 1's read-write identity reads what stage 0 hands on" (a `resman-rw` entry in the existing `handed_on` grant, so no new grant address; the access sweep handles only -ro identities, so stage 0's Apply adds it)
- [x] 1.13 Existing stage-plan and plan-run scenarios still pass with a real `tofu/1-resman/` present; whole suite green: `go test -count=1 ./...`, `openspec validate --all --strict` (checked once by copying the real `tofu/1-resman/` into the stage command tests' working copy: all pass but for their own "no file written" check, which counts the copied files as written; nothing to fix)
- [x] 1.14 Stage 1 keeps its state like stage 0 (`backend "gcs"` with prefix `1-resman`, encryption enforced from `TF_ENCRYPTION`): a text check of every stage under `tofu/` in `tests/behaviour/stages/state_test.go` (backend "gcs" with the stage's own prefix and no bucket; state and plan encryption enforced, no key, method or fallback in the code)
- ~~1.15 Stage 1's own tests (`tofu/1-resman/tests/`) run in `TestStagesOwnTests`~~ moot: stage 1 has no `tofu/1-resman/tests/` (its inputs, `seed_project` and `state_bucket`, are plain strings with no validation to test); every stage 1 scenario lives in `tests/behaviour/stages/1-resman/`. Add stage 1 to that test's list if it ever gets its own tests

## 2. Documentation

- [x] 2.1 Update `docs/design.md` (stage 1: folders, stage 2's roles, the hand-on, no deletes; resman-rw's narrowed `outputs/` grants), `docs/owner-review.md` (A7 stop; workloads-ro's viewer roles gone; Decisions 1 and 2), `docs/bootstrap.md` if the first runs change, and `CLAUDE.md` (layout: `tofu/1-resman/`, `config/gcp/units.yaml`); check by reading them against the specs
