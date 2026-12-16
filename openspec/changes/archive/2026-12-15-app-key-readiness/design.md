# Design

## Decision 1: one filtered listing per App, read as the service's own identity

For each App whose key is checked, the service asks Cloud KMS's REST API, with a token from the
metadata server (as it reads the sign-in secret):

- `GET /v1/<KEYRING>/cryptoKeys?filter=labels.tackler-role%3D<label>`: exactly one key, else
  the row says how many keys carry the label;
- `GET /v1/<key>/cryptoKeyVersions?filter=state%3DENABLED&pageSize=1`: any version means the key
  is imported.

A filter keeps each answer to one page, so no paging. The token is got once per page view, and
only when a row needs it. `tacklerKeyLister` (`cloudkms.cryptoKeys.list`,
`cloudkms.cryptoKeyVersions.list`) on the key ring covers both calls; Plan's environment holds the
same role there.

## Decision 2: settings

- `KEYRING`: the key ring's full name, stage 2's new input `kms_key_ring` (stage-plan's table).
- `APP_KEYS`: a JSON object, App name → the value of its key's `tackler-role` label
  (`app-<role>`, `<role>` from `config/github/apps/<role>.json`). It must name exactly the Apps of
  `APP_MANIFESTS`, or the service doesn't start.
- `APP_IMPORT_URL`: `https://github.com/<owner>/tackler/actions/workflows/app-import.yaml`.
  Stage 2 has no input with the repository's name; the code that deploys the service lives in
  `tackler`, as `labels.yaml`'s keys already say. A deviation, kept small.

`signin.Config` gets `CloudKMSURL` (`https://cloudkms.googleapis.com` in `cmd/signin`).

## Decision 3: the row's order of steps

Create, import the key, then the installation (repositories, permissions, install). An App with
no key can do nothing even once installed, and the import's one-time string expires after an
hour, so it comes first. The second link, the App's advanced settings, is where it is deleted
to be created again when the string is gone (`app-import` takes only a manifest code).

## Decision 4: the fake

`internal/testsupport/cloudkms`: keys with labels and versions with states, set per test
(`SetKey(name, label, states...)`); the two GETs with the filters above; `Fail(code, status,
message)`; records requests. The sign-in tests give every App of their `APP_KEYS` a key with an
enabled version unless a scenario says otherwise.
