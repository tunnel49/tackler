## MODIFIED Requirements

### Requirement: A sign-in App that isn't set up stops before GitHub
When the sign-in secret has no version, `GET /signin` SHALL show a page that says the sign-in
App isn't set up, names the workflow `Setup · Import an App key` and links to its setup page,
`/setup?app=<the sign-in App's name>`, and
SHALL make no request to GitHub.

#### Scenario: No version of the secret yet
- **WHEN** Secret Manager answers the access to the latest version with 404 `NOT_FOUND` and a browser asks for `GET /signin`
- **THEN** the page says the sign-in App isn't set up, names `Setup · Import an App key` and links to `/setup?app=t49-tackler-signin`
- **AND** no request reached any GitHub fake

#### Scenario: A secret that isn't the App's
- **WHEN** the latest version holds something that is not JSON with a `client_id` and a `client_secret`
- **THEN** the page says the sign-in secret can't be read, shows nothing of its value, and no request reached GitHub

### Requirement: The setup page offers to create the sign-in App
`GET /setup?app=<the sign-in App's name>` without a `code` SHALL answer 200 with a page that
shows the sign-in App's manifest, its `redirect_url` set to `<address>/setup`, as text, and a form
that posts it in the field `manifest` to GitHub's address for a new App of the organization with a
new random `state`. It SHALL set a setup cookie for an hour that holds the state sealed as the
pre-sign-in cookie's, and SHALL make no request to GitHub, the metadata server or Secret Manager.

#### Scenario: The Create form
- **WHEN** a browser without a session asks for `GET /setup?app=t49-tackler-signin`
- **THEN** the answer is 200 with a form whose method is `post` and whose action is `https://github.com/organizations/tunnel49/settings/apps/new?state=<a state>`, holding the field `manifest` whose value is JSON equal to the sign-in App's manifest with `"redirect_url":"https://tackler.example/setup"`
- **AND** the page shows that manifest as text
- **AND** no request reached any fake

#### Scenario: The setup cookie
- **WHEN** a browser asks for `GET /setup?app=t49-tackler-signin`
- **THEN** the answer sets a cookie named `__Host-setup`, with `HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/` and `Max-Age=3600`
- **AND** its value, as it is and decoded from base64url, doesn't hold the form's `state`

#### Scenario: Every setup has its own state
- **WHEN** two browsers ask for `GET /setup?app=t49-tackler-signin`
- **THEN** their form's `state` and their setup cookie values differ, and each `state` holds at least 128 random bits

### Requirement: GitHub's code is shown only to the browser that started the setup
`GET /setup?code=<code>&state=<state>` SHALL, when `state` is the one sealed in the browser's
setup cookie by this run of the service at most an hour before, answer 200 with a page that shows
as text the one string to copy into `Setup · Import an App key`, `<App name>:<code>`, the steps to
import it and a link to that workflow; otherwise 400, with a page that doesn't hold the code and
links to `/setup`. The service SHALL never redeem the code, nor log the code or the state.

#### Scenario: The code is shown with the steps
- **WHEN** a browser asks for `GET /setup?app=t49-tackler-signin` and comes back with `GET /setup?code=c0de-setup&state=<its form's state>` and its setup cookie
- **THEN** the answer is 200 and its page holds `t49-tackler-signin:c0de-setup`, names `Setup · Import an App key`, and links to `https://github.com/tunnel49/tackler/actions/workflows/app-import.yaml`
- **AND** no request reached any fake

#### Scenario: A return without its valid state is refused
- **WHEN** after `GET /setup?app=t49-tackler-signin` the browser comes back with `code=c0de-setup` and no `state`, another `state`, no setup cookie, the setup cookie with one character changed
- **THEN** the answer is 400, its page doesn't hold `c0de-setup` and links to `/setup`

#### Scenario: An expired setup is refused
- **WHEN** the clock moves an hour and one second between `GET /setup?app=t49-tackler-signin` and the return with its state and cookie
- **THEN** the answer is 400 and its page doesn't hold `c0de-setup`

#### Scenario: A restart cancels setups under way
- **WHEN** a browser asks for `GET /setup?app=t49-tackler-signin`, the service is started again with the same settings, and the browser comes back to the new service with its state and setup cookie
- **THEN** the answer is 400 and its page doesn't hold `c0de-setup`

#### Scenario: The code's page is neither kept nor referred
- **WHEN** a browser comes back with `code=c0de-setup` and its state and cookie
- **THEN** the answer carries `Cache-Control: no-store` and `Referrer-Policy: no-referrer`

#### Scenario: The code never reaches the log
- **WHEN** a browser comes back with `code=c0de-setup` once with its state and cookie and once with another state
- **THEN** neither `c0de-setup` nor the state appears in the log

### Requirement: The setup page's form may go to GitHub only
Every answer to `/setup` SHALL carry the five headers of "Every answer carries the security
headers", with `form-action` naming GitHub's web address (the fake's in tests) instead of
`'self'` in its content security policy.

#### Scenario: The setup page's policy
- **WHEN** a browser asks for `GET /setup?app=t49-tackler-signin`, and comes back with `code=c0de-setup` once with its state and cookie and once with another state
- **THEN** each answer carries `Content-Security-Policy: default-src 'none'; style-src 'self'; img-src 'self'; form-action https://github.com; frame-ancestors 'none'; base-uri 'none'` and the other four headers with exactly the values above

### Requirement: A setup cookie and a pre-sign-in cookie don't stand in for each other
A setup cookie's value SHALL be refused where a pre-sign-in cookie is expected, and a
pre-sign-in cookie's value where a setup cookie is expected, as an altered cookie is.

#### Scenario: A setup cookie isn't a pre-sign-in cookie
- **WHEN** a browser asks for `GET /setup?app=t49-tackler-signin` and sends the callback with the form's `state` and the setup cookie's value as the pre-sign-in cookie
- **THEN** the answer is 400 and no code is exchanged

#### Scenario: A pre-sign-in cookie isn't a setup cookie
- **WHEN** a browser asks for `GET /signin` and comes back to `GET /setup?code=c0de-setup` with that sign-in's `state` and the pre-sign-in cookie's value as the setup cookie
- **THEN** the answer is 400 and its page doesn't hold `c0de-setup`

### Requirement: An App that isn't installed links to its setup and install pages
The row of an App that isn't installed SHALL say whether GitHub knows it, asked with the
signed-in user's token (`GET /apps/<name>`), the same for every App: known, it isn't installed and
links to its install page only; unknown (404), it isn't created and links to its setup page
(`/setup?app=<name>`, the same for every App) only.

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

### Requirement: Each of Tackler's Apps has its own Create form
`GET /setup?app=<name>` SHALL answer, for each App in `APP_MANIFESTS`, as it does for the sign-in
App, with that App's manifest. For a name that isn't one
of them it SHALL answer 404 with a page that links to `/setup`, setting no cookie. No request
SHALL reach GitHub, the metadata server or Secret Manager.

#### Scenario: The Create form of another App
- **WHEN** a browser asks for `GET /setup?app=t49-tackler-labels`, `APP_MANIFESTS` being `[{"name":"t49-tackler-labels","url":"https://tackler.example","public":false}]` (as in every scenario of this requirement and the next)
- **THEN** the answer is 200 with a form whose action is `https://github.com/organizations/tunnel49/settings/apps/new?state=<a state>`, holding the field `manifest` whose value is JSON equal to the labels manifest of `APP_MANIFESTS` with `"redirect_url":"https://tackler.example/setup"`
- **AND** it sets the setup cookie, and no request reached any fake

#### Scenario: An App that isn't Tackler's
- **WHEN** a browser asks for `GET /setup?app=someone-else`
- **THEN** the answer is 404, its page links to `/setup`, it sets no cookie, and no request reached any fake

### Requirement: The setup page without an App leads to the start
`GET /setup` with neither `code` nor `app` SHALL redirect with 303 to `/`, signed in or not,
setting no cookie and asking no fake: `/` is the sign-in, and signed in, every App's status.

#### Scenario: /setup leads to the start
- **WHEN** a browser without a session asks for `GET /setup`, and a signed-in browser asks for `GET /setup`
- **THEN** each answer is 303 to `/` and sets no cookie, and no request reached any fake but the sign-in's

## REMOVED Requirements

### Requirement: Signed in, the setup page is the App status
**Reason**: Plain `/setup` now leads to `/` for every browser, signed in or not ("The setup page
without an App leads to the start"); the sign-in App's Create form is `/setup?app=<its name>`,
reached from the failed sign-in, as every other App's is from its row.
**Migration**: None.

### Requirement: The setup page offers to create each of Tackler's Apps
**Reason**: The Create page no longer lists the other Apps (the status table gives each App's
next step); replaced by "Each of Tackler's Apps has its own Create form".
**Migration**: None.
