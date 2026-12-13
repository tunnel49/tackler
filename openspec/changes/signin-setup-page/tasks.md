# Tasks

Canon TDD test list, from the added and changed scenarios of `web-sign-in`. One item at a time;
the list changes as the design emerges.

## 1. Test list

- [x] 1.1 Scenario "A setting is missing", case: without the sign-in App's manifest
- [x] 1.2 Scenario "A manifest that isn't a JSON object" (not JSON; JSON, not an object)
- [ ] 1.3 Scenario "A manifest for another address" (another address; two addresses; missing)
- [ ] 1.4 Scenario "The Create form"
- [ ] 1.5 Scenario "The setup cookie"
- [ ] 1.6 Scenario "Every setup has its own state"
- [ ] 1.7 Scenario "The setup page's policy"
- [ ] 1.8 Scenario "The code is shown with the steps"
- [ ] 1.9 Scenario "A return without its valid state is refused" (no state; another state; no cookie; altered cookie)
- [ ] 1.10 Scenario "An expired setup is refused"
- [ ] 1.11 Scenario "A restart cancels setups under way"
- [ ] 1.12 Scenario "The code's page is neither kept nor referred"
- [ ] 1.13 Scenario "The code never reaches the log"
- [ ] 1.14 Scenario "A pre-sign-in cookie isn't a setup cookie"
- [ ] 1.14a Scenario "A setup cookie isn't a pre-sign-in cookie"
- [ ] 1.15 Scenario "No page holds a script", case: the setup page and both of its returns
- [ ] 1.16 Scenario "No version of the secret yet", case: the page links to `/setup`

## 2. Documentation and suite

- [ ] 2.1 Update docs/design.md ("Sign-in service") and CLAUDE.md for the setup page and `SIGNIN_MANIFEST`
- [ ] 2.2 `go test ./...` (with tofu) and `openspec validate --all --strict` pass
