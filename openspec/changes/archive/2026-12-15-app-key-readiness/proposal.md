# Proposal

## Why

The App status on the sign-in page can't tell whether an App's private key was imported, so an App that exists and is installed shows "ready" while Plan still leaves its modules out. Slice 3 of [tackler#147](https://github.com/tunnel49/tackler/issues/147) (App setup, [tackler#9](https://github.com/tunnel49/tackler/issues/9)).

## What Changes

- Stage 0 lets the sign-in service's account `tackler-web` list the key ring's keys and their versions' states (the existing `tacklerKeyLister` role: no key material, no use of a key).
- Stage 2 gives the service the key ring (`KEYRING`), each App's key label (`APP_KEYS`) and the import workflow's page (`APP_IMPORT_URL`).
- Signed in, the row of every App GitHub knows (installed or not), the sign-in App aside, says "key not imported" when its key has no enabled version, with links to **Setup · Import an App key** and to the App's settings (to delete it and create it again when the one-time string is gone). That step comes before installing or fixing the installation.
- Cloud KMS's failed answer is shown in the row, as GitHub's is.
- The sign-in App needs no key check: signing in works only when its secret is imported.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-sign-in`: modifies "The service needs its settings to start"; adds "The service starts only with a key label for every App", "An App whose key isn't imported links to the import" and "Cloud KMS's failed answer about an App's key is shown in its row".
- `signin-service`: adds "The service is given the key ring, the App keys' labels and the import page".
- `stage-access`: replaces "The sign-in service's account reads only the sign-in secret" with "The sign-in service's account reads the sign-in secret and lists the keys".

## Impact

- Stage 0: one grant (`google_kms_key_ring_iam_member.web_list_keys`). Stage 2: declares `kms_key_ring`, three settings more on the service.
- `internal/signin` (key check, settings), `cmd/signin` (Cloud KMS's address), a new fake `internal/testsupport/cloudkms`.
- Tests in `tests/behaviour/signin`, `tests/behaviour/stages`; docs/design.md, docs/bootstrap.md.
- Live after Plan and Apply of stage 0, then stage 2. Before stage 0 is applied, the rows show Cloud KMS's refusal.
- Deviation: the import page's address names the repository `tackler` in stage 2's code (stage 2 gets no repository name; its labels already name `tackler`).
