## MODIFIED Requirements

### Requirement: The setup page offers to create the sign-in App
`GET /setup` without a `code`, from a browser without a session, SHALL answer 200 with a page that
shows the sign-in App's manifest, its `redirect_url` set to `<address>/setup`, as text, and a form
that posts it in the field `manifest` to GitHub's address for a new App of the organization with a
new random `state`. It SHALL set a setup cookie for an hour that holds the state sealed as the
pre-sign-in cookie's, and SHALL make no request to GitHub, the metadata server or Secret Manager.

#### Scenario: The Create form
- **WHEN** a browser without a session asks for `GET /setup`
- **THEN** the answer is 200 with a form whose method is `post` and whose action is `https://github.com/organizations/tunnel49/settings/apps/new?state=<a state>`, holding the field `manifest` whose value is JSON equal to the sign-in App's manifest with `"redirect_url":"https://tackler.example/setup"`
- **AND** the page shows that manifest as text
- **AND** no request reached any fake

#### Scenario: The setup cookie
- **WHEN** a browser asks for `GET /setup`
- **THEN** the answer sets a cookie named `__Host-setup`, with `HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/` and `Max-Age=3600`
- **AND** its value, as it is and decoded from base64url, doesn't hold the form's `state`

#### Scenario: Every setup has its own state
- **WHEN** two browsers ask for `GET /setup`
- **THEN** their form's `state` and their setup cookie values differ, and each `state` holds at least 128 random bits

### Requirement: An App that isn't installed links to its setup and install pages
The row of an App that isn't installed SHALL say whether GitHub knows it, asked with the
signed-in user's token (`GET /apps/<name>`), the same for every App: known, it isn't installed and
links to its install page only; unknown (404), it isn't created and links to its setup page
(`/setup` for the sign-in App, `/setup?app=<name>` for the others) only.

#### Scenario: An App that isn't installed
- **WHEN** a signed-in browser asks for `GET /` and the organization has only `t49-tackler-signin` installed, and GitHub knows `t49-tackler-labels`
- **THEN** the row of `t49-tackler-labels` says it isn't installed and links to `https://github.com/apps/t49-tackler-labels/installations/new`, and not to `/setup?app=t49-tackler-labels`

#### Scenario: An App that isn't created
- **WHEN** a signed-in browser asks for `GET /` and the organization has only `t49-tackler-signin` installed, and GitHub answers 404 for `t49-tackler-labels`
- **THEN** the row of `t49-tackler-labels` says it isn't created and links to `/setup?app=t49-tackler-labels`, and not to its install page

#### Scenario: The sign-in App's row
- **WHEN** a signed-in browser asks for `GET /` and the organization has only `t49-tackler-labels` installed, on all repositories, with the labels manifest's permissions, and GitHub knows `t49-tackler-signin`
- **THEN** the row of `t49-tackler-signin` says it isn't installed and links to `https://github.com/apps/t49-tackler-signin/installations/new` only, and the row of `t49-tackler-labels` says it is ready

## ADDED Requirements

### Requirement: GitHub's failed answer about an App is shown in its row
When GitHub answers the question about an App with anything but the App or 404, the row SHALL
hold GitHub's message and link to both the App's setup page and its install page.

#### Scenario: GitHub can't tell
- **WHEN** a signed-in browser asks for `GET /`, the organization has only `t49-tackler-signin` installed, and GitHub answers 500 with the message `example-failure` for `t49-tackler-labels`
- **THEN** the row of `t49-tackler-labels` holds `example-failure` and links to `/setup?app=t49-tackler-labels` and to its install page

### Requirement: Signed in, the setup page is the App status
`GET /setup` with neither `code` nor `app`, from a signed-in browser, SHALL redirect with 303 to
`/`, set no cookie and ask no fake.

#### Scenario: Signed in, /setup leads to the App status
- **WHEN** a signed-in browser asks for `GET /setup`
- **THEN** the answer is 303 to `/`, sets no cookie, and no request reached any fake after the sign-in
