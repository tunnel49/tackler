## 1. Object writes (object-writes)

- [ ] 1.1 Scenario "A PUT to another path is found" (a planted topics `PUT`, and a `PUT` with a path the check can't read, each fail the check naming the file): `go test ./tests/behaviour/object-writes/`
- [ ] 1.2 Scenario "The console's PUT is allowed" and "No program replaces a whole object over the GitHub API" (the repository's code passes with the allowed path): `go test ./tests/behaviour/object-writes/`

## 2. One readiness rule (app-console, stage-plan unchanged)

- [ ] 2.1 Scenario "The console and Plan agree": every App ready (both from the same facts; `stage plan 2-workloads`'s scenarios still pass): `go test ./...`
- [ ] 2.2 Scenario "The console and Plan agree": `planning.client-id` missing
- [ ] 2.3 Scenario "The console and Plan agree": the planning key with no enabled version
- [ ] 2.4 Scenario "The console and Plan agree": the read-only key with no enabled version
- [ ] 2.5 Scenario "The console App blocks nothing" (Plan's App roles stay four)

## 3. App import learns the console App (app-key-import)

- [ ] 3.1 Scenario "No console secret, or more than one, stops" (no request to GitHub): `go test ./tests/behaviour/app-import/`
- [ ] 3.2 Scenario "No key, or more than one, labelled for the App stops" and "A key ring Google won't open keeps the code" still hold with `console.json` present
- [ ] 3.3 Scenario "The console App's code becomes a secret version"
- [ ] 3.4 Scenario "Neither the secret nor the key is shown or kept"
- [ ] 3.5 Scenario "The workflow is started by hand with a code and its App" (five names): `go test ./tests/behaviour/workflows/`

## 4. Stage 0's console objects (stage-code, stage-access)

- [ ] 4.1 Scenario "The APIs stage 0 uses are turned on in the seed project" (Cloud Run, Artifact Registry): `go test ./tests/behaviour/stages/`
- [ ] 4.2 Scenario "A stage 0 plan needs the console image" (missing, not a digest)
- [ ] 4.3 Scenario "The console service runs the planned image" (and only one `allUsers` grant)
- [ ] 4.4 Scenario "The client secret's container has no value"
- [ ] 4.5 Scenario "The console's identity holds one grant"
- [ ] 4.6 Scenario "Approved app-import runs import App keys and never touch a state key" (the console secret's versions)
- [ ] 4.7 Scenario "The readers' group lists keys and versions"
- [ ] 4.8 Scenario "Readers that aren't a group are refused"
- [ ] 4.9 The repository's `config/gcp/org.yaml` still plans (console readers, `bootstrap-rw`'s Cloud Run and Artifact Registry roles); the bootstrap set (`bootstrap.targets`) still plans without a console image, or gains one, as the test shows

## 5. The sign-in exchange (console-sign-in)

- [ ] 5.1 Scenario "The approver signs in": `go test ./tests/...`
- [ ] 5.2 Scenario "Someone else signs in" (the token is revoked)
- [ ] 5.3 Scenario "Another origin is refused": another origin
- [ ] 5.4 Scenario "Another origin is refused": no `Origin`, and a `GET`
- [ ] 5.5 Scenario "A used code"
- [ ] 5.6 Scenario "Nothing secret is logged"

## 6. The console's status (app-console)

- [ ] 6.1 Scenario "Every App is ready"
- [ ] 6.2 Scenario "An App that doesn't exist"
- [ ] 6.3 Scenario "An App with other permissions" (a permission; the owner)
- [ ] 6.4 Scenario "An installation that doesn't cover what the manifest asks": not installed
- [ ] 6.5 Scenario "An installation that doesn't cover what the manifest asks": selected repositories (named)
- [ ] 6.6 Scenario "An installation that doesn't cover what the manifest asks": permissions not approved
- [ ] 6.7 Scenario "A client ID that is missing or different"
- [ ] 6.8 Scenario "A key with no enabled version" (pending import; no key; two keys)
- [ ] 6.9 Scenario "Unknown until signed in" (GitHub only; Google only)
- [ ] 6.10 Scenario "The read-only App blocks every module"
- [ ] 6.11 Scenario "An installation gap stops Apply, not Plan"
- [ ] 6.12 Scenario "GitHub's refusal is shown" (upstream-errors)
- [ ] 6.13 Scenario "Google's refusal is shown" (upstream-errors)

## 7. The console's actions (app-console)

- [ ] 7.1 Scenario "Create sends the manifest" (and the console App's `callback_urls`)
- [ ] 7.2 Scenario "A code from elsewhere is refused"
- [ ] 7.3 Scenario "The import is started with the code"
- [ ] 7.4 Scenario "Without GitHub sign-in the code is shown"
- [ ] 7.5 Scenario "A failed import start is shown" (upstream-errors)
- [ ] 7.6 Scenario "Links for an install and an approval"
- [ ] 7.7 Scenario "Adding a repository left out"
- [ ] 7.8 Scenario "Only the user's tokens, only allowed hosts" (every App ready; every check failing)
- [ ] 7.9 Scenario "Tokens are kept only for the tab"

## 8. The console image (console-image)

- [ ] 8.1 Scenario "Two builds of one checkout agree" (with real Go, two directories, two times): `go test ./tests/behaviour/...`
- [ ] 8.2 Scenario "A change to the console changes the digest"
- [ ] 8.3 Scenario "Stage 0 is planned with the built digest" (`plan.yaml` text; the setting can't be replaced by `TF_VAR_`)
- [ ] 8.4 Scenario "Plan publishes nothing"
- [ ] 8.5 Scenario "Apply pushes the planned image"
- [ ] 8.6 Scenario "Plans that disagree push nothing"
- [ ] 8.7 The page builds for `js/wasm` in CI (ci.yaml), so the browser layer compiles

## 9. Documentation

- [ ] 9.1 Update `docs/design.md` (the console, its service, sign-in, the shared rule), `docs/bootstrap.md` (the owner steps of proposal.md, in order, and the two stage 0 applies), `docs/owner-review.md` (Decisions 1–3 and 6 of design.md, for the owner), CLAUDE.md (layout, commands, fakes, the `PUT` list), and run `go test ./...` and `openspec validate --all --strict`
