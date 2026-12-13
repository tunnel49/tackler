# Tasks

Canon TDD test list, from the changed and added scenarios of `web-sign-in` and
`upstream-errors`. One item at a time; the list changes as the design emerges.

## 1. Test list

- [x] 1.1 Scenario "Upstream text can't forge a log line" (L5)
- [x] 1.2 Requirement "The sign-in service shows the upstream reason", modified: no upstream text on pages without a session, a reference instead ("GitHub refuses the code", "Google refuses the secret", "The metadata server can't be reached", "The sign-in App isn't set up, seen without a session", "GitHub's token address answers an error", "GitHub doesn't answer", "A failed user lookup revokes the token") (L2)
- [x] 1.3 Scenario "Many sign-ins started don't block the approver's" (H1; the 429 scenarios go)
- [x] 1.4 Scenario "Sign-ins never finished take no memory" (H1)
- [x] 1.5 Scenario "The pre-sign-in cookie holds nothing readable" (H1)
- [x] 1.6 Scenario "An altered pre-sign-in cookie is refused" (H1)
- [x] 1.7 Scenario "A restart cancels sign-ins under way" (H1)
- [x] 1.8 Scenario "A sign-in finishing while the service stops gets no session" (M3)
- [x] 1.9 Scenario "A failed revocation is tried again at the next sweep" (M4)
- [x] 1.9a Requirement "A failed revocation is tried again", case: the token is revoked only with the client ID it was got under (the secret now names another App: not revoked, tried again) (M4)
- [x] 1.10 Scenario "A failed revocation is tried again at stop" (M4)
- [x] 1.11 Scenario "Retries end with the token's life" (M4)
- [x] 1.12 Scenario "A sign-out whose revocation failed says so" (M4)
- [x] 1.13 Scenario "A session ID that can't be made revokes the token" (L4)
- [x] 1.13a Requirement "A failed revocation is tried again", case: the revocation of someone else's token, made at the callback, is tried again too (M4)
- [x] 1.14 Scenario "A redirect is not followed" (L1)
- [x] 1.15 Scenario "A long answer is cut" (L3)
- [x] 1.16 Scenario "At most five pages are read" (L3)
- [ ] 1.17 Scenario "A browser that leaves stops the reading" (L3)
- [ ] 1.18 Scenario "A sign-out from another site is refused" (L6)
- [ ] 1.19 Scenario "A sign-out from another origin is refused" (L6)
- [ ] 1.20 Scenario "A sign-out from the service's own page" (L6)
- [ ] 1.21 Scenario "The server's limits" (M5)

## 2. Documentation

- [ ] 2.1 Update docs/design.md ("Sign-in service") and CLAUDE.md for the sealed cookie, the retried revocations, the server's limits and the narrowed upstream text
- [ ] 2.2 Run the whole suite (`go test ./...`)
