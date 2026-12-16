## MODIFIED Requirements

### Requirement: The signed-in page shows a row for each of Tackler's Apps
Signed in, when the installed Apps were read completely, `GET /` SHALL show a row for the
sign-in App and for each App of `APP_MANIFESTS`, in that order, with one cell per check in the
columns Created, Key imported, Installed and Permissions, then its next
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
- **THEN** the row of `t49-tackler-labels` has `✓` under Created and Key imported, `✗` under Installed, `–` under Permissions, and links to `https://github.com/apps/t49-tackler-labels/installations/new`, and not to `/setup?app=t49-tackler-labels`

#### Scenario: An App that isn't created
- **WHEN** a signed-in browser asks for `GET /` and the organization has only `t49-tackler-signin` installed, and GitHub answers 404 for `t49-tackler-labels`
- **THEN** the row of `t49-tackler-labels` has `✗` under Created and Installed, `–` under Key imported and Permissions, and links to `/setup?app=t49-tackler-labels`, and not to its install page

#### Scenario: The sign-in App's row
- **WHEN** a signed-in browser asks for `GET /` and the organization has only `t49-tackler-labels` installed, on all repositories, with the labels manifest's permissions, and GitHub knows `t49-tackler-signin`
- **THEN** the row of `t49-tackler-signin` has `✓` under Created, `n/a` under Key imported, `✗` under Installed, and links to `https://github.com/apps/t49-tackler-signin/installations/new` only, and the row of `t49-tackler-labels` has `✓` under every check

### Requirement: An App on too few repositories links to its installation
An installed App SHALL have `✓` under Installed when it is installed on the repositories it
needs: all of them for an App of `APP_MANIFESTS`, any for the sign-in App. An App of
`APP_MANIFESTS` installed on selected repositories only SHALL have `⚠` under Installed, its row
then linking to its installation's settings,
`https://github.com/organizations/<org>/settings/installations/<id>`.

#### Scenario: An App on selected repositories only
- **WHEN** `t49-tackler-labels` is installed (installation 7) on selected repositories, with its manifest's permissions
- **THEN** its row has `⚠` under Installed, `✓` under Permissions, and links to `https://github.com/organizations/tunnel49/settings/installations/7`

#### Scenario: The sign-in App on selected repositories
- **WHEN** `t49-tackler-signin` is installed on selected repositories with its manifest's permissions
- **THEN** its row has `✓` under Installed

### Requirement: An App behind its manifest links to its installation
An installed App SHALL have `✓` under Permissions when its permissions are its manifest's
`default_permissions`, `metadata: read` aside, and `✗` otherwise, its row then linking to its
installation's settings.

#### Scenario: An App behind its manifest's permissions
- **WHEN** `t49-tackler-labels` is installed (installation 7) on all repositories with `issues: read` and `metadata: read`, and its manifest asks `issues: write`
- **THEN** its row has `✗` under Permissions, `✓` under Installed, and links to `https://github.com/organizations/tunnel49/settings/installations/7`

### Requirement: Each check's cell holds a mark
Each check's cell SHALL hold `✓` when the check passed, `✗` when it failed, `⚠` when it passed with a warning (the App works but needs attention), `n/a` when the
check doesn't apply to the App, `–` when it wasn't checked because it needs an App that is
created, or installed, or `?` followed by the upstream message when the answer couldn't be had.
Under the table a legend SHALL say what each mark means. A row is ready when no cell
holds `✗` or `?`; `⚠` doesn't stop it being ready.

#### Scenario: Checks that can't be made
- **WHEN** a signed-in browser asks for `GET /` and GitHub answers 404 for `t49-tackler-labels`
- **THEN** the row of `t49-tackler-labels` has `✗` under Created and Installed, and `–` under Key imported and Permissions

#### Scenario: The legend
- **WHEN** a signed-in browser asks for `GET /`
- **THEN** the page says, below the table of Tackler's Apps, what `✓`, `✗`, `⚠`, `–`, `n/a` and `?` mean
