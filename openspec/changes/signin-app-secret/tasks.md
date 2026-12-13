# Tasks

Test list, simplest first. Each item is red, then green, then refactored and committed; the
loop adds and removes items as it learns.

## 1. Stage 0: the sign-in secret (stage tests)

- [x] 1.1 Scenario "The sign-in secret is planned without a value" (stage-code): secret `github-app-signin` in the seed project, the inputs' location, no version planned
- [x] 1.2 Scenario "Stage code declares no secret version" (stage-code, text check), passing, and failing on a copy with a planted version
- [x] 1.3 Scenario "Approved app-import runs add versions to the sign-in secret and read none" (stage-access)
- [x] 1.4 Scenario "Approved app-import runs import App keys and never touch a state key" (stage-access): still holds with the new grant
- [x] 1.5 Scenario "The plan environment holds nothing else" (stage-access): nothing on `github-app-signin`

## 2. The sign-in App's manifest and workflow

- [x] 2.1 Scenario "The sign-in App's manifest is what the import checks" (app-key-import)
- [x] 2.2 Scenario "The workflow is started by hand with a code and its App": five App names, `t49-tackler-signin` among them

## 3. App import: Google's side before the code

- [x] 3.1 Scenario "No key is looked for the sign-in App"
- [x] 3.2 Scenario "A sign-in secret the run can't add to keeps the code": Google answers the run may not add a version
- [x] 3.3 Scenario "A sign-in secret the run can't add to keeps the code": the secret doesn't exist
- [x] 3.4 Scenario "A sign-in secret the run can't add to keeps the code": Google refuses the check, its reason in the log
- [x] 3.5 Scenario "A code becomes a key version" still holds with the secret check in place

## 4. App import: the sign-in App's secret version

- [x] 4.1 Scenario "A sign-in code becomes a secret version": one version with exactly `client_id` and `client_secret`, no KMS import
- [x] 4.2 Scenario "A sign-in code becomes a secret version": summary and log name the App, the secret, its version and the install link, no client-id file
- [x] 4.3 Scenario "The sign-in App's key and secrets stay out of sight": not in output, summary or any program's arguments
- [x] 4.4 Scenario "The sign-in App's key and secrets stay out of sight": no file left, no part of the key or webhook secret given to a program
- [x] 4.5 Scenario "Google refuses the new version": Google's message, the code used up, no secret shown
- [ ] 4.6 Scenario "Google's answer names no new version": a stop that says so and that the code is used up, no secret shown

## 5. App import: GitHub's answer against the manifest (M3)

- [x] 5.1 Scenario "A public App is refused": the labels App
- [x] 5.2 Scenario "A public App is refused": the sign-in App, no secret version
- [x] 5.3 Scenario "An App with a webhook URL is refused": the labels App, then the sign-in App
- [x] 5.4 Scenario "An App whose callback address differs from its manifest is refused"
- [x] 5.5 Scenario "An App with a callback address its manifest has not is refused": callback, then redirect URL
- [x] 5.6 Scenario "A sign-in code becomes a secret version": GitHub's answer holds the manifest's callback URL, which passes (passing at once; seen failing with the comparison inverted)

## 5b. App import: the Google access token

- [x] 5b.1 Scenario "The Google access token is masked before it can show": the labels App, then the sign-in App (passing at once; seen failing with the mask line removed)

## 6. Docs

- [x] 6.1 Update docs/design.md (the sign-in App, its secret, app-import's grant, the import's two outcomes), CLAUDE.md (app-import's description, `config/github/apps/` holding an App with no key) and the header of `.github/workflows/app-import.yaml`; note the loom bootstrap-page follow-up in docs/owner-review.md
