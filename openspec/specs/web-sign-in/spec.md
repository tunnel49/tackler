# web-sign-in Specification

## Purpose

A small web service where the approver, and no one else, signs in with GitHub and sees which
GitHub Apps are installed on the organization, while no token, code or secret ever leaves the
service's memory.

Conventions used in the scenarios below. "The service" runs with the settings that name the
approver's GitHub user ID `1001`, the organization `tunnel49`, its own address
`https://tackler.example` and the sign-in secret `projects/seed/secrets/signin` (their names
are in design.md). GitHub (its web flow and its API), the metadata server, Secret Manager and Cloud
KMS are fakes that record every request. The service's key ring is
`projects/seed/locations/europe-north1/keyRings/ring`, `APP_KEYS` names `t49-tackler-labels` with
`app-labels`, `APP_IMPORT_URL` is
`https://github.com/tunnel49/tackler/actions/workflows/app-import.yaml`, and the key labelled
`tackler-role=app-labels` has an enabled version unless a scenario says otherwise. The metadata server gives the token `ya29.example`; the
secret's latest version holds `{"client_id":"Iv1.example","client_secret":"cs_example"}`;
GitHub knows the approver as user `1001`, login `owner`. Time comes from a clock the test moves.
"Signed in" means: the browser went through "Signing in" below with the approver, and holds the
session cookie it got. "The log" is the service's standard error.

"Signing in" is: `GET /signin`, follow GitHub's authorize address to the fake, which sends the
browser to `https://tackler.example/callback?code=c0de&state=<the state it got>` with the
pre-sign-in cookie, and GitHub answers the code's exchange with the token `ghu_example`.

## Requirements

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
a PKCE S256 `code_challenge`, and SHALL set a pre-sign-in cookie for 10 minutes that holds the
state, verifier and start time sealed (encrypted and authenticated with a key made at start).

#### Scenario: The redirect to GitHub
- **WHEN** a browser asks for `GET /signin`
- **THEN** the answer is a redirect to `https://github.com/login/oauth/authorize` (the fake's address in tests) with `client_id=Iv1.example`, `redirect_uri=https://tackler.example/callback`, a `state`, a `code_challenge` and `code_challenge_method=S256`
- **AND** it sets a cookie whose name starts with `__Host-`, with `HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/` and `Max-Age=600`

#### Scenario: Every sign-in has its own state and challenge
- **WHEN** two browsers ask for `GET /signin`
- **THEN** their `state`, `code_challenge` and pre-sign-in cookie values all differ, and each `state` holds at least 128 random bits

#### Scenario: The pre-sign-in cookie holds nothing readable
- **WHEN** a browser asks for `GET /signin`
- **THEN** the pre-sign-in cookie's value, as it is and decoded from base64url, holds neither the `state` nor the `code_verifier` that the callback later sends to GitHub

### Requirement: A callback without its valid state is refused
`GET /callback` SHALL be refused with 400, exchanging no code, when the `state` is missing,
differs from the one sealed in the browser's pre-sign-in cookie, was already used, or is older
than 10 minutes, or when the pre-sign-in cookie is missing, altered, or was made before the
service last started (a restart cancels sign-ins under way). The page SHALL offer to sign in
again. A state SHALL be used once: the service remembers each state a callback used until that
state would have expired anyway.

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

#### Scenario: An altered pre-sign-in cookie is refused
- **WHEN** after `GET /signin` the callback comes with its own `state` and the pre-sign-in cookie with one character changed
- **THEN** the answer is 400 and no code is exchanged

#### Scenario: A restart cancels sign-ins under way
- **WHEN** a browser asks for `GET /signin`, the service is started again with the same settings, and the browser's callback comes to the new service with its `state` and pre-sign-in cookie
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
When GitHub can't say who signed in, or the session's ID can't be made, the token SHALL be
revoked too, and no session given.

#### Scenario: Someone else is refused and their token revoked
- **WHEN** GitHub knows the user who signs in as user `2002`, login `mallory`
- **THEN** the answer is 403, sets no session cookie and says that only the approver may sign in
- **AND** GitHub received `DELETE /applications/Iv1.example/token` holding `ghu_example`, authenticated as `Iv1.example` with `cs_example`, before the answer
- **AND** no other request was made with `ghu_example` after `GET /user`

#### Scenario: A failed user lookup revokes the token
- **WHEN** a browser signs in, the code's exchange succeeds, and GitHub answers `GET /user` with 503 and the message `Service Unavailable`
- **THEN** GitHub received `DELETE /applications/Iv1.example/token` holding `ghu_example`, and the callback's answer sets no session cookie
- **AND** the log holds `503` and `Service Unavailable`, and the page holds neither (spec `upstream-errors`)

#### Scenario: A session ID that can't be made revokes the token
- **WHEN** the approver signs in and the random source fails once GitHub has said who signed in
- **THEN** the callback's answer sets no session cookie and GitHub received `DELETE /applications/Iv1.example/token` holding `ghu_example`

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

### Requirement: Each sign-in is logged, and no secret is
The service SHALL write one log line for each callback that names the GitHub user ID (when
known) and the result: signed in, refused as not the approver, refused state, or failed. No
code, state, verifier, token, client secret or session ID SHALL ever reach a page or the log.
Text from GitHub or Google SHALL reach a log line quoted, with its line breaks and other control
characters escaped, so that it can't start a log line of its own.

#### Scenario: Sign-ins are logged with the user and the result
- **WHEN** the approver signs in, `mallory` (user `2002`) is refused, and a callback with a wrong state is refused
- **THEN** the log holds one line naming `1001` and that they signed in, one naming `2002` and that they were refused, and one saying a state was refused

#### Scenario: A failed sign-in is logged
- **WHEN** one callback fails because the sign-in secret can't be read by then, one because GitHub refuses the code, and one because GitHub answers `GET /user` with 503
- **THEN** for each, the log holds one line saying the sign-in failed that also holds the upstream reason

#### Scenario: No secret in any page or log line
- **WHEN** the approver signs in, browses, signs out, someone else is refused and GitHub fails an exchange
- **THEN** none of `c0de`, any `state`, any `code_verifier`, `ghu_example`, `ghr_example`, `cs_example`, `ya29.example` or any session cookie value appears in any page or in the log

#### Scenario: Upstream text can't forge a log line
- **WHEN** a browser signs in and GitHub answers `GET /user` with 503 and the message `Service Unavailable` followed by a line break and `sign-in: user 1001 signed in`
- **THEN** no log line starts with `sign-in: user 1001 signed in`, and the log holds `Service Unavailable`

### Requirement: The service needs its settings to start
The service SHALL start only when the approver's GitHub user ID, the organization, its own
address, the sign-in secret's name, the sign-in App's manifest, the other Apps' manifests, the
key ring (`KEYRING`), the App keys' labels (`APP_KEYS`) and the import page (`APP_IMPORT_URL`)
are all set; otherwise it SHALL stop before listening, with one log line that names each missing
setting.

#### Scenario: A setting is missing
- **WHEN** the service is started without the organization, without the approver's ID, without the sign-in App's manifest, without `APP_MANIFESTS`, without `KEYRING`, without `APP_KEYS` or without `APP_IMPORT_URL`
- **THEN** it returns an error before it listens, and the log names the missing setting
- **AND** no request reached any fake

### Requirement: A callback while stopping gives no session
Once the service is told to stop, a callback SHALL give no session: a token it got is revoked at
once and the page says to sign in again.

#### Scenario: A sign-in finishing while the service stops gets no session
- **WHEN** the approver signs in and the service is told to stop while GitHub answers `GET /user`
- **THEN** the callback's answer sets no session cookie and says to sign in again
- **AND** GitHub received `DELETE /applications/Iv1.example/token` holding `ghu_example` before the answer

### Requirement: The reading of installed Apps is bounded
The signed-in page SHALL read at most 5 pages (of 100 Apps) of installed Apps; with more, it
says the list couldn't be read completely. The reading SHALL stop when the browser that asked
has gone.

#### Scenario: At most five pages are read
- **WHEN** a signed-in browser asks for `GET /` and the organization has 600 installed Apps, answered 100 to a page
- **THEN** GitHub's API received 5 requests for the installations
- **AND** the page says the list of installed Apps couldn't be read completely

#### Scenario: A browser that leaves stops the reading
- **WHEN** a signed-in browser asks for `GET /`, GitHub doesn't answer the installations, and the browser gives up waiting
- **THEN** the log says the installed Apps couldn't be read because the request was canceled, well before the time for a call is up

### Requirement: Sign-ins under way keep nothing on the server
Before its callback, a sign-in SHALL leave nothing in the service's memory: any number of
sign-ins started and never finished SHALL neither take memory nor keep the approver from
signing in. No `GET /signin` SHALL be refused for the number of sign-ins under way.

#### Scenario: Many sign-ins started don't block the approver's
- **WHEN** 1000 browsers ask for `GET /signin` and none comes back
- **THEN** the approver still signs in and gets a session

#### Scenario: Sign-ins never finished take no memory
- **WHEN** 20000 browsers ask for `GET /signin` and none comes back
- **THEN** the service holds less than 1 MiB more memory than before them

### Requirement: A failed revocation is tried again
A revocation that fails (the secret can't be read, GitHub fails or doesn't answer) SHALL be
tried again, with the client ID the token was got under, at each sweep and when the service is
told to stop, until 8 hours after the token was got, when GitHub has expired it; the log says
when the service gives up.

#### Scenario: A failed revocation is tried again at the next sweep
- **WHEN** a signed-in browser signs out while Secret Manager refuses the sign-in secret, Secret Manager then gives it again, and the sweep runs
- **THEN** GitHub received `DELETE /applications/Iv1.example/token` holding `ghu_example`

#### Scenario: A failed revocation is tried again at stop
- **WHEN** a signed-in browser signs out while GitHub answers the revocation with 500, GitHub then answers it again, and the service is told to stop
- **THEN** GitHub received a second `DELETE /applications/Iv1.example/token` holding `ghu_example` before the service returned

#### Scenario: Retries end with the token's life
- **WHEN** a signed-in browser signs out while Secret Manager refuses the sign-in secret, the clock moves to 8 hours and one second after sign-in, Secret Manager gives the secret again and the sweep runs
- **THEN** GitHub received no revocation, and the log says the token wasn't revoked and has expired

### Requirement: A sign-out whose revocation failed says so
A sign-out whose revocation failed SHALL say so on its page, with a reference that the log line
also holds, instead of the plain sign-out; the session ends anyway.

#### Scenario: A sign-out whose revocation failed says so
- **WHEN** a signed-in browser signs out while Secret Manager refuses the sign-in secret
- **THEN** the answer says the token couldn't be revoked yet and will be tried again, with a reference the log also holds
- **AND** it clears the session cookie, and the old cookie value now gets the sign-in offer

### Requirement: Sign-out only from the service's own pages
`POST /signout` SHALL be refused with 403, ending no session, when its `Sec-Fetch-Site` header
is present and not `same-origin`, or its `Origin` header is present and is not the service's own
address.

#### Scenario: A sign-out from another site is refused
- **WHEN** a signed-in browser sends `POST /signout` with `Sec-Fetch-Site: cross-site`, or with `Sec-Fetch-Site: same-site`
- **THEN** the answer is 403, no revocation reached GitHub and the session still works

#### Scenario: A sign-out from another origin is refused
- **WHEN** a signed-in browser sends `POST /signout` with `Origin: https://elsewhere.example`
- **THEN** the answer is 403, no revocation reached GitHub and the session still works

#### Scenario: A sign-out from the service's own page
- **WHEN** a signed-in browser sends `POST /signout` with `Sec-Fetch-Site: same-origin` and `Origin: https://tackler.example`
- **THEN** the session ends as in "Signing out"

### Requirement: Outgoing calls follow no redirect and read at most 1 MiB
A call of the service to GitHub, the metadata server or Secret Manager SHALL never follow a
redirect: a redirect answer is a failed call, with its status as the reason, and nothing is
sent to the address it names. At most 1 MiB of any answer SHALL be read.

#### Scenario: A redirect is not followed
- **WHEN** a browser signs in and GitHub's token address answers 307 with a `Location` on another address
- **THEN** no request reaches that address, no session cookie is set, and the log holds `307`

#### Scenario: A long answer is cut
- **WHEN** Secret Manager, the metadata server or GitHub's token address answers an error with a body of 8 MiB
- **THEN** the service answers, and its log grows by less than 2 MiB

### Requirement: The server limits its connections
The service's HTTP server SHALL give up reading a request's headers after 10 seconds and a whole
request after 15 seconds, SHALL give up writing an answer after 60 seconds (longer than the
longest request: five calls of 10 seconds, at the callback), SHALL close an idle connection
after 120 seconds, and SHALL refuse request headers over 16 KiB.

#### Scenario: The server's limits
- **WHEN** the service's HTTP server is made for an address
- **THEN** it listens on that address, serves the service, and has those five limits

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

### Requirement: The other Apps' manifests are a list of named Apps
The service SHALL start only when `APP_MANIFESTS` holds a JSON array of objects, each with a
`name` that is letters, digits and hyphens, and no two with the same name or the sign-in App's
name; otherwise it SHALL stop before listening, with one log line that names `APP_MANIFESTS`
and says what is wrong with it.

#### Scenario: Manifests that aren't a list of named Apps
- **WHEN** the service is started with `APP_MANIFESTS` set to `{"name":"t49-tackler-labels"}` (not an array), `[{"url":"x"}]` (no name), `[{"name":"a b"}]`, two manifests named `t49-tackler-labels`, or one named `t49-tackler-signin`
- **THEN** it returns an error before it listens, and the log names `APP_MANIFESTS`
- **AND** no request reached any fake

### Requirement: GitHub's return names the App its setup was for
GitHub's return to `/setup` with its valid state SHALL show the string `<App name>:<code>` and the
install link of the App the setup was started for, sealed in the setup cookie, whatever else the
return's address holds.

#### Scenario: The return names the App
- **WHEN** a browser asks for `GET /setup?app=t49-tackler-labels` and comes back with `GET /setup?code=c0de-setup&state=<its form's state>` and its setup cookie
- **THEN** the page holds `t49-tackler-labels:c0de-setup` and links to `https://github.com/apps/t49-tackler-labels/installations/new`

#### Scenario: The return's address can't change the App
- **WHEN** a browser asks for `GET /setup?app=t49-tackler-labels` and comes back with `GET /setup?code=c0de-setup&state=<its form's state>&app=t49-tackler-signin` and its setup cookie
- **THEN** the page holds `t49-tackler-labels:c0de-setup` and not `t49-tackler-signin:c0de-setup`

### Requirement: The signed-in page shows a row for each of Tackler's Apps
Signed in, when the installed Apps were read completely, `GET /` SHALL show a row for the
sign-in App and for each App of `APP_MANIFESTS`, in that order, with one cell per check in the
columns Created, Key imported, Installed and Permissions, then its next
step and the modules it blocks. Otherwise no such row SHALL be shown.

#### Scenario: No rows when the installed Apps couldn't be read
- **WHEN** GitHub fails the list of installed Apps
- **THEN** the page shows no row for `t49-tackler-labels`

### Requirement: An App that isn't installed links to its setup and install pages
Whether an App that isn't installed is created SHALL be asked of GitHub with the signed-in
user's token (`GET /apps/<name>`), the same for every App; an installed App is created without
asking. Known: Created `✓`, and the row links to its install page only (unless an earlier
check's step comes first). Unknown (404): Created `✗`, and the row links to its setup page
(`/setup?app=<name>`, the same for every App) only.

#### Scenario: An App that isn't installed
- **WHEN** a signed-in browser asks for `GET /` and the organization has only `t49-tackler-signin` installed, and GitHub knows `t49-tackler-labels`, its key imported
- **THEN** the row of `t49-tackler-labels` has `✓` under Created and Key imported, `✗` under Installed, `–` under Permissions, and links to `https://github.com/apps/t49-tackler-labels/installations/new`, and not to `/setup?app=t49-tackler-labels`

#### Scenario: An App that isn't created
- **WHEN** a signed-in browser asks for `GET /` and the organization has only `t49-tackler-signin` installed, and GitHub answers 404 for `t49-tackler-labels`
- **THEN** the row of `t49-tackler-labels` has `✗` under Created and Installed, `–` under Key imported and Permissions, and links to `/setup?app=t49-tackler-labels`, and not to its install page

#### Scenario: The sign-in App's row
- **WHEN** a signed-in browser asks for `GET /` and the organization has only `t49-tackler-labels` installed, on all repositories, with the labels manifest's permissions, and GitHub knows `t49-tackler-signin`
- **THEN** the row of `t49-tackler-signin` has `✓` under Created, `n/a` under Key imported, `✗` under Installed, and links to `https://github.com/apps/t49-tackler-signin/installations/new` only, and the row of `t49-tackler-labels` has `✓` under every check

### Requirement: An App on too few repositories links to its installation
An installed App SHALL have `✓` under Installed when it is installed on the repositories it
needs: all of them for an App of `APP_MANIFESTS`, any for the sign-in App. An App of
`APP_MANIFESTS` installed on selected repositories only SHALL have `⚠` under Installed, its row
then linking to its installation's settings,
`https://github.com/organizations/<org>/settings/installations/<id>`.

#### Scenario: An App on selected repositories only
- **WHEN** `t49-tackler-labels` is installed (installation 7) on selected repositories, with its manifest's permissions
- **THEN** its row has `⚠` under Installed, `✓` under Permissions, and links to `https://github.com/organizations/tunnel49/settings/installations/7`

#### Scenario: The sign-in App on selected repositories
- **WHEN** `t49-tackler-signin` is installed on selected repositories with its manifest's permissions
- **THEN** its row has `✓` under Installed

### Requirement: An App behind its manifest links to its installation
An installed App SHALL have `✓` under Permissions when its permissions are its manifest's
`default_permissions`, `metadata: read` aside, and `✗` otherwise, its row then linking to its
installation's settings.

#### Scenario: An App behind its manifest's permissions
- **WHEN** `t49-tackler-labels` is installed (installation 7) on all repositories with `issues: read` and `metadata: read`, and its manifest asks `issues: write`
- **THEN** its row has `✗` under Permissions, `✓` under Installed, and links to `https://github.com/organizations/tunnel49/settings/installations/7`

### Requirement: A ready App needs nothing
A ready row SHALL hold no link.

#### Scenario: A ready App
- **WHEN** `t49-tackler-labels` is installed on all repositories with `issues: write` and `metadata: read`, its manifest asking `issues: write` only, its key imported
- **THEN** its row has `✓` under every check and holds no link

### Requirement: GitHub's failed answer about an App is shown in its row
When GitHub answers the question about an App with anything but the App or 404, its Created
cell SHALL hold `?` and GitHub's message, Key imported `–`, and the row SHALL link to both the
App's setup page and its install page.

#### Scenario: GitHub can't tell
- **WHEN** a signed-in browser asks for `GET /`, the organization has only `t49-tackler-signin` installed, and GitHub answers 500 with the message `example-failure` for `t49-tackler-labels`
- **THEN** the row of `t49-tackler-labels` has `?` and `example-failure` under Created, and links to `/setup?app=t49-tackler-labels` and to its install page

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

### Requirement: The service starts only with a key label for every App
The service SHALL start only when `APP_KEYS` is a JSON object whose names are exactly the Apps of
`APP_MANIFESTS`, each with a label value that isn't empty; otherwise it SHALL stop before
listening, with one log line that names `APP_KEYS`.

#### Scenario: APP_KEYS doesn't name every App
- **WHEN** the service is started with `APP_KEYS` set to `["app-labels"]` (not an object), `{}`, `{"t49-tackler-labels":""}`, or `{"t49-tackler-labels":"app-labels","t49-tackler-repos":"app-repos"}`
- **THEN** it returns an error before it listens, and the log names `APP_KEYS`
- **AND** no request reached any fake

### Requirement: An App whose key isn't imported links to the import
Signed in, an App of `APP_MANIFESTS` that is created SHALL have `✗` under Key imported when
Cloud KMS lists no enabled version of the one key on `KEYRING` labelled `tackler-role=<its
APP_KEYS value>`, and `✓` when it lists one; with `✗` the row SHALL link to `APP_IMPORT_URL` and
to the App's settings, `https://github.com/organizations/<org>/settings/apps/<name>/advanced`,
and to nothing else. The service SHALL ask Cloud KMS as its own Google identity, with reads only.

#### Scenario: An installed App whose key isn't imported
- **WHEN** a signed-in browser asks for `GET /`, `t49-tackler-labels` is installed on all repositories with its manifest's permissions, and its key `projects/seed/locations/europe-north1/keyRings/ring/cryptoKeys/labels` has only a disabled version
- **THEN** the row of `t49-tackler-labels` has `✗` under Key imported and `✓` under Installed, links to `https://github.com/tunnel49/tackler/actions/workflows/app-import.yaml` and to `https://github.com/organizations/tunnel49/settings/apps/t49-tackler-labels/advanced`, and to no installation

#### Scenario: An App not installed whose key isn't imported
- **WHEN** a signed-in browser asks for `GET /`, GitHub knows `t49-tackler-labels` but it isn't installed, and its key has no version
- **THEN** the row of `t49-tackler-labels` has `✗` under Key imported and Installed, and doesn't link to its install page

#### Scenario: The key is read as the service's own identity
- **WHEN** a signed-in browser asks for `GET /` and `t49-tackler-labels` is installed
- **THEN** every request Cloud KMS got is a `GET` with the token `ya29.example`, and one of them lists the keys of `projects/seed/locations/europe-north1/keyRings/ring` labelled `tackler-role=app-labels`

#### Scenario: The sign-in App's key isn't asked
- **WHEN** a signed-in browser asks for `GET /` and `t49-tackler-signin` and `t49-tackler-labels` are installed
- **THEN** no request Cloud KMS got names `app-signin` or `t49-tackler-signin`

### Requirement: Cloud KMS's failed answer about an App's key is shown in its row
When Cloud KMS, or the metadata server for its token, fails the question about an App's key, or
more or fewer than one key carries its label, its Key imported cell SHALL hold `?` and the
answer's message (or the number of keys), and the row SHALL link to `APP_IMPORT_URL`.

#### Scenario: Cloud KMS can't tell
- **WHEN** a signed-in browser asks for `GET /`, `t49-tackler-labels` is installed, and Cloud KMS answers 403 with the status `PERMISSION_DENIED` and the message `example-denied`
- **THEN** the row of `t49-tackler-labels` has `?` and `example-denied` under Key imported, and links to `https://github.com/tunnel49/tackler/actions/workflows/app-import.yaml`

### Requirement: A row that isn't ready names the modules it blocks
Signed in, the row of an App of `APP_MANIFESTS` that isn't ready SHALL name the stage 2 modules
Plan leaves out for it: for the App whose `APP_KEYS` label is `app-readonly`, every module with a
credential (`labels`, `planning`, `repos`); for `app-<module>`, that module. A ready App's row and
the sign-in App's row SHALL name none.

#### Scenario: A module App that isn't ready blocks its module
- **WHEN** a signed-in browser asks for `GET /` and GitHub answers 404 for `t49-tackler-labels`
- **THEN** the row of `t49-tackler-labels` names the module `labels` as blocked, and no other module

#### Scenario: The read-only App blocks every module
- **WHEN** a signed-in browser asks for `GET /`, `APP_MANIFESTS` also holding `{"name":"t49-tackler-plan"}` and `APP_KEYS` naming it with `app-readonly`, and GitHub answers 404 for `t49-tackler-plan`
- **THEN** the row of `t49-tackler-plan` names the modules `labels`, `planning` and `repos` as blocked

#### Scenario: A ready App blocks nothing
- **WHEN** a signed-in browser asks for `GET /` and `t49-tackler-labels` is installed on all repositories with its manifest's permissions, its key imported
- **THEN** the row of `t49-tackler-labels` has `✓` under every check and names no module as blocked

### Requirement: Each check's cell holds a mark
Each check's cell SHALL hold `✓` when the check passed, `✗` when it failed, `⚠` when it passed with a warning (the App works but needs attention), `n/a` when the
check doesn't apply to the App, `–` when it wasn't checked because it needs an App that is
created, or installed, or `?` followed by the upstream message when the answer couldn't be had.
Under the table a legend SHALL say what each mark means. A row is ready when no cell
holds `✗` or `?`; `⚠` doesn't stop it being ready.

#### Scenario: Checks that can't be made
- **WHEN** a signed-in browser asks for `GET /` and GitHub answers 404 for `t49-tackler-labels`
- **THEN** the row of `t49-tackler-labels` has `✗` under Created and Installed, and `–` under Key imported and Permissions

#### Scenario: The legend
- **WHEN** a signed-in browser asks for `GET /`
- **THEN** the page says, below the table of Tackler's Apps, what `✓`, `✗`, `⚠`, `–`, `n/a` and `?` mean

### Requirement: The service serves its own stylesheet
`GET /style.css` SHALL answer 200 with `Content-Type: text/css; charset=utf-8` and the security
headers of every answer, asking no fake, and every HTML page of the service SHALL link it as its
stylesheet and load nothing from another origin.

#### Scenario: The stylesheet
- **WHEN** a browser asks for `GET /style.css`
- **THEN** the answer is 200 with `Content-Type: text/css; charset=utf-8` and the five headers of "Every answer carries the security headers", and no request reached any fake

#### Scenario: Every page links the stylesheet
- **WHEN** a browser asks for `GET /` without a session, `GET /signin` with no version of the sign-in secret, `GET /setup?app=t49-tackler-signin`, comes back from that setup with its code, and asks for `GET /` signed in
- **THEN** each page holds `<link rel="stylesheet" href="/style.css">` and no `src=` or `href=` attribute naming `http` on a `link`, `img` or `script` element

### Requirement: The Create page summarizes the manifest
The Create page SHALL show the App's name, its description, each of its `default_permissions` as
`<permission>: <level>` and its callback addresses as text, and the full manifest only inside a
folded `<details>` element.

#### Scenario: The Create page's summary
- **WHEN** a browser asks for `GET /setup?app=t49-tackler-labels`
- **THEN** the page shows `t49-tackler-labels` and `issues: write` outside the `<details>` element, and the manifest's JSON inside it
