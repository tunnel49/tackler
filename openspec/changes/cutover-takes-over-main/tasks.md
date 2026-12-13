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
- [x] 1.27 Scenario "A program-made object outside main's state is imported" (run)
- [x] 1.28 Scenario "Main-only objects stay in the state to be deleted" (preview lists them as destroys, flagged; the rehearsal's plan doesn't stop on them): only `random_string.key[*]` is left (updated 2026-12-13, tackler PR 72)
- [x] 1.28a Scenario "The organization baseline is kept" (run and preview; replaces "Objects that must stay live leave the state", decided 2026-12-13, tackler PR 72)
- [x] 1.28c The organization baseline (folder `foundation`, organization policies, administrator groups' grants, the logs project with `random_string.logs`, its APIs, audit log bucket, sink, sink grant and billing dataset, the essential contacts, all twelve seed APIs) is kept at main's addresses; only data sources leave the state (decided 2026-12-13, tackler PR 72)
- [x] 1.28b Scenario "Data sources leave the state": stages 1 and 2 too in a run (stage 2's `data.google_storage_bucket_object_content.resman`)
- [x] 1.29 Scenario "A dropped read-only grant stays for the first Apply" (run)
- [x] 1.30 Scenario "A kept entry holds the live value"
- [x] 1.31 Scenario "A run prints what the preview showed"
- [x] 1.32 Scenario "A run changes only the states"
- [x] 1.33 Scenario "Main's state stays readable after the run"
- [x] 1.34 Scenario "An empty state of main's is rewritten"
- [x] 1.35 Scenario "A missing state is started"
- [x] 1.36 Scenario "A state that can't be read back stops it"
- [x] 1.36a Requirement "Every written state is read back": a read-back that doesn't hold the entries the preview showed (a missing or extra address) stops it naming the stage (the read-back only lists the state so far; the fixture's read-back answers from the written object)
- [x] 1.37 Scenario "A state changed since the preview stops it"
- [x] 1.37a Requirement "A run makes exactly the previewed changes", design.md Decision 4: right before writing a stage's state the run reads its generation again and stops, naming the stage, when it moved since the run read it (a write between the run's read and its write)
- [x] 1.38 Scenario "Changes that differ from the preview stop it"
- [x] 1.39 Scenario "A stopped run is picked up"
- [x] 1.39a Scenario "A preview after a stopped run shows what is left" (design.md Open Questions, owner to review)
- [x] 1.40 Scenario "A finished run changes nothing"
- [x] 1.41 Scenario "The cut-over runs only when asked for"
- [x] 1.42 Scenario "The bootstrap tests run without credentials": every job, whole suite `go test ./...` (Go's test cache on)
- [x] 1.43 Scenario "Missing settings stop it before any call" and "The alert address reaches stage 0 and is never printed": `ALERT_EMAIL` is a cut-over setting, given to stage 0's rehearsed refresh and plan as `alert_email` (verify C-1: real OpenTofu's plan fails on the contact's precondition without it)
- [x] 1.44 Scenario "A missing state is started" with a fake tofu that, as OpenTofu, refuses an apply, plan or import in a directory with no `.tf` file (verify C-2: the write directory gets a `main.tf` first)
- [x] 1.45 Scenario "An empty or missing stage 0 state is rehearsed": the rehearsal is skipped only for a stage 0 already taken over (verify W-1)
- [x] 1.46 Scenario "A planned destroy no table lists is flagged": a planned grant destroy that no table lists is printed and flagged, and one the tables list is printed once (verify W-2)
- [x] 1.47 Scenario "A preview after a stopped run stops on a state that doesn't hold what was previewed": a preview lists a stage as already taken over only when it holds the recorded entries, the run's pick-up check (verify W-3)
- [x] 1.48 Scenario "A stop after a write names the states written": a line per state written and read back, and every stop after the first write names the states already written (verify W-5)
- [x] 1.49 Scenario "A state changed since the preview stops it": a state written right before the copy is not written over; the copy carries `--if-generation-match` (verify S-1)
- [x] 1.50 Real OpenTofu (verify S-4): stage 0's rehearsal (init, refresh-only apply, `plan -refresh=false`, `show -json` with the rebuild's code and inputs, against a missing stage 0 state) and the writes (a missing state started, main's state pushed and its entries moved) run with the `tofu` on PATH, gcloud and the gcs backend fake, Cloud KMS replaced by a passphrase provider of the same name; shown failing without the fixes of 1.43 and 1.44. Not covered with real OpenTofu: reading main's states and reading back through the gcs backend, the refresh and imports of main's entries (they call Google Cloud), the rebuild's KMS encryption
- [ ] 1.51 Found with real OpenTofu (1.50): with main's stage 0 state empty or missing, every object of the organization baseline is a planned create, and the first of a type the cut-over can't look up live (`google_bigquery_dataset.billing`) stops it (task 1.16b), so Scenario "An empty or missing stage 0 state is rehearsed" can't end in a written state against a real organization. Owner to decide: look the baseline's types up live, or stop at once with a message saying main's stage 0 state is empty

## 2. Documentation

- [x] 2.1 `docs/bootstrap.md`: a third job, `cutover` (what it does, how to run it, when it stops), and a cut-over section with the order O-6 (inventory Q-1..Q-14 → stop main's workflows → preview → run → `GCP_SEED_PROJECT_NUMBER` → Plan/Apply 0 → `gcp-bootstrap access` → Plan/Apply 1 → Plan/Apply 2 → delete main's old variables)
- [x] 2.2 `docs/owner-review.md`, section "Change cutover-takes-over-main", each "owner to review": O-1 decided 2026-12-13: stage 0 manages the baseline (tackler PR 72); only main's six key-name random strings are dropped; O-2 grant removals stay in the state so stage 0's first Apply removes them (visible in Plan); O-3 the one-off never creates a Google object, missing keys or bootstrap accounts stop it; O-4 stage 1's first Apply writes over the placeholder `outputs/1-resman.json` (not imported); O-5 refresh yes, stage 0 only (stages 1 and 2 can't be planned yet); O-6 the order in `docs/bootstrap.md`; also: the one-off replaces the adopt mode of Setup · Apply for main's objects (tackler#48); `tackler:smoke` live but in no state is not imported; add Q-1..Q-14 and the import ID formats (Q-11) to "To check on the first real run"
- [x] 2.3 `docs/design.md` (Bootstrap program: the cut-over job; adoption no longer waits for an adopt mode for main's objects) and `CLAUDE.md` (`cmd/gcp-bootstrap`: `cutover`)
- [x] 2.4 `docs/bootstrap.md`: `ALERT_EMAIL` among the cut-over's settings (read from main's `GCP_ALERT_EMAIL` with `gh variable get`, never echoed), the new stops and lines (1.45–1.49), step 10's variables from main's workflows (`GCP_FOUNDATION_FOLDER`, `GCP_UNITS_FOLDER`, `*_KEY_VERSION`; main has no `GCP_STATE_KEY_*`, verify S-2); `docs/design.md` likewise. Step 6 (which branch Plan and Apply run from, verify W-4) left as is: a decision is pending
