# Proposal

## Why

The owner wants to actually run the rebuild on an organization that has only the seed project,
billing and the operator's access (story tunnel49/tackler#47). Stage 0 now declares everything a
first run creates and names it in `tofu/0-bootstrap/bootstrap.targets` (change
`stage-0-declares-its-bootstrap`), but nothing runs it: `gcp-bootstrap` only sweeps the access of
an organization set up from main, and stops on a new one. This change makes the bootstrap program
run stage 0's own code once, limited to that set, and hand its state over to the state bucket, so
that Plan and Apply can take stage 0 over from GitHub.

This is the second of the three changes for #47 (the first, `stage-0-declares-its-bootstrap`, is
archived). It is proposed as one change: every part below is needed for a run that works, and
none is useful alone.

## What Changes

- **`gcp-bootstrap` with no argument sets up a new organization** (the new run):
  - checks its settings (`PROJECT`, `ORG`, `BILLING`, and now `REPO_ID` and `OWNER_ID`, the
    repository's and owner's GitHub IDs stage 0 pins the identity provider to);
  - downloads the OpenTofu version pinned for the pipeline and checks it against the pinned
    SHA-256 before it runs it;
  - stops, changing nothing, on an organization that already has Tackler's objects (an
    organization set up from main: that is the cut-over's job, through adoption, tunnel49/tackler#48);
  - picks opaque new names for the key ring, the three state keys, the four App keys and the
    state bucket, as main named them, and keeps them for later previews and runs;
  - with `PLAN=1`, previews: prints the names, stage 0's plan limited to the bootstrap set, where
    the state will go and the repository variables, and changes nothing;
  - otherwise applies stage 0's own code limited to `bootstrap.targets`, with a temporary local
    state encrypted with a one-time random passphrase, then moves the state into the new bucket
    under stage 0's state key, reads it back with that key alone, and only then removes the
    local state and passphrase;
  - keeps the local state and passphrase in the operator's home directory, readable only by
    them, so a run stopped at any point is picked up by running it again, and never overwrites
    a state already in the bucket;
  - prints the repository variables to set (the four Plan and Apply read today, plus the three
    stage-0 inputs the follow-up change `stage-0-inputs-reach-plan-and-apply` will read).
- **The access sweep moves behind `gcp-bootstrap access`** (unchanged otherwise): it is a
  cut-over job for an organization set up from main, which waits for adoption (#48, kept as a
  proposal). **BREAKING** for whoever runs the sweep: it now needs the argument `access`.
- The program's behaviour tests run it with fake `gcloud` and `tofu` and a stand-in OpenTofu
  release served locally; nothing calls Google Cloud or downloads from the internet.
- Docs: `docs/bootstrap.md` (how to run it on a new organization; the sweep as the cut-over
  mode), `docs/design.md` (Bootstrap program), `docs/owner-review.md`, `CLAUDE.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `bootstrap-program`:
  - Added: "The program's argument names its job", "A new organization's run needs its settings",
    "The program runs only the pinned OpenTofu", "The new-organization run refuses an
    organization that already has Tackler's objects", "The new-organization run picks opaque
    names once and keeps them", "The new-organization preview shows the run and changes nothing",
    "The new-organization run applies stage 0's own code limited to the bootstrap set", "The
    local state is encrypted and kept private", "The state moves into the bucket under stage 0's
    key", "A stopped run is picked up by running it again" and "The new-organization run prints
    the repository variables".
  - Modified (scoped to the access sweep, `gcp-bootstrap access`, wording only otherwise): "The
    bootstrap program leaves other access alone", "The preview shows the changes and makes
    none", "The bootstrap program stops rather than guess", "Each read-only identity ends with
    its stage access and no more", "The plan environment ends able to act as the read-only
    identities and list the keys, and holding nothing else".
  - Modified (cover both jobs): "The bootstrap program is tested without Google Cloud" (fake
    `tofu` and a local stand-in release too) and "The bootstrap program changes one grant at a
    time" (the new-organization run makes no changing `gcloud` call of its own).

## Impact

- Code: `cmd/gcp-bootstrap`, `internal/bootstrap` (the argument; the new run: settings, download
  and checksum, the organization check, names, work directory, tofu calls, migration, read-back,
  variables). The sweep's logic is unchanged.
- Test support: `internal/testsupport/fakecli` gains a fake `tofu` packed as a release archive
  (and its SHA-256) that still records its calls.
- Tests: `tests/behaviour/gcp-bootstrap/` (new scenarios; the sweep's scenarios run it with
  `access`).
- Not touched: `tofu/0-bootstrap/` (its code and `bootstrap.targets`), `cmd/stage`, the
  workflows, the specs `bootstrap-targets`, `stage-code`, `object-writes`. Nothing is planned or
  applied for real.

## Follow-up change (not proposed here)

- **`stage-0-inputs-reach-plan-and-apply`** (specs `stage-plan`, `stage-apply`): Plan and Apply
  give stage 0 its other inputs from the repository variables this program prints
  (`GCP_SEED_PROJECT`, `GCP_SEED_PROJECT_NUMBER`, `GCP_STATE_BUCKET`, `GCP_KMS_KEYRING`,
  `GCP_ORG_ID`, `GCP_BILLING_ACCOUNT`) and `repo_id`/`owner_id` from the run's own GitHub
  context. Until it lands, the first Plan of stage 0 after this run can't be planned.
