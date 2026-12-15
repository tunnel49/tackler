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

### Requirement: The setup page offers to create each of Tackler's Apps
`GET /setup` SHALL link to `/setup?app=<name>` for each App in `APP_MANIFESTS`, before anything
it shows of the sign-in App. `GET /setup?app=<name>` SHALL answer as `GET /setup` does without a
session, with that App's manifest. For a name that isn't one of them it SHALL answer 404 with a
page that links to `/setup`, setting no cookie. No request SHALL reach GitHub, the metadata
server or Secret Manager.

#### Scenario: The setup page links to each App
- **WHEN** a browser asks for `GET /setup`, `APP_MANIFESTS` being `[{"name":"t49-tackler-labels","url":"https://tackler.example","public":false}]` (as in every scenario of this requirement and the next)
- **THEN** the page links to `/setup?app=t49-tackler-labels`, and that link comes before the sign-in App's form

#### Scenario: The Create form of another App
- **WHEN** a browser asks for `GET /setup?app=t49-tackler-labels`
- **THEN** the answer is 200 with a form whose action is `https://github.com/organizations/tunnel49/settings/apps/new?state=<a state>`, holding the field `manifest` whose value is JSON equal to the labels manifest of `APP_MANIFESTS` with `"redirect_url":"https://tackler.example/setup"`
- **AND** it sets the setup cookie, and no request reached any fake

#### Scenario: An App that isn't Tackler's
- **WHEN** a browser asks for `GET /setup?app=someone-else`
- **THEN** the answer is 404, its page links to `/setup`, it sets no cookie, and no request reached any fake

## ADDED Requirements

### Requirement: Signed in, the setup page offers no sign-in App
`GET /setup` from a browser with a session SHALL show no Create form for the sign-in App, SHALL
say that the sign-in App is set up (the session came through it), and SHALL set no setup cookie.

#### Scenario: Signed in, the sign-in App is set up
- **WHEN** a signed-in browser asks for `GET /setup`
- **THEN** the answer is 200, holds no form and no `manifest` field, says that the sign-in App is set up, and sets no cookie
- **AND** it still links to `/setup?app=t49-tackler-labels`, and no request reached any fake after the sign-in
