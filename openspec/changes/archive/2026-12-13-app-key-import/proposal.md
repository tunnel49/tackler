## Why

Stage 2 acts on GitHub as Tackler's four Apps (named in `config/github/apps/<role>.json`), signing their logins with the App keys in Cloud KMS, and reads each App's client ID from `config/github/apps/<role>.client-id`. The first Apply of stage 2 after the cut-over stopped because no client ID is committed, and no key was ever imported: main's App key import never ran. The rebuild has no way yet to put an App's private key into KMS. Stage 0 already grants the `app-import` environment what it needs (list the ring, import jobs, new versions of the App keys only).

## What Changes

- A new command, run by a new workflow "Setup · Import an App key" (`app-import.yaml`, the name the App bootstrap page already links to): an operator pastes the one-time code the bootstrap page shows after GitHub creates an App from its manifest. The command turns the code into the App's details and private key (GitHub's manifest conversion), checks the App is one of Tackler's (named in a manifest) with exactly its manifest's permissions and events, imports the key as a new version of the KMS key labelled `tackler-role=app-<role>`, and reports, in the run summary and the log, the key version, the client ID file to add and the install link.
- The private key exists only inside the run and in KMS: never printed, never stored in GitHub, no copy left on the runner.

## Capabilities

### New Capabilities

- `app-key-import`: importing an App's private key into Cloud KMS from the bootstrap page's code.

### Modified Capabilities

None.

## Impact

New `cmd/app-import`, `internal/appimport`, `.github/workflows/app-import.yaml`, behaviour tests in `tests/behaviour/app-import/` and `tests/behaviour/workflows/`; `internal/testsupport/fakecli` can record what a call's argument file held; `internal/testsupport/githubapi` serves the manifest conversion. `docs/design.md`, `docs/bootstrap.md` (creating the Apps). Repository variable `GCP_KMS_KEYRING` (already set for Plan and Apply) is read. No stage code changes.
