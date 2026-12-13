# web-sign-in Specification

## Purpose

A small web service where the approver, and no one else, signs in with GitHub and sees which
GitHub Apps are installed on the organization, while no token, code or secret ever leaves the
service's memory.

Conventions used in the scenarios below. "The service" runs with the settings that name the
approver's GitHub user ID `1001`, the organization `tunnel49`, its own address
`https://tackler.example` and the sign-in secret `projects/seed/secrets/signin` (their names
are in design.md). GitHub (its web flow and its API), the metadata server and Secret Manager are
fakes that record every request. The metadata server gives the token `ya29.example`; the
secret's latest version holds `{"client_id":"Iv1.example","client_secret":"cs_example"}`;
GitHub knows the approver as user `1001`, login `owner`. Time comes from a clock the test moves.
"Signed in" means: the browser went through "Signing in" below with the approver, and holds the
session cookie it got. "The log" is the service's standard error.

"Signing in" is: `GET /signin`, follow GitHub's authorize address to the fake, which sends the
browser to `https://tackler.example/callback?code=c0de&state=<the state it got>` with the
pre-sign-in cookie, and GitHub answers the code's exchange with the token `ghu_example`.

## ADDED Requirements

### Requirement: Every answer carries the security headers
Every answer of the service, whatever its path, method or status, SHALL carry
`Content-Security-Policy: default-src 'none'; style-src 'self'; img-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'`,
`Cross-Origin-Opener-Policy: same-origin`, `Referrer-Policy: no-referrer`,
`X-Content-Type-Options: nosniff` and `Cache-Control: no-store`. No page SHALL hold a script.

#### Scenario: The home page carries the headers
- **WHEN** a browser without a session asks for `GET /`
- **THEN** the answer carries each of the five headers with exactly the values above

#### Scenario: Every other answer carries the headers
- **WHEN** the service answers a redirect to GitHub, a refused callback, a 403, a 404 for an unknown path, a 405 for a wrong method and a page that shows an upstream error
- **THEN** each answer carries each of the five headers with exactly the values above

#### Scenario: No page holds a script
- **WHEN** each page of the service is fetched, signed in and not
- **THEN** no page holds a `<script` element or an `on…=` event attribute

### Requirement: No session offers the sign-in
Without a valid session, `GET /` SHALL answer 200 with a page that offers "Sign in with GitHub"
as a link to `/signin`, and SHALL make no request to GitHub, the metadata server or Secret
Manager.

#### Scenario: A new visitor is offered the sign-in
- **WHEN** a browser without a session cookie asks for `GET /`
- **THEN** the answer is 200 and the page holds a link to `/signin` with the text `Sign in with GitHub`
- **AND** no request reached any fake

#### Scenario: An unknown session cookie is ignored
- **WHEN** a browser sends a session cookie the service never gave
- **THEN** the answer is the same page that offers the sign-in

### Requirement: Signing in starts GitHub's web flow with state and PKCE
`GET /signin` SHALL answer with a redirect to GitHub's authorize address for the sign-in App,
holding its client ID, the exact `redirect_uri` `<address>/callback`, a new random `state` and
a PKCE S256 `code_challenge`, and SHALL set a pre-sign-in cookie that binds the browser to that
state for 10 minutes.

#### Scenario: The redirect to GitHub
- **WHEN** a browser asks for `GET /signin`
- **THEN** the answer is a redirect to `https://github.com/login/oauth/authorize` (the fake's address in tests) with `client_id=Iv1.example`, `redirect_uri=https://tackler.example/callback`, a `state`, a `code_challenge` and `code_challenge_method=S256`
- **AND** it sets a cookie whose name starts with `__Host-`, with `HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/` and `Max-Age=600`

#### Scenario: Every sign-in has its own state and challenge
- **WHEN** two browsers ask for `GET /signin`
- **THEN** their `state`, `code_challenge` and pre-sign-in cookie values all differ, and each `state` and cookie value holds at least 128 random bits

### Requirement: Sign-ins under way are bounded
At most 100 sign-ins SHALL be under way (started by `GET /signin` and not yet called back) at
once. A `GET /signin` beyond that SHALL be refused with 429 and a page that says to try again
later, making no request to the metadata server, Secret Manager or GitHub. The sweep that runs
each minute SHALL forget a sign-in started more than 10 minutes ago.

#### Scenario: Too many sign-ins under way are refused
- **WHEN** 100 browsers ask for `GET /signin` and none comes back, and one more asks
- **THEN** that answer is 429 with a page that says too many sign-ins are under way and to try again later
- **AND** no request reached any fake for it

#### Scenario: A sign-in never finished is forgotten
- **WHEN** 100 sign-ins are under way, the clock moves 10 minutes and one second, the sweep runs, and one more browser asks for `GET /signin`
- **THEN** the answer is the redirect to GitHub

### Requirement: A callback without its valid state is refused
`GET /callback` SHALL be refused with 400, exchanging no code, when the `state` is missing,
differs from the one bound to the browser's pre-sign-in cookie, was already used, or is older
than 10 minutes, or when the pre-sign-in cookie is missing. The page SHALL offer to sign in
again.

#### Scenario: A missing or wrong state is refused
- **WHEN** after `GET /signin` the callback comes without `state`, with another `state`, or without the pre-sign-in cookie
- **THEN** the answer is 400 with a page that holds a link to `/signin`
- **AND** no request reached GitHub's token address

#### Scenario: A state from another browser is refused
- **WHEN** two browsers ask for `GET /signin` and the first one's callback carries the second one's `state`
- **THEN** the answer is 400 and no code is exchanged

#### Scenario: A reused state is refused
- **WHEN** a callback that was accepted once comes again with the same `state` and cookie
- **THEN** the second answer is 400 and GitHub's token address received exactly one request

#### Scenario: An expired state is refused
- **WHEN** the clock moves 10 minutes and one second between `GET /signin` and its callback
- **THEN** the answer is 400 and no code is exchanged

### Requirement: The code is exchanged once, with the verifier
On a callback with its valid state, the service SHALL exchange the code at GitHub's token
address with the App's client ID and secret, the same `redirect_uri` and the PKCE verifier
whose S256 hash is the challenge it sent, and SHALL then read `GET /user` with the token it
got. A refresh token in GitHub's answer SHALL be dropped.

#### Scenario: What is sent to GitHub to exchange the code
- **WHEN** the approver signs in
- **THEN** GitHub's token address received one `POST` holding `client_id=Iv1.example`, `client_secret=cs_example`, `code=c0de`, `redirect_uri=https://tackler.example/callback` and a `code_verifier` whose base64url SHA-256 is the `code_challenge` of the redirect
- **AND** GitHub's API received `GET /user` with `ghu_example`

#### Scenario: A refresh token is never kept
- **WHEN** the approver signs in and GitHub's answer also holds the refresh token `ghr_example`
- **THEN** `ghr_example` appears in no answer, cookie, log line or later request to any fake

### Requirement: Only the approver gets a session
When the user who signed in is not the approver (by GitHub user ID), the service SHALL revoke
their token at once and answer 403, giving no session. The approver SHALL get a session.
When GitHub can't say who signed in, the token SHALL be revoked too, and no session given.

#### Scenario: Someone else is refused and their token revoked
- **WHEN** GitHub knows the user who signs in as user `2002`, login `mallory`
- **THEN** the answer is 403, sets no session cookie and says that only the approver may sign in
- **AND** GitHub received `DELETE /applications/Iv1.example/token` holding `ghu_example`, authenticated as `Iv1.example` with `cs_example`, before the answer
- **AND** no other request was made with `ghu_example` after `GET /user`

#### Scenario: A failed user lookup revokes the token
- **WHEN** a browser signs in, the code's exchange succeeds, and GitHub answers `GET /user` with 503 and the message `Service Unavailable`
- **THEN** GitHub received `DELETE /applications/Iv1.example/token` holding `ghu_example`, and the callback's answer sets no session cookie
- **AND** the page and the log hold `503` and `Service Unavailable`

#### Scenario: The approver gets a session
- **WHEN** the approver signs in
- **THEN** the callback's answer sets the session cookie and its page leads to `/`
- **AND** the token is not revoked

### Requirement: A session lives in a `__Host-` cookie and in memory only
The approver's token SHALL be kept only in the service's memory under a random session ID. The
browser SHALL get only that ID, in a cookie named with the `__Host-` prefix, `HttpOnly`,
`Secure`, `SameSite=Strict`, `Path=/`. The callback SHALL end with a 200 page that leads to `/`
by a link and a meta refresh, not with a redirect, and SHALL clear the pre-sign-in cookie.

#### Scenario: The session cookie
- **WHEN** the approver signs in
- **THEN** the callback's answer is 200 and sets a cookie whose name starts with `__Host-`, with `HttpOnly`, `Secure`, `SameSite=Strict` and `Path=/`, whose value holds at least 128 random bits and is not `ghu_example`
- **AND** it clears the pre-sign-in cookie
- **AND** its page holds a link to `/` and `<meta http-equiv="refresh" content="0; url=/">`

#### Scenario: Nothing is written to disk
- **WHEN** the service runs in an empty working directory with an empty temporary directory and the approver signs in, browses and signs out
- **THEN** both directories are still empty

### Requirement: A session ends after 8 hours, after an idle hour, on sign-out and at stop
A session SHALL end 8 hours after sign-in, after an hour without a request from it, on a
`POST /signout`, and when the service is told to stop. When it ends, its token SHALL be revoked
at GitHub and its cookie no longer works. Stopping SHALL return within 4 seconds, so that it
fits in Cloud Run's 10 seconds after the 5 given to requests under way; a revocation not done by
then is logged as failed.

#### Scenario: Signing out
- **WHEN** a signed-in browser sends `POST /signout`
- **THEN** GitHub received `DELETE /applications/Iv1.example/token` holding `ghu_example`
- **AND** the answer clears the session cookie and leads to `/`, and the old cookie value now gets the sign-in offer

#### Scenario: Sign-out only by POST
- **WHEN** a signed-in browser sends `GET /signout`
- **THEN** the answer is 405 and the session still works

#### Scenario: An idle hour ends the session
- **WHEN** a signed-in browser makes no request for an hour and one second, and then asks for `GET /`
- **THEN** it gets the sign-in offer and the token was revoked

#### Scenario: A request keeps the session alive
- **WHEN** a signed-in browser asks for `GET /` every 50 minutes for 7 hours
- **THEN** every answer shows it signed in

#### Scenario: Eight hours end the session
- **WHEN** a signed-in browser asks for `GET /` every 50 minutes, and then 8 hours and one second after sign-in
- **THEN** that last answer is the sign-in offer and the token was revoked

#### Scenario: An ended session is revoked without a request
- **WHEN** a signed-in browser makes no request and the clock moves an hour and two minutes
- **THEN** the token was revoked, without any request to the service

#### Scenario: Stopping revokes every session
- **WHEN** two sessions are live and the service is told to stop
- **THEN** both tokens are revoked before the service returns

#### Scenario: Stopping ends within its bound even when GitHub hangs
- **WHEN** a session is live, GitHub never answers its revocation, and the service is told to stop
- **THEN** it returns within 4 seconds (a shorter bound in tests)
- **AND** the log says the token couldn't be revoked, with the reason

### Requirement: The signed-in page lists the organization's installed Apps
Signed in, `GET /` SHALL show `Signed in as <login>` and, read with the approver's token on the
server, every App installed on the organization: its slug, `all` or `selected` repositories, and
its created date. Every value from GitHub SHALL be shown as escaped text. A next page SHALL be
followed only on GitHub's API address, so the token goes nowhere else.

#### Scenario: The installed Apps are shown
- **WHEN** a signed-in browser asks for `GET /` and the organization has the Apps `t49-tackler-labels` (all repositories, created 2026-12-01) and `t49-tackler-signin` (selected, created 2026-12-10)
- **THEN** the page shows `Signed in as owner` and a row for each App with its slug, its repository choice and its date
- **AND** GitHub's API received `GET /orgs/tunnel49/installations` with `ghu_example`

#### Scenario: Every page of installations is shown
- **WHEN** the organization has 120 installed Apps and GitHub answers in pages
- **THEN** the page shows all 120

#### Scenario: Only GitHub's own next page is followed
- **WHEN** a signed-in browser asks for `GET /` and GitHub's answer to the installations has a Link header whose `rel="next"` names an address on another host, or with another scheme, than GitHub's API address
- **THEN** no request reaches that address and `ghu_example` is sent nowhere but GitHub's API
- **AND** the page says the list of installed Apps couldn't be read completely, and the log names the refused address's host

#### Scenario: GitHub's text is escaped
- **WHEN** an installation's slug is `<b>x</b>&"'`
- **THEN** the page holds it escaped (`&lt;b&gt;x&lt;/b&gt;&amp;&#34;&#39;`) and no `<b>` element

#### Scenario: A sign-out button on the signed-in page
- **WHEN** a signed-in browser asks for `GET /`
- **THEN** the page holds a form that posts to `/signout`

### Requirement: The sign-in App's client ID and secret come from Secret Manager at sign-in
Each time the service needs the App's client ID or secret (signing in, the exchange, a
revocation) it SHALL read the latest version of the sign-in secret from Secret Manager, with a
token from the metadata server for its own Google identity, and SHALL keep neither value
afterwards.

#### Scenario: The secret is read as the service's own identity
- **WHEN** a browser asks for `GET /signin`
- **THEN** the metadata server received a token request with the header `Metadata-Flavor: Google`
- **AND** Secret Manager received a request to access the latest version of `projects/seed/secrets/signin` with `ya29.example`

#### Scenario: A new secret version is used at the next sign-in
- **WHEN** a browser has signed in, the secret gets a new version with client ID `Iv1.other`, and a browser asks for `GET /signin`
- **THEN** the redirect holds `client_id=Iv1.other`

### Requirement: A sign-in App that isn't set up stops before GitHub
When the sign-in secret has no version, `GET /signin` SHALL show a page that says the sign-in
App isn't set up and names the workflow `Setup · Import an App key`, and SHALL make no request
to GitHub.

#### Scenario: No version of the secret yet
- **WHEN** Secret Manager answers the access to the latest version with 404 `NOT_FOUND` and a browser asks for `GET /signin`
- **THEN** the page says the sign-in App isn't set up and names `Setup · Import an App key`
- **AND** no request reached any GitHub fake

#### Scenario: A secret that isn't the App's
- **WHEN** the latest version holds something that is not JSON with a `client_id` and a `client_secret`
- **THEN** the page says the sign-in secret can't be read, shows nothing of its value, and no request reached GitHub

### Requirement: Each sign-in is logged, and no secret is
The service SHALL write one log line for each callback that names the GitHub user ID (when
known) and the result: signed in, refused as not the approver, refused state, or failed. No
code, state, verifier, token, client secret or session ID SHALL ever reach a page or the log.

#### Scenario: Sign-ins are logged with the user and the result
- **WHEN** the approver signs in, `mallory` (user `2002`) is refused, and a callback with a wrong state is refused
- **THEN** the log holds one line naming `1001` and that they signed in, one naming `2002` and that they were refused, and one saying a state was refused

#### Scenario: A failed sign-in is logged
- **WHEN** one callback fails because the sign-in secret can't be read by then, one because GitHub refuses the code, and one because GitHub answers `GET /user` with 503
- **THEN** for each, the log holds one line saying the sign-in failed that also holds the upstream reason

#### Scenario: No secret in any page or log line
- **WHEN** the approver signs in, browses, signs out, someone else is refused and GitHub fails an exchange
- **THEN** none of `c0de`, any `state`, any `code_verifier`, `ghu_example`, `ghr_example`, `cs_example`, `ya29.example` or any session cookie value appears in any page or in the log

### Requirement: The service needs its settings to start
The service SHALL start only when the approver's GitHub user ID, the organization, its own
address and the sign-in secret's name are all set; otherwise it SHALL stop before listening,
with one log line that names each missing setting.

#### Scenario: A setting is missing
- **WHEN** the service is started without the organization, or without the approver's ID
- **THEN** it returns an error before it listens, and the log names the missing setting
- **AND** no request reached any fake
