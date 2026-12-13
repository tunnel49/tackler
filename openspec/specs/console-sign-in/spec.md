# console-sign-in Specification

## Purpose

The console: Tackler's own web page on Cloud Run, where the approver signs in with GitHub through
a read-only sign-in App, with the token kept on the server only, and sees the organization's
installed Apps; and where the sign-in App itself is created from its manifest.

## Requirements

### Requirement: Signed out, the page offers sign-in with GitHub
The console SHALL answer `/` without a session with a page whose only action is "Sign in with
GitHub", a form posted to the console itself.

#### Scenario: The signed-out page
- **WHEN** a browser without a session opens `/`
- **THEN** the answer is 200 with a page that holds "Sign in with GitHub" in a form that posts to `/signin`, and no script

### Requirement: Sign-in starts GitHub's web flow with state and PKCE
A sign-in SHALL send the browser to GitHub's authorize page with the sign-in App's client ID, the
exact callback address `<console URL>/callback`, a fresh random `state` and a PKCE S256 code
challenge, keeping the state and the verifier on the server, tied to a short-lived cookie.

#### Scenario: Sign-in sends the browser to GitHub
- **WHEN** a browser posts to `/signin`
- **THEN** the answer redirects to GitHub's `/login/oauth/authorize` with `client_id` the sign-in App's, `redirect_uri` `<console URL>/callback`, a `state`, a `code_challenge` and `code_challenge_method=S256`
- **AND** it sets an `HttpOnly`, `Secure` cookie that holds neither the state nor the verifier
- **AND** two sign-ins get different states and challenges

#### Scenario: A sign-in is not set up yet
- **WHEN** a browser posts to `/signin` while the client secret has no version in Secret Manager, or the image holds no client ID
- **THEN** the answer is 503 with a page that says sign-in isn't set up yet, with Google's message when Google refused the secret, and the browser is not sent to GitHub

### Requirement: Only the approver gets in
On GitHub's callback the console SHALL check the state against the browser's sign-in, exchange the
code with the client secret and the PKCE verifier, read the user, and let in only the user whose
GitHub ID is `approver_github_id`. Anyone else's token SHALL be revoked at once, with a 403.

#### Scenario: The approver signs in
- **WHEN** the approver completes GitHub's sign-in and GitHub sends the browser back to `/callback` with the code and the state
- **THEN** the console exchanges the code with the client secret and the verifier whose challenge it sent, in the request body, never in the address
- **AND** the browser gets a session cookie that is `HttpOnly`, `Secure`, `SameSite=Strict`, and holds no token, and `/` then shows "Signed in as <login>"

#### Scenario: Someone else is refused and their token revoked
- **WHEN** a GitHub user who is not the approver completes the sign-in
- **THEN** the answer is 403, no session is made, and the user's token is revoked with GitHub

#### Scenario: A callback without the browser's state is refused
- **WHEN** `/callback` is opened with a state the browser's sign-in didn't get, or without the sign-in cookie, or with a state already used
- **THEN** the answer is 400 and GitHub is not asked to exchange the code

#### Scenario: GitHub refuses the code
- **WHEN** GitHub answers the exchange with an error, or answers `/user` with an error
- **THEN** the page shows GitHub's own message, the log holds it, and no session is made

#### Scenario: No refresh token is kept
- **WHEN** GitHub's exchange answer holds a refresh token
- **THEN** it appears nowhere in the console's answers or log, and the session holds only the access token

### Requirement: The token stays on the server, for a bounded time
The user token SHALL be kept only in the console's memory, never sent to the browser. A session
SHALL end 8 hours after sign-in, or after 1 hour without a request, and its token SHALL then be
revoked.

#### Scenario: The token never reaches the browser
- **WHEN** the approver signs in and opens `/`
- **THEN** no answer, header or cookie holds the access token or the code

#### Scenario: An idle session ends
- **WHEN** the approver's session sees no request for more than an hour, and the browser then opens `/`
- **THEN** the page is the signed-out page, and the session's token is revoked

#### Scenario: A session ends after eight hours
- **WHEN** the approver keeps using the session and opens `/` more than 8 hours after signing in
- **THEN** the page is the signed-out page, and the session's token is revoked

### Requirement: Sign-out revokes the token
`/signout` SHALL accept only a POST from the console's own page, revoke the session's token and end
the session.

#### Scenario: Sign-out
- **WHEN** the signed-in approver posts to `/signout` from the console's page
- **THEN** the token is revoked with GitHub, the session cookie is cleared, and `/` shows the signed-out page

#### Scenario: Sign-out from elsewhere is refused
- **WHEN** `/signout` is opened with GET, or posted with another site's `Origin`
- **THEN** it is refused (405 or 403), and the session and its token stay

### Requirement: Signed in, the page shows the organization's installed Apps
Signed in, `/` SHALL show "Signed in as <login>", a sign-out button, and each App installed on the
organization with its name, whether it reaches all or selected repositories, and when it was
installed, read from GitHub with the approver's token, as text.

#### Scenario: The installed Apps are listed
- **WHEN** the approver is signed in and the organization has two Apps installed
- **THEN** `/` shows each App's slug, `all` or `selected`, and its installation date

#### Scenario: GitHub's data is shown as text only
- **WHEN** an App's slug or any field GitHub returns holds HTML such as `<script>`
- **THEN** the page shows it escaped, as text

#### Scenario: GitHub refuses the installations
- **WHEN** GitHub answers the installations request with an error
- **THEN** the signed-in page shows GitHub's own message, and the log holds it

### Requirement: Every answer carries strict headers
Every answer of the console SHALL carry `Content-Security-Policy` with `default-src 'none'`,
`frame-ancestors 'none'`, `base-uri 'none'` and `form-action` limited to the console and GitHub;
`Cross-Origin-Opener-Policy: same-origin`, `Referrer-Policy: no-referrer`,
`X-Content-Type-Options: nosniff` and `Cache-Control: no-store`.

#### Scenario: The headers of each page
- **WHEN** `/`, `/setup`, `/callback` (refused) and an unknown path are opened
- **THEN** every answer carries those headers, and the CSP allows no script

### Requirement: Only the expected methods and small requests are served
The console SHALL answer each path only for its methods (GET for pages, POST for actions), 405
otherwise, 404 for unknown paths, and refuse a request body larger than a few kilobytes.

#### Scenario: Wrong method and oversized body
- **WHEN** `/` is posted to, `/signin` is opened with GET, and `/signin` is posted with a 1 MB body
- **THEN** the first two get 405, and the third is refused without a sign-in being started

### Requirement: The log names each sign-in attempt and holds no secret
The console SHALL log each sign-in attempt with the GitHub user ID and its result, and every
upstream error with its message; codes, tokens and the client secret SHALL never be logged.

#### Scenario: Sign-in attempts are logged
- **WHEN** the approver signs in, and someone else tries
- **THEN** the log names each user ID with "signed in" or "refused"
- **AND** the log holds no code, no token and no client secret

### Requirement: The client secret is read from Secret Manager at runtime
The console SHALL read the sign-in App's client secret from the latest version of its secret in
Secret Manager, with an access token of its own identity from the metadata server, only when it
needs it; when Google refuses, the page and the log SHALL hold Google's message.

#### Scenario: The secret is read with the service's identity
- **WHEN** the approver signs in
- **THEN** the console asked the metadata server for a token and read the secret's latest version with it

#### Scenario: Google refuses the secret
- **WHEN** Secret Manager answers 403 with a message
- **THEN** the page holds Google's message, and the log holds it

### Requirement: The sign-in App is created from the console
`/setup` SHALL offer the sign-in App's manifest, posted to GitHub's "create an App from a manifest"
page for the organization, with a fresh state tied to the browser and `<console URL>/setup` as
the redirect; when GitHub sends the browser back with the code and the right state, it SHALL show
the code and a link to Setup · Import an App key.

#### Scenario: The setup page posts the manifest
- **WHEN** a browser opens `/setup`
- **THEN** the page holds a form that posts to `https://github.com/organizations/<org>/settings/apps/new` with a state, and a field `manifest` holding the sign-in App's manifest with `redirect_url` `<console URL>/setup`

#### Scenario: The code is shown with the way on
- **WHEN** GitHub sends the browser back to `/setup` with a code and the state the browser got
- **THEN** the page shows the code and links to the workflow `app-import.yaml` of the repository

#### Scenario: A code for another browser is not shown
- **WHEN** `/setup` is opened with a code and a state the browser didn't get
- **THEN** the answer is 400 and the code is not shown
