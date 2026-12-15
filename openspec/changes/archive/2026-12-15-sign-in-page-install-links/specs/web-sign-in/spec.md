## ADDED Requirements

### Requirement: The setup page links to installing the App
When `GET /setup` shows GitHub's code, its page SHALL also link to the App's install page on
GitHub, `https://github.com/apps/<App name>/installations/new`, as the step after the import.
The service SHALL still make no request to GitHub.

#### Scenario: The install link follows the import
- **WHEN** a browser comes back from GitHub to `/setup` with `code=c0de-setup`, its state and its setup cookie
- **THEN** the page links to `https://github.com/apps/t49-tackler-signin/installations/new`, after the link to `Setup · Import an App key`
- **AND** no request reached any fake

#### Scenario: A refused return shows no install link
- **WHEN** a browser comes back with `code=c0de-setup` and another state
- **THEN** the answer is 400 and its page holds no install link

### Requirement: The signed-in page links to installing the sign-in App while it isn't installed
Signed in, `GET /` SHALL show a link to `https://github.com/apps/<sign-in App name>/installations/new`
that says the sign-in App isn't installed on the organization when the installed Apps it read
don't hold the sign-in App, and SHALL show no such link when they do, or when they couldn't be read
completely.

#### Scenario: The sign-in App isn't installed
- **WHEN** a signed-in browser asks for `GET /` and the organization has only `t49-tackler-labels` installed
- **THEN** the page says `t49-tackler-signin` isn't installed and links to `https://github.com/apps/t49-tackler-signin/installations/new`

#### Scenario: The sign-in App is installed
- **WHEN** a signed-in browser asks for `GET /` and the organization has `t49-tackler-signin` installed
- **THEN** the page holds no install link

#### Scenario: The installed Apps couldn't be read
- **WHEN** a signed-in browser asks for `GET /` and GitHub fails the list of installed Apps
- **THEN** the page says the list couldn't be read and holds no install link
