# Tasks

## 1. Test list (rough; the loop adds, removes and reorders items)

- [x] 1.1 Scenario "An unknown argument stops it before any call": names `cutover` too
- [x] 1.2 Scenario "Missing settings stop it before any call" (cut-over)
- [x] 1.3 Scenario "A release that doesn't match its pin stops it" (cut-over)
- [x] 1.4 Scenario "A missing key stops it"
- [x] 1.5 Scenario "A key found twice stops it"
- [x] 1.6 Scenario "A missing bootstrap account stops it"
- [x] 1.7 Scenario "A bucket without versions stops it"
- [x] 1.8 Scenario "A locked state stops it"
- [x] 1.9 Scenario "An unreadable state stops it": main's encryption is read as a fallback; neither works → stop
- [x] 1.10 Scenario "The preview changes nothing"
- [x] 1.11 Scenario "Entries at the same address are kept" (preview: no line for them)
- [x] 1.12 Scenario "The preview lists the changes per stage": moves
- [x] 1.13 Scenario "The preview lists the changes per stage": removals from state (Scenario "Main-only objects are removed from the state and left live", preview side)
- [x] 1.14 Scenario "A dropped read-only grant stays for the first Apply" (preview side)
- [x] 1.15 Scenario "An address it can't place stops it"
- [x] 1.16 Scenario "The preview lists the changes per stage": imports (Scenario "A program-made object outside main's state is imported", preview side) (folder and billing account grants)
- [x] 1.16a Scenario "A program-made object outside main's state is imported": the other program-made types (mapping §1: seed APIs, pool, provider, key ring, stage 0's state key, bucket, the two bootstrap accounts, and their grants on project, organization, key ring, keys, bucket and accounts; a conditional bucket grant's ID ends with the condition title, Q-11)
- [x] 1.16b Scenario "A program-made object outside main's state is imported": the types the program doesn't make but main's Apply may have left out of its state (secrets and their grants, the custom roles' grants on key ring and keys, the units folder's grants); a planned create of a type it can't look up live stops it rather than leaving it for the first Apply
- [x] 1.17 Scenario "An object that isn't live is left for the first Apply"
- [x] 1.18 Scenario "Other missing accounts are left for the first Apply"
- [x] 1.19 Scenario "The placeholder handed-on object is not imported"
- [x] 1.20 Scenario "The preview lists the changes per stage": in-place changes and destinations (bucket, key, kept version)
- [x] 1.21 Scenario "The intended replacements are flagged"
- [x] 1.22 Scenario "A planned replacement of a kept object stops it"
- [x] 1.23 Scenario "A plan that fails stops it"
- [x] 1.24 Scenario "A run without a preview stops"
- [x] 1.25 Scenario "Main's states end in the rebuild's layout"
- [x] 1.26 Scenario "Entries the rebuild keys differently are moved"
- [ ] 1.27 Scenario "A program-made object outside main's state is imported" (run)
- [x] 1.28 Scenario "Main-only objects stay in the state to be deleted" (preview lists them as destroys, flagged; the rehearsal's plan doesn't stop on them)
- [x] 1.28a Scenario "Objects that must stay live leave the state" (run)
- [ ] 1.28c The logs project, its audit log bucket, sink and billing dataset, and the essential contacts leave the state and stay live (decided 2026-12-13; scenarios of 1.28 and 1.28a updated; no deletion protection left to lift)
- [ ] 1.28b Data sources leave the state of stages 1 and 2 too in a run (stage 2's `data.google_storage_bucket_object_content.resman`; the stages without rehearsal get only moves so far)
- [ ] 1.29 Scenario "A dropped read-only grant stays for the first Apply" (run)
- [ ] 1.30 Scenario "A kept entry holds the live value"
- [ ] 1.31 Scenario "A run prints what the preview showed"
- [ ] 1.32 Scenario "A run changes only the states"
- [ ] 1.33 Scenario "Main's state stays readable after the run"
- [ ] 1.34 Scenario "An empty state of main's is rewritten"
- [ ] 1.35 Scenario "A missing state is started"
- [ ] 1.36 Scenario "A state that can't be read back stops it"
- [ ] 1.37 Scenario "A state changed since the preview stops it"
- [ ] 1.38 Scenario "Changes that differ from the preview stop it"
- [ ] 1.39 Scenario "A stopped run is picked up"
- [ ] 1.40 Scenario "A finished run changes nothing"
- [ ] 1.41 Scenario "The cut-over runs only when asked for"
- [ ] 1.42 Scenario "The bootstrap tests run without credentials": every job, whole suite `go test -count=1 ./...`

## 2. Documentation

- [ ] 2.1 `docs/bootstrap.md`: a third job, `cutover` (what it does, how to run it, when it stops), and a cut-over section with the order O-6 (inventory Q-1..Q-14 → stop main's workflows → preview → run → `GCP_SEED_PROJECT_NUMBER` → Plan/Apply 0 → `gcp-bootstrap access` → Plan/Apply 1 → Plan/Apply 2 → delete main's old variables)
- [ ] 2.2 `docs/owner-review.md`, section "Change cutover-takes-over-main", each "owner to review": O-1 (decided 2026-12-13) main-only objects are deleted by stage 0's first Apply, except `foundation`, the organization policies, the administrator groups' grants, the logs project with its audit log bucket, sink and billing dataset, and the essential contacts (left live for tackler#49, decided 2026-12-13); what is deleted is `random_string.logs`, `random_string.key[*]` (state only) and the seed project's APIs `orgpolicy`, `logging`, `essentialcontacts` (dropped from state only, `disable_on_destroy = false`); O-2 grant removals stay in the state so stage 0's first Apply removes them (visible in Plan); O-3 the one-off never creates a Google object, missing keys or bootstrap accounts stop it; O-4 stage 1's first Apply writes over the placeholder `outputs/1-resman.json` (not imported); O-5 refresh yes, stage 0 only (stages 1 and 2 can't be planned yet); O-6 the order in `docs/bootstrap.md`; also: the one-off replaces the adopt mode of Setup · Apply for main's objects (tackler#48); `tackler:smoke` live but in no state is not imported; add Q-1..Q-14 and the import ID formats (Q-11) to "To check on the first real run"
- [ ] 2.3 `docs/design.md` (Bootstrap program: the cut-over job; adoption no longer waits for an adopt mode for main's objects) and `CLAUDE.md` (`cmd/gcp-bootstrap`: `cutover`)
