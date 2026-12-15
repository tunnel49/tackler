## MODIFIED Requirements

### Requirement: The service needs its settings to start
The service SHALL start only when the approver's GitHub user ID, the organization, its own
address, the sign-in secret's name, the sign-in App's manifest, the other Apps' manifests, the
key ring (`KEYRING`), the App keys' labels (`APP_KEYS`) and the import page (`APP_IMPORT_URL`)
are all set; otherwise it SHALL stop before listening, with one log line that names each missing
setting.

#### Scenario: A setting is missing
- **WHEN** the service is started without the organization, without the approver's ID, without the sign-in App's manifest, without `APP_MANIFESTS`, without `KEYRING`, without `APP_KEYS` or without `APP_IMPORT_URL`
- **THEN** it returns an error before it listens, and the log names the missing setting
- **AND** no request reached any fake

## ADDED Requirements

### Requirement: The service starts only with a key label for every App
The service SHALL start only when `APP_KEYS` is a JSON object whose names are exactly the Apps of
`APP_MANIFESTS`, each with a label value that isn't empty; otherwise it SHALL stop before
listening, with one log line that names `APP_KEYS`.

#### Scenario: APP_KEYS doesn't name every App
- **WHEN** the service is started with `APP_KEYS` set to `["app-labels"]` (not an object), `{}`, `{"t49-tackler-labels":""}`, or `{"t49-tackler-labels":"app-labels","t49-tackler-repos":"app-repos"}`
- **THEN** it returns an error before it listens, and the log names `APP_KEYS`
- **AND** no request reached any fake

### Requirement: An App whose key isn't imported links to the import
Signed in, the row of an App of `APP_MANIFESTS` that GitHub knows (installed or not) SHALL say
its key isn't imported when Cloud KMS lists no enabled version of the one key on `KEYRING`
labelled `tackler-role=<its APP_KEYS value>`, and link to `APP_IMPORT_URL` and to the App's
settings, `https://github.com/organizations/<org>/settings/apps/<name>/advanced`, and to nothing
else. The service SHALL ask Cloud KMS as its own Google identity, with reads only.

#### Scenario: An installed App whose key isn't imported
- **WHEN** a signed-in browser asks for `GET /`, `t49-tackler-labels` is installed on all repositories with its manifest's permissions, and its key `projects/seed/locations/europe-north1/keyRings/ring/cryptoKeys/labels` has only a disabled version
- **THEN** the row of `t49-tackler-labels` says its key isn't imported, links to `https://github.com/tunnel49/tackler/actions/workflows/app-import.yaml` and to `https://github.com/organizations/tunnel49/settings/apps/t49-tackler-labels/advanced`, and doesn't say it is ready

#### Scenario: An App not installed whose key isn't imported
- **WHEN** a signed-in browser asks for `GET /`, GitHub knows `t49-tackler-labels` but it isn't installed, and its key has no version
- **THEN** the row of `t49-tackler-labels` says its key isn't imported, and doesn't link to its install page

#### Scenario: The key is read as the service's own identity
- **WHEN** a signed-in browser asks for `GET /` and `t49-tackler-labels` is installed
- **THEN** every request Cloud KMS got is a `GET` with the token `ya29.example`, and one of them lists the keys of `projects/seed/locations/europe-north1/keyRings/ring` labelled `tackler-role=app-labels`

#### Scenario: The sign-in App's key isn't asked
- **WHEN** a signed-in browser asks for `GET /` and `t49-tackler-signin` and `t49-tackler-labels` are installed
- **THEN** no request Cloud KMS got names `app-signin` or `t49-tackler-signin`

### Requirement: Cloud KMS's failed answer about an App's key is shown in its row
When Cloud KMS, or the metadata server for its token, fails the question about an App's key, or
more or fewer than one key carries its label, the row SHALL hold the answer's message (or the
number of keys) and link to `APP_IMPORT_URL`, and SHALL NOT say the App is ready.

#### Scenario: Cloud KMS can't tell
- **WHEN** a signed-in browser asks for `GET /`, `t49-tackler-labels` is installed, and Cloud KMS answers 403 with the status `PERMISSION_DENIED` and the message `example-denied`
- **THEN** the row of `t49-tackler-labels` holds `example-denied`, links to `https://github.com/tunnel49/tackler/actions/workflows/app-import.yaml`, and doesn't say it is ready
