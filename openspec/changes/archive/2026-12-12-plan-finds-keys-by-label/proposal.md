# Proposal

## Why

Reviewing changes 2 to 5c, the owner replaced the state key settings (`STATE_KEY`,
`STATE_KEY_<N>_<NAME>`, from repository variables `GCP_STATE_KEY_*`) and Change 5a's "no key
ring listing in Plan" (`docs/owner-review.md`, "Replaced, each as a change of its own", first
entry): the stage command lists the keys on the key ring and finds each key by the label stage
0 already puts on it. Key names and labels are metadata, not live objects Tackler manages, so
Plan may see them; it still sees no key material and no other object. Fewer repository
variables to keep in step with stage 0, and stage 0's own `state_keys` and `app_keys` inputs can
come from the same listing.

## What Changes

- **Keys found by label:** `stage plan <stage>`, `stage plan-run` and `stage apply <stage>`
  take the key ring (`KEYRING`, `projects/<p>/locations/<l>/keyRings/<r>`) instead of state key
  settings, list its keys once per stage they reach, with the job's own sign-in and before
  acting as the stage's identity, and use the one key labelled `tackler-role=state-<stage>` as
  the stage's state key. No key, two keys, or a listing that fails stops the command with a
  message naming the label or the ring, before the stage's identity is used.
  **BREAKING** for callers: `STATE_KEY` and `STATE_KEY_<N>_<NAME>` are no longer read (they
  have no effect); `KEYRING` is required by every command, not only stage 2's Apply.
- **Stage 0's key inputs:** when the stage is `0-bootstrap`, OpenTofu gets the inputs
  `state_keys` (by stage) and `app_keys` (by App role) filled from the same listing, from the
  keys labelled `tackler-role=state-<stage>` and `tackler-role=app-<role>`; a caller's values
  for them are replaced. Stage 0's other inputs still reach OpenTofu from nowhere (as today;
  the cut-over work, tackler#48, wires them); this change fills only these two.
- **Plan may list the key ring's keys and nothing more:** stage 0 grants the `plan`
  environment, on the key ring, a new custom role `tacklerKeyLister` holding only
  `cloudkms.cryptoKeys.list` (narrower than main's `roles/cloudkms.viewer`). Approved `apply`
  and `app-import` runs keep `roles/cloudkms.viewer`.
- **Workflows:** `plan.yaml` and `apply.yaml` drop `STATE_KEY_0_BOOTSTRAP`,
  `STATE_KEY_1_RESMAN`, `STATE_KEY_2_WORKLOADS` (repository variables `GCP_STATE_KEY_*`); both
  set `KEYRING` from `vars.GCP_KMS_KEYRING`.
- **Not here:** the bootstrap program granting the `plan` environment the listing role (spec
  `bootstrap-program`) is a later change of its own; until then the program still leaves the
  `plan` environment no access on the key ring (design.md, Risks).
- Docs (`docs/design.md`, `CLAUDE.md`, `tofu/0-bootstrap/variables.tf`'s header) follow; the
  entry "Plan finds key names by label" leaves `docs/owner-review.md`'s "Replaced" list.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-plan`: "Settings and the stage are checked before anything is called" removed and
  replaced by "The settings, the key ring among them, and the stage are checked before anything
  is called" (`KEYRING` replaces `STATE_KEY`); modified "The state and the saved plan are
  encrypted with the stage's key" (the key found by its label); "The plan reads nothing but its
  own stage's state" renamed to "… and the names of the keys" and modified (the listing is
  allowed, nothing else of the ring). Added "The stage's key is found on the key ring by its
  label" and "Stage 0 is given the names of its keys".
- `plan-run`: modified "The run's settings are checked before anything is called" (`KEYRING`)
  and "Stages are planned in order and the run stops at the first with changes" (scenario "Each
  stage is planned with its own key"); "A later stage needs nothing before it is reached"
  removed and replaced by "A later stage is not used before it is reached" (no key settings; a
  missing or doubled key stops before stage 0, whose inputs name every key). Added "The Plan
  workflow names the key ring, not the keys".
- `stage-apply`: "Settings and the approved plan are checked before anything is called" removed
  and replaced by "Settings, the key ring among them, and the approved plan are checked before
  anything is called"; modified "The state and plans are encrypted with the stage's key" and
  "Stage 2's settings are checked before anything is called" (`KEYRING` is no longer stage 2's
  only). Added "Apply finds the stage's key on the key ring by its label" and "The Apply
  workflow names the key ring, not the keys".
- `stage-access`: "The plan environment can act only as the read-only identities" renamed to
  "The plan environment can act as the read-only identities and list the keys" and modified
  (one more grant, on the key ring, of a role holding only `cloudkms.cryptoKeys.list`);
  modified "Only approved runs act as a read-write identity, sign with an App's key or read a
  Gandi token" (listing the key ring's keys is no longer theirs alone; reading more of the ring
  is).
- `stage-code`: modified "Kept objects are named from inputs, never anew" (scenario "Accounts,
  pool, provider and secrets have main's names" gains the custom role `tacklerKeyLister`).

Removed-and-added rather than modified where a scenario goes: a MODIFIED block must keep every
scenario of the current one.

## Impact

- Code: `internal/stage` (settings, a key finder on the ring, stage 0's two inputs in OpenTofu's
  environment, Plan and Apply), `tofu/0-bootstrap/seed.tf` (custom role), `access.tf` (the
  `plan` environment's grant on the ring), `variables.tf` (header comment).
- Workflows: `.github/workflows/plan.yaml`, `apply.yaml`.
- Tests: behaviour tests in `tests/behaviour/stage/` (fake `gcloud` answers the listing),
  `tests/behaviour/workflows/`, `tests/behaviour/stages/` (the new grant resource joins the
  address list and every test file that enumerates grants, plus the custom role's stand-in).
- Repository variables: `GCP_STATE_KEY_0_BOOTSTRAP`, `GCP_STATE_KEY_1_RESMAN`,
  `GCP_STATE_KEY_2_WORKLOADS` are no longer read (left to the owner to delete at the cut-over);
  `GCP_KMS_KEYRING` is now read by Plan too.
- Not touched: `internal/apptoken` (Apply's App keys, already found by label),
  `internal/bootstrap`, spec `bootstrap-program`. Nothing is planned or applied for real.
