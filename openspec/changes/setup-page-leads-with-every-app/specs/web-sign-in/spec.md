## MODIFIED Requirements

### Requirement: The setup page offers to create the sign-in App
`GET /setup` without a `code`, from a browser without a session, while the sign-in secret has no
version, SHALL answer 200 with a page that shows the sign-in App's manifest, its `redirect_url`
set to `<address>/setup`, as text, and a form that posts it in the field `manifest` to GitHub's
address for a new App of the organization with a new random `state`, and SHALL set a setup
cookie for an hour that holds the state sealed as the pre-sign-in cookie's. It SHALL make no
request to GitHub.

#### Scenario: The Create form
- **WHEN** a browser without a session asks for `GET /setup` while the sign-in secret has no version
- **THEN** the answer is 200 with a form whose method is `post` and whose action is `https://github.com/organizations/tunnel49/settings/apps/new?state=<a state>`, holding the field `manifest` whose value is JSON equal to the sign-in App's manifest with `"redirect_url":"https://tackler.example/setup"`
- **AND** the page shows that manifest as text
- **AND** no request reached GitHub

#### Scenario: The setup cookie
- **WHEN** a browser asks for `GET /setup` while the sign-in secret has no version
- **THEN** the answer sets a cookie named `__Host-setup`, with `HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/` and `Max-Age=3600`
- **AND** its value, as it is and decoded from base64url, doesn't hold the form's `state`

#### Scenario: Every setup has its own state
- **WHEN** two browsers ask for `GET /setup` while the sign-in secret has no version
- **THEN** their form's `state` and their setup cookie values differ, and each `state` holds at least 128 random bits

### Requirement: The setup page offers to create each of Tackler's Apps
`GET /setup` SHALL link to `/setup?app=<name>` for each App in `APP_MANIFESTS`, before anything
it shows of the sign-in App. `GET /setup?app=<name>` SHALL answer as `GET /setup` does when the
sign-in App isn't set up, with that App's manifest, signed in or not. For a name that isn't one
of them it SHALL answer 404 with a page that links to `/setup`, setting no cookie. `?app=` SHALL
make no request to GitHub, the metadata server or Secret Manager.

#### Scenario: The setup page links to each App
- **WHEN** a browser asks for `GET /setup` while the sign-in secret has no version, `APP_MANIFESTS` being `[{"name":"t49-tackler-labels","url":"https://tackler.example","public":false}]` (as in every scenario of this requirement and the next)
- **THEN** the page links to `/setup?app=t49-tackler-labels`, and that link comes before the sign-in App's form

#### Scenario: The Create form of another App
- **WHEN** a browser asks for `GET /setup?app=t49-tackler-labels`, without a session and again signed in
- **THEN** each answer is 200 with a form whose action is `https://github.com/organizations/tunnel49/settings/apps/new?state=<a state>`, holding the field `manifest` whose value is JSON equal to the labels manifest of `APP_MANIFESTS` with `"redirect_url":"https://tackler.example/setup"`
- **AND** it sets the setup cookie, and no request reached any fake (after the sign-in)

#### Scenario: An App that isn't Tackler's
- **WHEN** a browser asks for `GET /setup?app=someone-else`
- **THEN** the answer is 404, its page links to `/setup`, it sets no cookie, and no request reached any fake

## ADDED Requirements

### Requirement: The setup page offers the sign-in App only while it isn't set up
`GET /setup` without a `code` SHALL show no Create form for the sign-in App, set no setup cookie
and say that the sign-in App is set up, when the browser is signed in (it signed in through the
App; nothing is asked of Secret Manager) or when the sign-in secret has a version (read as the
service reads it to sign in). When Secret Manager can't say, it SHALL answer 503 with a page that
holds the upstream reason and offers no form.

#### Scenario: Signed in, the sign-in App is set up
- **WHEN** a signed-in browser asks for `GET /setup`
- **THEN** the answer is 200, holds no form and no `manifest` field, says that the sign-in App is set up, sets no cookie, and still links to `/setup?app=t49-tackler-labels`
- **AND** no request reached any fake after the sign-in

#### Scenario: The secret has a version
- **WHEN** a browser without a session asks for `GET /setup` while the sign-in secret's latest version holds the App's client ID and secret
- **THEN** the answer is 200, holds no form and no `manifest` field, says that the sign-in App is set up, sets no cookie, and links to `/setup?app=t49-tackler-labels`
- **AND** no request reached GitHub

#### Scenario: Secret Manager can't say
- **WHEN** a browser without a session asks for `GET /setup` and Secret Manager answers 403 with the message `example-denied`
- **THEN** the answer is 503, its page holds `example-denied` and no form, and it sets no cookie
