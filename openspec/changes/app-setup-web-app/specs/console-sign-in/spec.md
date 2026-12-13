## Purpose

The console service's GitHub sign-in exchange: it swaps the code GitHub gives after the approver
authorizes `t49-tackler-console` for that user's token, because GitHub's token endpoint takes no
browser calls and needs the App's client secret. It does nothing else.

Conventions used in the scenarios below. "The exchange" is the service's handler run in-process with
a fake GitHub (its sign-in and API endpoints), the console's origin
`https://console-123456789012.europe-north1.run.app`, the console App's client ID, a client secret
read from a stand-in Secret Manager, and the approver's GitHub user ID `97741965`. "A valid
request" is a `POST` from that origin with a code GitHub accepts and the code verifier the console
made.

## ADDED Requirements

### Requirement: A code from the console becomes the approver's user token
The exchange SHALL take a valid request, have GitHub swap the code (with the client ID, the client
secret and the code verifier) for a user token, check that the token is the approver's, and answer
with that token and its expiry only.

#### Scenario: The approver signs in
- **WHEN** the exchange gets a valid request and GitHub gives a user token for user `97741965`
- **THEN** it answers 200 with the token and its expiry
- **AND** the answer holds no refresh token and no client secret

### Requirement: Only the approver gets a token
When the token GitHub gives belongs to anyone but the approver, the exchange SHALL revoke it with
GitHub and refuse, answering no token.

#### Scenario: Someone else signs in
- **WHEN** the exchange gets a valid request and GitHub gives a user token for user `12345`
- **THEN** it asks GitHub to revoke that token and answers 403 saying only the approver may sign in, with no token

### Requirement: Only the console's origin is served
The exchange SHALL refuse, without calling GitHub, a request from any other origin, with no
origin, with another method than `POST`, or to any other path, and SHALL allow no other origin to
read its answers.

#### Scenario: Another origin is refused
- **WHEN** the exchange gets a `POST` with a code from origin `https://tunnel49.github.io`, and again with no `Origin`, and again a `GET` from the console's origin
- **THEN** each time it answers 403 or 405 with no token, names no allowed origin in a `Access-Control-Allow-Origin` header for the other origin, and makes no request to GitHub

### Requirement: GitHub's refusal reaches the console
When GitHub refuses the code or can't be reached, the exchange SHALL answer an error that holds
GitHub's own error and description, or why GitHub couldn't be reached, and no token or secret.

#### Scenario: A used code
- **WHEN** the exchange gets a request whose code GitHub refuses with `bad_verification_code` and a description
- **THEN** it answers 502 with a message holding `bad_verification_code` and GitHub's description

### Requirement: The exchange keeps and shows no secret
The exchange SHALL read the client secret from Secret Manager, keep no token, code or secret
anywhere but in memory for the one request, and write none of them to its log or any answer
other than the token to the approver.

#### Scenario: Nothing secret is logged
- **WHEN** the exchange handles a valid request, a refused code and someone else's sign-in
- **THEN** its log holds none of the codes, code verifiers, tokens or the client secret, and no file was written
