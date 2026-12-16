## Why

Each of stage 2's GitHub modules is written with its own GitHub App, and an App can only be made
by a person in a browser: one confirmation per App, with no API (tackler#9). Today a missing App,
App key or client ID is found only by Apply, after the approval, and it stops the whole of stage
2, so one App that isn't ready yet holds back every other change. The owner decided to keep one
App per module plus the read-only App, and that a missing App must be found before Apply and block
only the modules that need it, saying which ones are blocked.

## What Changes

- Plan, on reaching stage 2, checks each module with a GitHub credential (`repos`, `labels`,
  `planning`) as far as it can without an App key: its App's manifest and recorded client ID, and
  that its App's key on the key ring has an enabled version. The read-only App, whose access every
  module's reads need, is checked the same way. Plan signs nothing, so it can't see whether an App
  is installed; Apply still finds that.
- A module whose App, or the read-only App, isn't ready is left out of stage 2's plan; the rest of
  the stage is planned. Nothing in a module left out is planned, changed or removed.
- The Plan run's page names each module left out, what is missing, and where to fix it: the App
  bootstrap page, https://tunnel49.github.io/loom/tackler/apps/, and `Setup · Import an App key`
  where the key is the gap. Leaving every module out is a valid result that says so.
- The sealed plan, and so the plan ID, carries the modules left out and why. Apply leaves out
  exactly those, says so on its run page, and still stops, with the upstream reason, when a module
  that was planned can't get its credential.
- **Plan's access grows slightly**: the `plan` environment may list the versions of the key ring's
  keys (their states, no key material, no signing), a stage 0 change applied before stage 2 is
  reached again. Plan reads the versions of the App keys only.
- Secrets (tackler#100) will block their modules the same way later. No module needs a secret
  today, since Gandi DNS was dropped, so secrets are not part of this change.

## Open question (pending owner choice)

Whether the list should also be tracked outside the run page: a GitHub issue labelled
`tackler:manual` opened or updated by Plan, or a published web page of the Apps needed and their
status. Neither is in this change; the run page stands alone. An issue would widen Plan's
workflow, which today has only `contents: read` and `id-token: write` (spec `plan-run`), to
`issues: write`. A page could be built from the same check, run outside Plan.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-plan`: added "Stage 2 leaves out a module whose App isn't ready", "The run page names each
  module left out and what to do", "App readiness that can't be read stops the plan"; modified
  "The plan reads nothing but its own stage's state and the names of the keys" (stage 2 reads the
  App keys' version states).
- `plan-run`: added "The run page's last section names the modules left out", "Leaving out every
  credentialed module is a valid result"; modified "A run with a stage to apply seals it for
  Apply" and "The plan ID changes with anything sealed" (the modules left out are sealed).
- `stage-apply`: added "Apply leaves out exactly the modules the approved plan left out", "Apply's
  run page names the modules left out and why".
- `stage-access`: modified "The plan environment can act as the read-only identities and list the
  keys" (and their versions) and "Only approved runs act as a read-write identity, sign with an
  App's key or read a Gandi token" (a key's versions are no longer approved-only).
- `plan-id`: modified "Nothing outside the seal is accepted": stage 2's record of the modules
  left out is part of its seal, which `plan-id open` lays over the checkout with the rest.
- `bootstrap-program`: modified "The bootstrap program stops rather than guess": the access
  sweep's check of `tacklerKeyLister`, which runs after stage 0's first apply, accepts exactly
  the role stage 0 now makes (`cloudkms.cryptoKeys.list` and `cloudkms.cryptoKeyVersions.list`).

## Impact

`internal/stage` (stage 2's plan, the seal, Apply's new plan and apply), `internal/planid` (the
sealed paths), `tofu/0-bootstrap/seed.tf`
(the `tacklerKeyLister` role), `internal/bootstrap` (the access sweep's role check), stage 0's
stage tests, the stage and plan-run behaviour tests
(fixtures for a valid stage 2 run gain App manifests, client IDs and enabled key versions),
`docs/design.md`, `docs/bootstrap.md`. No workflow changes.
