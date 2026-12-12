## 1. Behaviour tests

- [x] 1.1 Behaviour tests for every scenario written, failing: written by a separate subagent from this change's specs and the helpers in `internal/testsupport` only (not the implementation), each naming its scenario, in `tests/behaviour/gcp-bootstrap/`; run, each fails for the expected reason, committed
- [ ] 1.2 Test support: `internal/testsupport/fakecli` packs its fake `tofu` as a stand-in OpenTofu release archive (with its SHA-256) that records its calls once extracted elsewhere; unit tests next to it
- [ ] 1.3 The sweep's existing behaviour tests run the program with the argument `access` (a separate, explained commit: the spec's scenarios changed, their behaviour did not)

## 2. The program's argument names its job

- [ ] 2.1 Scenario "An unknown argument stops it before any call" passes
- [ ] 2.2 Scenario "The sweep runs only when asked for" passes

## 3. A new organization's run needs its settings

- [ ] 3.1 Scenario "Missing settings stop it before any call" passes
- [ ] 3.2 Scenario "A repository ID that is not digits stops it" passes

## 4. The program runs only the pinned OpenTofu

- [ ] 4.1 Scenario "The pinned release is downloaded, checked and run" passes
- [ ] 4.2 Scenario "A release that doesn't match its pin stops it" passes

## 5. The new-organization run refuses an organization that already has Tackler's objects

- [ ] 5.1 Scenario "An organization set up from main is refused" passes
- [ ] 5.2 Scenario "A deleted identity pool is refused" passes
- [ ] 5.3 Scenario "A read that fails stops it" passes

## 6. The new-organization run picks opaque names once and keeps them

- [ ] 6.1 Scenario "The names are opaque and all different" passes
- [ ] 6.2 Scenario "A run uses the names its preview showed" passes
- [ ] 6.3 Scenario "Another seed project gets its own names" passes

## 7. The new-organization preview shows the run and changes nothing

- [ ] 7.1 Scenario "The preview shows the plan and applies nothing" passes

## 8. The new-organization run applies stage 0's own code limited to the bootstrap set

- [ ] 8.1 Scenario "Stage 0 is applied limited to its bootstrap set" passes
- [ ] 8.2 Scenario "A failed apply stops it before the state moves" passes

## 9. The local state is encrypted and kept private

- [ ] 9.1 Scenario "The local state is encrypted with a passphrase only the operator can read" passes

## 10. The state moves into the bucket under stage 0's key

- [ ] 10.1 Scenario "The state ends in the bucket, readable with the stage's key alone" passes
- [ ] 10.2 Scenario "A failed move keeps the local state" passes
- [ ] 10.3 Scenario "A state that can't be read back keeps the local state" passes

## 11. A stopped run is picked up by running it again

- [ ] 11.1 Scenario "A run stopped after the apply is picked up" passes
- [ ] 11.2 Scenario "The preview of a stopped run shows what is left" passes
- [ ] 11.3 Scenario "A state already in the bucket is never overwritten" passes
- [ ] 11.4 Scenario "A finished run changes nothing" passes
- [ ] 11.5 Scenario "A local state without its passphrase stops it" passes

## 12. The new-organization run prints the repository variables

- [ ] 12.1 Scenario "The variables match what was created" passes

## 13. Modified requirements (the access sweep and both jobs)

- [ ] 13.1 Every scenario of the modified requirements "The bootstrap program leaves other access alone", "The preview shows the changes and makes none", "The bootstrap program stops rather than guess", "Each read-only identity ends with its stage access and no more" and "The plan environment ends able to act as the read-only identities and list the keys, and holding nothing else" passes with `access`
- [ ] 13.2 Scenario "The bootstrap tests run without credentials" passes (both jobs, no network)
- [ ] 13.3 Scenario "A run adds and removes single grants only" passes with `access`
- [ ] 13.4 Scenario "The new-organization run changes objects only through stage 0's code" passes

## 14. Whole suite

- [ ] 14.1 `go test ./cmd/... ./internal/...` and `go test -count=1 ./tests/...` pass, `go vet ./...` is clean, `openspec validate --all --strict` passes

## 15. Documentation

- [ ] 15.1 `docs/bootstrap.md`: how to run the new-organization run in Cloud Shell (settings, `REPO_ID`/`OWNER_ID` with `gh` before logout, preview, run, what to do when it stops, the work directory, setting the printed variables), and the sweep as the cut-over job `gcp-bootstrap access`
- [ ] 15.2 `docs/design.md`: section "Bootstrap program" (both jobs, download and pin, work directory, encryption, the move, resume, variables)
- [ ] 15.3 `docs/owner-review.md`: this change's owner-to-review items (passphrase-encrypted local state; the sweep behind `access`; `REPO_ID`/`OWNER_ID`) and the first-real-run checks
- [ ] 15.4 `CLAUDE.md`: `cmd/gcp-bootstrap` (both jobs), `fakecli`'s release archive
