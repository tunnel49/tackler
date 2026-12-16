# Tasks

Canon TDD test list, from the scenarios of `web-sign-in` and the added `upstream-errors`
requirement, simplest first. One item at a time; the list changes as the design emerges.

## 1. Test list

- [x] 1.1 Scenario "A setting is missing"
- [x] 1.2 Scenario "A new visitor is offered the sign-in"
- [x] 1.3 Scenario "The home page carries the headers"
- [x] 1.4 Scenario "An unknown session cookie is ignored"
- [x] 1.5 Scenario "The secret is read as the service's own identity"
- [x] 1.6 Scenario "No version of the secret yet"
- [x] 1.7 Scenario "A secret that isn't the App's"
- [x] 1.8 Scenario "Google refuses the secret"
- [x] 1.9 Scenario "The metadata server can't be reached"
- [x] 1.10 Scenario "The redirect to GitHub"
- [x] 1.11 Scenario "Every sign-in has its own state and challenge"
- [x] 1.12 Scenario "A missing or wrong state is refused": no `state`
- [x] 1.13 Scenario "A missing or wrong state is refused": another `state`
- [x] 1.14 Scenario "A missing or wrong state is refused": no pre-sign-in cookie
- [x] 1.15 Scenario "A state from another browser is refused"
- [x] 1.16 Scenario "An expired state is refused"
- [x] 1.17 Scenario "What is sent to GitHub to exchange the code"
- [x] 1.18 Scenario "GitHub refuses the code"
- [x] 1.19 Scenario "A reused state is refused"
- [x] 1.20 Scenario "Someone else is refused and their token revoked"
- [x] 1.21 Scenario "The approver gets a session"
- [x] 1.22 Scenario "The session cookie"
- [x] 1.23 Scenario "The installed Apps are shown"
- [x] 1.24 Scenario "GitHub's text is escaped"
- [x] 1.25 Scenario "Every page of installations is shown"
- [x] 1.26 Scenario "GitHub fails to list the installations"
- [x] 1.27 Scenario "A sign-out button on the signed-in page"
- [x] 1.28 Scenario "Signing out"
- [x] 1.29 Scenario "Sign-out only by POST"
- [x] 1.30 Scenario "A revocation that fails is logged"
- [x] 1.31 Scenario "An idle hour ends the session"
- [x] 1.32 Scenario "A request keeps the session alive"
- [x] 1.33 Scenario "Eight hours end the session"
- [x] 1.34 Scenario "An ended session is revoked without a request"
- [x] 1.35 Scenario "Stopping revokes every session"
- [x] 1.36 Scenario "A new secret version is used at the next sign-in"
- [x] 1.37 Scenario "A refresh token is never kept"
- [x] 1.38 Scenario "Sign-ins are logged with the user and the result"
- [x] 1.39 Scenario "No secret in any page or log line"
- [x] 1.40 Scenario "Every other answer carries the headers"
- [x] 1.41 Scenario "No page holds a script"
- [x] 1.42 Scenario "Nothing is written to disk"
- [x] 1.43 Requirement "The sign-in service shows the upstream reason" (upstream-errors): the metadata server answers an error status instead of a token
- [x] 1.44 Requirement "The sign-in service shows the upstream reason" (upstream-errors): Secret Manager can't be reached
- [x] 1.45 Requirement "The sign-in service shows the upstream reason" (upstream-errors): GitHub answers `GET /user` with an error status (found at 1.17)
- [x] 1.46 Scenario "Someone else is refused and their token revoked" with a revocation GitHub fails: the log holds GitHub's status and message, the answer is still 403 (found at 1.20; may fold into 1.30)
- [x] 1.47 Scenario "A failed user lookup revokes the token"
- [x] 1.48 Scenario "Only GitHub's own next page is followed"
- [x] 1.49 Scenario "A failed sign-in is logged" (requirement "Each sign-in is logged, and no secret is"; found at 1.38)
- [x] 1.50 Scenario "A session whose token can't be revoked for want of the secret is logged" (upstream-errors; found at verify)
- [x] 1.51 Scenario "Too many sign-ins under way are refused" (found at verify)
- [x] 1.52 Scenario "A sign-in never finished is forgotten" (found at verify)
- [x] 1.53 Scenario "GitHub's token address answers an error" (upstream-errors; found at verify)
- [x] 1.54 Scenario "GitHub doesn't answer" (upstream-errors; found at verify)
- [x] 1.55 Scenario "Stopping ends within its bound even when GitHub hangs" (found at verify)
- [x] 1.56 Refactor: the behaviour tests give GitHub's web flow and its API different addresses, so a mix-up fails (found at verify)
- [x] 1.57 Refactor: the state is compared in constant time (found at verify)

## 2. Docs

- [x] 2.1 docs/design.md gains the sign-in service (sessions in memory, one instance, the same-site end of the callback, the secret read per use) and CLAUDE.md names the command, its package and the new fakes; `go test ./...` and `openspec validate --all --strict` pass
