## ADDED Requirements

### Requirement: The service starts only with its own App's manifest
The service SHALL start only when the setting `SIGNIN_MANIFEST` holds a JSON object whose
`callback_urls` is exactly one address, `<address>/callback`; otherwise it SHALL stop before
listening, with one log line that names `SIGNIN_MANIFEST` and says what is wrong with it. In
the scenarios, "the sign-in App's manifest" is
`{"name":"t49-tackler-signin","url":"https://tackler.example","callback_urls":["https://tackler.example/callback"],"public":false}`.

#### Scenario: A manifest that isn't a JSON object
- **WHEN** the service is started with `SIGNIN_MANIFEST` set to `{"name":` (not JSON), or to `["t49-tackler-signin"]` (JSON, not an object)
- **THEN** it returns an error before it listens, and the log names `SIGNIN_MANIFEST` and says it isn't a JSON object
- **AND** no request reached any fake

#### Scenario: A manifest for another address
- **WHEN** the service is started with the sign-in App's manifest whose `callback_urls` is `["https://elsewhere.example/callback"]`, or `["https://tackler.example/callback","https://elsewhere.example/callback"]`, or missing
- **THEN** it returns an error before it listens, and the log names `SIGNIN_MANIFEST` and `https://tackler.example/callback`
- **AND** no request reached any fake

### Requirement: The setup page offers to create the sign-in App
`GET /setup` without a `code`, with or without a session, SHALL answer 200 with a page that shows
the sign-in App's manifest, its `redirect_url` set to `<address>/setup`, as text, and a form that
posts it in the field `manifest` to GitHub's address for a new App of the organization with a new
random `state`. It SHALL set a setup cookie for an hour that holds the state sealed as the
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

### Requirement: GitHub's code is shown only to the browser that started the setup
`GET /setup?code=<code>&state=<state>` SHALL, when `state` is the one sealed in the browser's
setup cookie by this run of the service at most an hour before, answer 200 with a page that shows
the code as text, the steps to import it with `Setup · Import an App key` and a link to that
workflow; otherwise 400, with a page that doesn't hold the code and links to `/setup`. The
service SHALL never redeem the code, nor log the code or the state.

#### Scenario: The code is shown with the steps
- **WHEN** a browser asks for `GET /setup` and comes back with `GET /setup?code=c0de-setup&state=<its form's state>` and its setup cookie
- **THEN** the answer is 200 and its page holds `c0de-setup`, names `Setup · Import an App key` and `t49-tackler-signin`, and links to `https://github.com/tunnel49/tackler/actions/workflows/app-import.yaml`
- **AND** no request reached any fake

#### Scenario: A return without its valid state is refused
- **WHEN** after `GET /setup` the browser comes back with `code=c0de-setup` and no `state`, another `state`, no setup cookie, the setup cookie with one character changed
- **THEN** the answer is 400, its page doesn't hold `c0de-setup` and links to `/setup`

#### Scenario: An expired setup is refused
- **WHEN** the clock moves an hour and one second between `GET /setup` and the return with its state and cookie
- **THEN** the answer is 400 and its page doesn't hold `c0de-setup`

#### Scenario: A restart cancels setups under way
- **WHEN** a browser asks for `GET /setup`, the service is started again with the same settings, and the browser comes back to the new service with its state and setup cookie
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
- **WHEN** a browser asks for `GET /setup`, and comes back with `code=c0de-setup` once with its state and cookie and once with another state
- **THEN** each answer carries `Content-Security-Policy: default-src 'none'; style-src 'self'; img-src 'self'; form-action https://github.com; frame-ancestors 'none'; base-uri 'none'` and the other four headers with exactly the values above

### Requirement: A setup cookie and a pre-sign-in cookie don't stand in for each other
A setup cookie's value SHALL be refused where a pre-sign-in cookie is expected, and a
pre-sign-in cookie's value where a setup cookie is expected, as an altered cookie is.

#### Scenario: A setup cookie isn't a pre-sign-in cookie
- **WHEN** a browser asks for `GET /setup` and sends the callback with the form's `state` and the setup cookie's value as the pre-sign-in cookie
- **THEN** the answer is 400 and no code is exchanged

#### Scenario: A pre-sign-in cookie isn't a setup cookie
- **WHEN** a browser asks for `GET /signin` and comes back to `GET /setup?code=c0de-setup` with that sign-in's `state` and the pre-sign-in cookie's value as the setup cookie
- **THEN** the answer is 400 and its page doesn't hold `c0de-setup`

## MODIFIED Requirements

### Requirement: Every answer carries the security headers
Every answer of the service, whatever its path, method or status, SHALL carry
`Content-Security-Policy: default-src 'none'; style-src 'self'; img-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'`
(but on `/setup`, see "The setup page's form may go to GitHub only"),
`Cross-Origin-Opener-Policy: same-origin`, `Referrer-Policy: no-referrer`,
`X-Content-Type-Options: nosniff` and `Cache-Control: no-store`. No page SHALL hold a script.

#### Scenario: The home page carries the headers
- **WHEN** a browser without a session asks for `GET /`
- **THEN** the answer carries each of the five headers with exactly the values above

#### Scenario: Every other answer carries the headers
- **WHEN** the service answers a redirect to GitHub, a refused callback, a 403, a 404 for an unknown path, a 405 for a wrong method and a page that shows an upstream error
- **THEN** each answer carries each of the five headers with exactly the values above

#### Scenario: No page holds a script
- **WHEN** each page of the service is fetched, signed in and not, the setup page and both of its returns included
- **THEN** no page holds a `<script` element or an `on…=` event attribute

### Requirement: The service needs its settings to start
The service SHALL start only when the approver's GitHub user ID, the organization, its own
address, the sign-in secret's name and the sign-in App's manifest are all set; otherwise it
SHALL stop before listening, with one log line that names each missing setting.

#### Scenario: A setting is missing
- **WHEN** the service is started without the organization, without the approver's ID, or without the sign-in App's manifest
- **THEN** it returns an error before it listens, and the log names the missing setting
- **AND** no request reached any fake

### Requirement: A sign-in App that isn't set up stops before GitHub
When the sign-in secret has no version, `GET /signin` SHALL show a page that says the sign-in
App isn't set up, names the workflow `Setup · Import an App key` and links to `/setup`, and
SHALL make no request to GitHub.

#### Scenario: No version of the secret yet
- **WHEN** Secret Manager answers the access to the latest version with 404 `NOT_FOUND` and a browser asks for `GET /signin`
- **THEN** the page says the sign-in App isn't set up, names `Setup · Import an App key` and links to `/setup`
- **AND** no request reached any GitHub fake

#### Scenario: A secret that isn't the App's
- **WHEN** the latest version holds something that is not JSON with a `client_id` and a `client_secret`
- **THEN** the page says the sign-in secret can't be read, shows nothing of its value, and no request reached GitHub
