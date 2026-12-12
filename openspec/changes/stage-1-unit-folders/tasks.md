## 1. Test list (one red-green-refactor cycle each, in this order; the list changes as the design emerges)

- [ ] 1.1 unit-folders, Scenario "Each unit gets a folder inside units" (stage 1 planned in the stage test harness with stand-in providers)
- [ ] 1.2 unit-folders, Scenario "Main's unit stays" (repository's `config/gcp/units.yaml`)
- [ ] 1.3 stage-code, Scenario "Stage 1 reads only what stage 0 handed on"
- [ ] 1.4 unit-folders, Scenario "The four roles on each unit folder"
- [ ] 1.5 unit-folders, Scenario "Stage 1 grants nothing outside unit folders"
- [ ] 1.6 unit-folders, Scenario "Stage 2's read-only identity gets no role on a unit folder"
- [ ] 1.7 unit-folders, Scenario "The unit folders' IDs are handed on"
- [ ] 1.8 unit-folders, Scenario "Stage 1 hands on nothing else"
- [ ] 1.9 unit-folders, Scenario "A unit taken out of the configuration"
- [ ] 1.10 stage-code, Scenario "The stage tests run without credentials" (stage 1's tests run with no credential); existing "No stage uses an authoritative IAM or ACL resource" covers `tofu/1-resman/`
- [ ] 1.11 stage-access, Scenario "Stage 1 writes the handed-on values and stage 2 reads them" (resman-rw writes only `outputs/1-resman.json`; grant address list changes)
- [ ] 1.12 stage-access, Scenario "Stage 1's read-write identity reads what stage 0 hands on"
- [ ] 1.13 Existing stage-plan and plan-run scenarios still pass with a real `tofu/1-resman/` present; whole suite green: `go test -count=1 ./...`, `openspec validate --all --strict`

## 2. Documentation

- [ ] 2.1 Update `docs/design.md` (stage 1: folders, stage 2's roles, the hand-on, no deletes; resman-rw's narrowed `outputs/` grants), `docs/owner-review.md` (A7 stop; workloads-ro's viewer roles gone; Decisions 1 and 2), `docs/bootstrap.md` if the first runs change, and `CLAUDE.md` (layout: `tofu/1-resman/`, `config/gcp/units.yaml`); check by reading them against the specs
