## ADDED Requirements

### Requirement: The signed-in page shows a row for each of Tackler's Apps
Signed in, when the installed Apps were read completely, `GET /` SHALL show a row for the
sign-in App and for each App of `APP_MANIFESTS`, in that order, each with a status taken from
the installed Apps alone; when they weren't read completely, no such row SHALL be shown.

#### Scenario: No rows when the installed Apps couldn't be read
- **WHEN** GitHub fails the list of installed Apps
- **THEN** the page shows no row for `t49-tackler-labels`

### Requirement: An App that isn't installed links to its setup and install pages
The row of an App that isn't installed SHALL say so and link to its setup page (`/setup` for the
sign-in App, `/setup?app=<name>` for the others) and to its install page.

#### Scenario: An App that isn't installed
- **WHEN** a signed-in browser asks for `GET /` and the organization has only `t49-tackler-signin` installed
- **THEN** the row of `t49-tackler-labels` says it isn't installed and links to `/setup?app=t49-tackler-labels` and `https://github.com/apps/t49-tackler-labels/installations/new`

#### Scenario: The sign-in App's row
- **WHEN** a signed-in browser asks for `GET /` and the organization has only `t49-tackler-labels` installed, on all repositories, with the labels manifest's permissions
- **THEN** the row of `t49-tackler-signin` says it isn't installed and links to `/setup`, and the row of `t49-tackler-labels` says it is ready

### Requirement: An App on too few repositories links to its installation
The row of an App of `APP_MANIFESTS` installed on selected repositories only SHALL say so and
link to its installation's settings, `https://github.com/organizations/<org>/settings/installations/<id>`.

#### Scenario: An App on selected repositories only
- **WHEN** `t49-tackler-labels` is installed (installation 7) on selected repositories, with its manifest's permissions
- **THEN** its row says it is on selected repositories only and links to `https://github.com/organizations/tunnel49/settings/installations/7`

### Requirement: An App behind its manifest links to its installation
The row of an installed App whose permissions differ from its manifest's `default_permissions`,
`metadata: read` aside, SHALL say so and link to its installation's settings.

#### Scenario: An App behind its manifest's permissions
- **WHEN** `t49-tackler-labels` is installed (installation 7) on all repositories with `issues: read` and `metadata: read`, and its manifest asks `issues: write`
- **THEN** its row says its permissions differ from its manifest and links to `https://github.com/organizations/tunnel49/settings/installations/7`

### Requirement: A ready App needs nothing
The row of any other installed App SHALL say it is ready and hold no link.

#### Scenario: A ready App
- **WHEN** `t49-tackler-labels` is installed on all repositories with `issues: write` and `metadata: read`, its manifest asking `issues: write` only
- **THEN** its row says it is ready and holds no link
