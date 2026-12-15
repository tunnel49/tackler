## ADDED Requirements

### Requirement: Each check's cell holds a mark
Each check's cell SHALL hold `✓` when the check passed, `✗` when it failed, `–` when it wasn't
checked (it doesn't apply to the App, or needs an App that is created, or installed), or `?`
followed by the upstream message when the answer couldn't be had. A row is ready when no cell
holds `✗` or `?`.

#### Scenario: Checks that can't be made
- **WHEN** a signed-in browser asks for `GET /` and GitHub answers 404 for `t49-tackler-labels`
- **THEN** the row of `t49-tackler-labels` has `✗` under Created and Installed, and `–` under Key imported, Right repositories and Permissions

## MODIFIED Requirements

### Requirement: The signed-in page shows a row for each of Tackler's Apps
Signed in, when the installed Apps were read completely, `GET /` SHALL show a row for the
sign-in App and for each App of `APP_MANIFESTS`, in that order, with one cell per check in the
columns Created, Key imported, Installed, Right repositories and Permissions, then its next
step and the modules it blocks. Otherwise no such row SHALL be shown.

#### Scenario: No rows when the installed Apps couldn't be read
- **WHEN** GitHub fails the list of installed Apps
- **THEN** the page shows no row for `t49-tackler-labels`

### Requirement: An App that isn't installed links to its setup and install pages
Whether an App that isn't installed is created SHALL be asked of GitHub with the signed-in
user's token (`GET /apps/<name>`), the same for every App; an installed App is created without
asking. Known: Created `✓`, and the row links to its install page only (unless an earlier
check's step comes first). Unknown (404): Created `✗`, and the row links to its setup page
(`/setup?app=<name>`, the same for every App) only.

#### Scenario: An App that isn't installed
- **WHEN** a signed-in browser asks for `GET /` and the organization has only `t49-tackler-signin` installed, and GitHub knows `t49-tackler-labels`, its key imported
- **THEN** the row of `t49-tackler-labels` has `✓` under Created and Key imported, `✗` under Installed, `–` under Right repositories and Permissions, and links to `https://github.com/apps/t49-tackler-labels/installations/new`, and not to `/setup?app=t49-tackler-labels`

#### Scenario: An App that isn't created
- **WHEN** a signed-in browser asks for `GET /` and the organization has only `t49-tackler-signin` installed, and GitHub answers 404 for `t49-tackler-labels`
- **THEN** the row of `t49-tackler-labels` has `✗` under Created and Installed, `–` under Key imported, Right repositories and Permissions, and links to `/setup?app=t49-tackler-labels`, and not to its install page

#### Scenario: The sign-in App's row
- **WHEN** a signed-in browser asks for `GET /` and the organization has only `t49-tackler-labels` installed, on all repositories, with the labels manifest's permissions, and GitHub knows `t49-tackler-signin`
- **THEN** the row of `t49-tackler-signin` has `✓` under Created, `–` under Key imported, `✗` under Installed, and links to `https://github.com/apps/t49-tackler-signin/installations/new` only, and the row of `t49-tackler-labels` has `✓` under every check

### Requirement: An App on too few repositories links to its installation
An installed App SHALL have `✓` under Right repositories when it is installed on the
repositories it needs: all of them for an App of `APP_MANIFESTS`, any for the sign-in App. An
App of `APP_MANIFESTS` on selected repositories only SHALL have `✗`, its row then linking to its
installation's settings, `https://github.com/organizations/<org>/settings/installations/<id>`.

#### Scenario: An App on selected repositories only
- **WHEN** `t49-tackler-labels` is installed (installation 7) on selected repositories, with its manifest's permissions
- **THEN** its row has `✗` under Right repositories, `✓` under Permissions, and links to `https://github.com/organizations/tunnel49/settings/installations/7`

#### Scenario: The sign-in App on selected repositories
- **WHEN** `t49-tackler-signin` is installed on selected repositories with its manifest's permissions
- **THEN** its row has `✓` under Right repositories

### Requirement: An App behind its manifest links to its installation
An installed App SHALL have `✓` under Permissions when its permissions are its manifest's
`default_permissions`, `metadata: read` aside, and `✗` otherwise, its row then linking to its
installation's settings.

#### Scenario: An App behind its manifest's permissions
- **WHEN** `t49-tackler-labels` is installed (installation 7) on all repositories with `issues: read` and `metadata: read`, and its manifest asks `issues: write`
- **THEN** its row has `✗` under Permissions, `✓` under Right repositories, and links to `https://github.com/organizations/tunnel49/settings/installations/7`

### Requirement: A ready App needs nothing
A ready row SHALL hold no link.

#### Scenario: A ready App
- **WHEN** `t49-tackler-labels` is installed on all repositories with `issues: write` and `metadata: read`, its manifest asking `issues: write` only, its key imported
- **THEN** its row has `✓` under every check and holds no link

### Requirement: GitHub's failed answer about an App is shown in its row
When GitHub answers the question about an App with anything but the App or 404, its Created
cell SHALL hold `?` and GitHub's message, Key imported `–`, and the row SHALL link to both the
App's setup page and its install page.

#### Scenario: GitHub can't tell
- **WHEN** a signed-in browser asks for `GET /`, the organization has only `t49-tackler-signin` installed, and GitHub answers 500 with the message `example-failure` for `t49-tackler-labels`
- **THEN** the row of `t49-tackler-labels` has `?` and `example-failure` under Created, and links to `/setup?app=t49-tackler-labels` and to its install page

### Requirement: An App whose key isn't imported links to the import
Signed in, an App of `APP_MANIFESTS` that is created SHALL have `✗` under Key imported when
Cloud KMS lists no enabled version of the one key on `KEYRING` labelled `tackler-role=<its
APP_KEYS value>`, and `✓` when it lists one; with `✗` the row SHALL link to `APP_IMPORT_URL` and
to the App's settings, `https://github.com/organizations/<org>/settings/apps/<name>/advanced`,
and to nothing else. The service SHALL ask Cloud KMS as its own Google identity, with reads only.

#### Scenario: An installed App whose key isn't imported
- **WHEN** a signed-in browser asks for `GET /`, `t49-tackler-labels` is installed on all repositories with its manifest's permissions, and its key `projects/seed/locations/europe-north1/keyRings/ring/cryptoKeys/labels` has only a disabled version
- **THEN** the row of `t49-tackler-labels` has `✗` under Key imported and `✓` under Installed, links to `https://github.com/tunnel49/tackler/actions/workflows/app-import.yaml` and to `https://github.com/organizations/tunnel49/settings/apps/t49-tackler-labels/advanced`, and to no installation

#### Scenario: An App not installed whose key isn't imported
- **WHEN** a signed-in browser asks for `GET /`, GitHub knows `t49-tackler-labels` but it isn't installed, and its key has no version
- **THEN** the row of `t49-tackler-labels` has `✗` under Key imported and Installed, and doesn't link to its install page

#### Scenario: The key is read as the service's own identity
- **WHEN** a signed-in browser asks for `GET /` and `t49-tackler-labels` is installed
- **THEN** every request Cloud KMS got is a `GET` with the token `ya29.example`, and one of them lists the keys of `projects/seed/locations/europe-north1/keyRings/ring` labelled `tackler-role=app-labels`

#### Scenario: The sign-in App's key isn't asked
- **WHEN** a signed-in browser asks for `GET /` and `t49-tackler-signin` and `t49-tackler-labels` are installed
- **THEN** no request Cloud KMS got names `app-signin` or `t49-tackler-signin`

### Requirement: Cloud KMS's failed answer about an App's key is shown in its row
When Cloud KMS, or the metadata server for its token, fails the question about an App's key, or
more or fewer than one key carries its label, its Key imported cell SHALL hold `?` and the
answer's message (or the number of keys), and the row SHALL link to `APP_IMPORT_URL`.

#### Scenario: Cloud KMS can't tell
- **WHEN** a signed-in browser asks for `GET /`, `t49-tackler-labels` is installed, and Cloud KMS answers 403 with the status `PERMISSION_DENIED` and the message `example-denied`
- **THEN** the row of `t49-tackler-labels` has `?` and `example-denied` under Key imported, and links to `https://github.com/tunnel49/tackler/actions/workflows/app-import.yaml`

### Requirement: A row that isn't ready names the modules it blocks
Signed in, the row of an App of `APP_MANIFESTS` that isn't ready SHALL name the stage 2 modules
Plan leaves out for it: for the App whose `APP_KEYS` label is `app-readonly`, every module with a
credential (`labels`, `planning`, `repos`); for `app-<module>`, that module. A ready App's row and
the sign-in App's row SHALL name none.

#### Scenario: A module App that isn't ready blocks its module
- **WHEN** a signed-in browser asks for `GET /` and GitHub answers 404 for `t49-tackler-labels`
- **THEN** the row of `t49-tackler-labels` names the module `labels` as blocked, and no other module

#### Scenario: The read-only App blocks every module
- **WHEN** a signed-in browser asks for `GET /`, `APP_MANIFESTS` also holding `{"name":"t49-tackler-plan"}` and `APP_KEYS` naming it with `app-readonly`, and GitHub answers 404 for `t49-tackler-plan`
- **THEN** the row of `t49-tackler-plan` names the modules `labels`, `planning` and `repos` as blocked

#### Scenario: A ready App blocks nothing
- **WHEN** a signed-in browser asks for `GET /` and `t49-tackler-labels` is installed on all repositories with its manifest's permissions, its key imported
- **THEN** the row of `t49-tackler-labels` has `✓` under every check and names no module as blocked
