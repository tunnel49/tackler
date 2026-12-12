# Tasks

Behaviour tests check outcomes only: `tests/behaviour/stage/` (Go, the built `stage` binary with
the fake `gcloud` and `tofu` of `internal/testsupport/fakecli`, the fake GitHub API for stage 2;
the fake `gcloud` answers the key listing of design.md Decision 4 with a JSON array, refuses it,
or answers it with two keys for a label), `tests/behaviour/workflows/` (workflow files as text),
`tests/behaviour/stages/` (`tofu test` with `mock_provider` per scenario file). No test calls
Google Cloud, GitHub or Gandi or holds a credential. A scenario's task is done when its test
list is empty and its behaviour test passes unchanged, and `go test ./...` and
`go test -count=1 ./tests/...` (with `tofu` on PATH) pass. Plan and Apply are never run for
real.

## 1. Behaviour tests first

- [x] 1.1 Behaviour tests for every scenario written, failing: a separate subagent writes, from
  this change's specs (the `stage-plan`, `plan-run`, `stage-apply`, `stage-access`, `stage-code`
  deltas), design.md (Decision 1's conventions, Decision 4's call and output form, Decision 5's
  input variables, Decision 3's role and grant addresses) and `internal/testsupport` only,
  without reading `internal/stage`, `cmd/stage` or `tofu/0-bootstrap/*.tf`: (a) the existing
  behaviour tests' valid runs move from `STATE_KEY`/`STATE_KEY_<N>_<NAME>` to `KEYRING` and a
  fake listing, as a separate, explained step (they fail until 2.x: today's code still wants
  the key settings); (b) one test per new or changed scenario, each naming it; (c) in
  `tests/behaviour/stages/`, `google_kms_key_ring_iam_member.list_keys` joins `grantAddresses`
  in `code_test.go` and the grant enumeration of every `0-bootstrap/*.tftest.hcl` that lists
  grants, with an `override_resource` stand-in for `google_project_iam_custom_role.key_lister`
  (`name = "projects/t49-seedaa/roles/tacklerKeyLister"`), plus new files for "The plan
  environment lists the keys and nothing more". Run them, check each fails for the expected
  reason (a missing `STATE_KEY*` setting, no listing, no grant) and every unrelated test still
  passes; commit them

## 2. stage-plan: The settings, the key ring among them, and the stage are checked before anything is called

Each scenario by strict TDD from a test list, with unit tests next to the code (`internal/stage`)
for the settings check and the key finder's parsing (design.md Decisions 4 and 6: labels missing
or doubled, keys without the label, JSON that isn't an array, the short name).

- [ ] 2.1 Scenario "A setting is missing" passes
- [ ] 2.2 Scenario "Several settings are missing" passes
- [ ] 2.3 Scenario "The key ring is malformed" passes
- [ ] 2.4 Scenarios "The seed project or bucket is malformed" and "Unknown stage" still pass

## 3. stage-plan: The stage's key is found on the key ring by its label

- [ ] 3.1 Scenario "The key is found by its label, not its name" passes
- [ ] 3.2 Scenario "The keys are listed with the job's own sign-in, before the read-only access" passes
- [ ] 3.3 Scenario "The stage's key is missing or doubled" passes
- [ ] 3.4 Scenario "The key ring can't be listed" passes
- [ ] 3.5 Scenario "Main's state key settings have no effect" passes

## 4. stage-plan: The state and the saved plan are encrypted with the stage's key

- [ ] 4.1 Scenario "Encryption uses the stage's key and is enforced" passes with `key-1` from the ring
- [ ] 4.2 Scenario "A caller's encryption configuration is replaced" still passes
- [ ] 4.3 Scenario "No key, no run" passes

## 5. stage-plan: The plan reads nothing but its own stage's state and the names of the keys

- [ ] 5.1 Scenario "Only the stage's own state is read" passes (one listing, nothing else of the ring)
- [ ] 5.2 Scenario "Another stage's state is not read" still passes

## 6. stage-plan: Stage 0 is given the names of its keys

- [ ] 6.1 Scenario "Stage 0 gets its key names from the ring" passes (design.md Decision 5)
- [ ] 6.2 Scenario "A key stage 0 names is missing" passes
- [ ] 6.3 Scenario "A caller's key inputs are replaced" passes
- [ ] 6.4 Scenario "Other stages need and get no other key" passes

## 7. plan-run: settings, keys and stages

- [ ] 7.1 Scenarios "Run settings are missing", "A run setting is malformed" and "The key ring
  is missing" pass, and "The run's number or commit is missing or malformed" still passes
- [ ] 7.2 Scenario "Each stage is planned with its own key" passes; the other scenarios of
  "Stages are planned in order and the run stops at the first with changes" still pass
- [ ] 7.3 Scenario "Bootstrapping, stage 0 has changes and the later stages don't exist yet" passes
- [ ] 7.4 Scenario "A key is missing from the ring" passes
- [ ] 7.5 Scenario "A key is doubled on the ring" passes
- [ ] 7.6 Scenario "A reached stage's directory is missing" still passes
- [ ] 7.7 Scenario "Main's selection and refresh settings have no effect" still passes

## 8. plan-run: The Plan workflow names the key ring, not the keys

- [ ] 8.1 Scenario "The workflow passes the key ring only" passes: `.github/workflows/plan.yaml`
  sets `KEYRING` from `vars.GCP_KMS_KEYRING` and drops the `STATE_KEY_*` lines (design.md
  Decision 7); the other `plan.yaml` scenarios still pass

## 9. stage-apply: settings and the key

- [ ] 9.1 Scenarios "Apply settings are missing", "An apply setting is malformed" and "Main's
  state key settings have no effect on Apply" pass; "Unknown stage to apply" and "No approved
  plan in the stage" still pass
- [ ] 9.2 Scenario "Apply's encryption uses the stage's key" passes with `key-1` from the ring
- [ ] 9.3 Scenarios "Stage 2's settings are missing or malformed" and "Other stages need no
  GitHub settings" pass; "An App's manifest or client ID is missing" still passes
- [ ] 9.4 Scenario "Apply finds the key by its label" passes
- [ ] 9.5 Scenario "Apply's key is missing or the ring can't be listed" passes
- [ ] 9.6 Scenario "Stage 0's Apply gets the names of its keys" passes
- [ ] 9.7 Scenario "Apply's workflow passes the key ring only" passes: `.github/workflows/apply.yaml`
  drops the `STATE_KEY_*` lines; "Apply gets the same inputs as Plan" still passes

## 10. stage-access and stage-code: the plan environment lists the keys

- [ ] 10.1 Scenario "The plan environment lists the keys and nothing more" passes:
  `google_project_iam_custom_role.key_lister` in `tofu/0-bootstrap/seed.tf` and
  `google_kms_key_ring_iam_member.list_keys` in `access.tf` (design.md Decision 3)
- [ ] 10.2 Scenario "The plan environment holds nothing else" passes; "The plan environment acts
  as each read-only identity" still passes
- [ ] 10.3 Scenarios of "Only approved runs act as a read-write identity, sign with an App's key
  or read a Gandi token" still pass unchanged (approved runs keep `roles/cloudkms.viewer`)
- [ ] 10.4 Scenario "Accounts, pool, provider and secrets have main's names" passes with
  `tacklerKeyLister`; "The stage tests run without credentials" still passes with the new grant
  among the addresses

## 11. Documentation

- [ ] 11.1 `docs/design.md`: "Access" says the `plan` environment may also list the ring's keys
  (custom role `tacklerKeyLister`, only `cloudkms.cryptoKeys.list`) and that the bootstrap
  program doesn't grant it yet; "Stage 0" lists the third custom role and says `state_keys` and
  `app_keys` come from the stage command's listing while the other inputs still come from
  nowhere; "Plan" and "Plan run" say `KEYRING` replaces the state key settings, the listing
  (job's own sign-in, before the read-only access) joins the external calls and stops, and
  "never looks the key up" becomes "lists the ring's keys, nothing more"; "Apply" says
  `KEYRING` is read for every stage. Checked by reading the sections against the code
- [ ] 11.2 `tofu/0-bootstrap/variables.tf` header: `state_keys` and `app_keys` come from the
  stage command's listing; the rest still reach Plan and Apply from nowhere (cut-over work)
- [ ] 11.3 `CLAUDE.md`: the `cmd/stage` line says the stage's key is found on the key ring by
  label (`KEYRING`) and stage 0 gets its key names from it; kept short
- [ ] 11.4 `docs/owner-review.md`: remove "Plan finds key names by label" from "Replaced, each as
  a change of its own"; under "To check on the first real run" add that `gcloud kms keys list`
  works with only `cloudkms.cryptoKeys.list` (fallback: add the missing permission to
  `tacklerKeyLister`) and the `labels` field in its real JSON output, and that the bootstrap
  program must grant the listing role before the first Plan (its own change). Checked by grep
- [ ] 11.5 Whole suite green: `go test ./cmd/... ./internal/...`, `go test -count=1 ./tests/...`
  (with `tofu` on PATH), `openspec validate --all --strict`

## Workflow follow-up

- At archive, the Purpose conventions of `stage-plan`, `plan-run` and `stage-apply` take
  design.md Decision 1 (`KEYRING` and the ring's keys in place of `STATE_KEY` and
  `STATE_KEY_<N>_<NAME>`; `stage-plan`'s key becomes `key-1`), and `stage-plan`'s Purpose says
  it reads that state and the names of the ring's keys (a delta can't change a Purpose).
- The bootstrap program granting the `plan` environment `tacklerKeyLister` on the ring is a
  later change of its own (design.md, Risks).
