## 1. Test list (one red-green-refactor cycle each, in this order; the list changes as the design emerges)

- [x] 1.1 stage-code, Scenario "The units folder's ID is handed on"
- [x] 1.2 stage-code, Scenario "Stage 0 hands on nothing else"
- [x] 1.3 stage-access, Scenario "Stage 0's read-write identity writes what stage 0 hands on" (grant address list grows)
- [x] 1.4 stage-access, Scenario "Stage 1's read-only identity reads what stage 0 hands on"
- [x] 1.5 stage-access, Scenario "Earlier read-only identities don't read the handed-on values": bootstrap-ro reads nothing under `outputs/`; resman-ro only `outputs/0-bootstrap.json`
- [x] 1.6 stage-access, Scenario "A read-only identity can't read the bucket's settings or another stage's state" (resman-ro's new grant is allowed, nothing wider)
- [x] 1.7 stage-access, existing scenarios of "A read-only identity reaches only its own stage's state" and the bootstrap-targets scenarios still pass with the new grants (no new entry in `bootstrap.targets`)
- [x] 1.8 stage-plan, Scenario "Stage 0 has handed nothing on yet"
- [x] 1.9 stage-plan, Scenario "The handed-on object is read with the read-only access" (already passed after 1.8)
- [x] 1.10 stage-plan, Scenario "Only the stage's own state is read" (the handed-on object is the only other read; 1.8 already let `onlyStateRead` allow it for stage 1 to stay green; still to check that it is read and to name the modified scenario)
- [x] 1.11 stage-plan, Scenario "Another stage's state is not read" (stage 2 doesn't read stage 0's object)
- [x] 1.11a stage-plan, Scenario "The handed-on object can't be read" (added to the delta spec; found in 1.8: a read failing for another reason than "matched no objects", e.g. 403, went on to OpenTofu)
- [x] 1.12 Whole suite green: `go test -count=1 ./...`, `openspec validate --all --strict`

- [x] 1.13 Found in 2.1: the access sweep (`gcp-bootstrap access`, spec `bootstrap-program`, now modified by this change's delta) keeps only each read-only identity's prefix read and `tackler-workloads-ro`'s `outputs/` read, so it would remove `tackler-resman-ro`'s read of `outputs/0-bootstrap.json` that stage 0 now grants. Propose a `bootstrap-program` delta (the sweep keeps that read) before testing it; recorded in `docs/owner-review.md`

## 2. Documentation

- [x] 2.1 Update `docs/design.md` (Access: the two new grants and the hand-on), `docs/bootstrap.md` (the first Plan after the bootstrap writes the object; a pre-change organization shows a stage 0 change first), `docs/owner-review.md` (the widened rule and the `resman-rw` overlap) and `CLAUDE.md` (the stage command's stop) to match; check by reading them against the specs
