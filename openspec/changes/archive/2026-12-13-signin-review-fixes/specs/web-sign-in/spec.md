## MODIFIED Requirements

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

## ADDED Requirements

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

## REMOVED Requirements

### Requirement: Sign-ins under way are bounded
**Reason**: The cap was itself the way to lock the approver out: 100 anonymous `GET /signin`
filled it for 10 minutes (review finding H1). Sign-ins under way now keep nothing on the server,
so there is nothing to bound.
**Migration**: None. Replaced by "Sign-ins under way keep nothing on the server"; no `GET /signin`
is answered 429 any more.
