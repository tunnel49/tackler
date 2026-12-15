## MODIFIED Requirements

### Requirement: Each check's cell holds a mark
Each check's cell SHALL hold `✓` when the check passed, `✗` when it failed, `n/a` when the
check doesn't apply to the App, `–` when it wasn't checked because it needs an App that is
created, or installed, or `?` followed by the upstream message when the answer couldn't be had.
Under the table a legend SHALL say what each mark means. A row is ready when no cell
holds `✗` or `?`.

#### Scenario: Checks that can't be made
- **WHEN** a signed-in browser asks for `GET /` and GitHub answers 404 for `t49-tackler-labels`
- **THEN** the row of `t49-tackler-labels` has `✗` under Created and Installed, and `–` under Key imported, Right repositories and Permissions

#### Scenario: The legend
- **WHEN** a signed-in browser asks for `GET /`
- **THEN** the page says, below the table of Tackler's Apps, what `✓`, `✗`, `–`, `n/a` and `?` mean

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
- **THEN** the row of `t49-tackler-signin` has `✓` under Created, `n/a` under Key imported, `✗` under Installed, and links to `https://github.com/apps/t49-tackler-signin/installations/new` only, and the row of `t49-tackler-labels` has `✓` under every check
