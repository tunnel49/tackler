## 1. The console (console-sign-in; one red-green-refactor cycle each)

- [x] 1.1 Scenario "The signed-out page"
- [x] 1.2 Scenario "The headers of each page"
- [x] 1.3 Scenario "Sign-in sends the browser to GitHub"
- [x] 1.4 Scenario "The approver signs in" (with "The secret is read with the service's identity")
- [x] 1.5 Scenario "The token never reaches the browser" and "No refresh token is kept"
- [x] 1.6 Scenario "Someone else is refused and their token revoked"
- [x] 1.7 Scenario "A callback without the browser's state is refused"
- [x] 1.8 Scenario "GitHub refuses the code"
- [x] 1.9 Scenario "A sign-in is not set up yet" and "Google refuses the secret"
- [x] 1.10 Scenario "The installed Apps are listed" and "GitHub's data is shown as text only"
- [x] 1.11 Scenario "GitHub refuses the installations"
- [x] 1.12 Scenarios "An idle session ends" and "A session ends after eight hours"
- [x] 1.13 Scenarios "Sign-out" and "Sign-out from elsewhere is refused"
- [x] 1.14 Scenario "Wrong method and oversized body"
- [x] 1.15 Scenario "Sign-in attempts are logged"
- [x] 1.16 Scenarios "The setup page posts the manifest", "The code is shown with the way on", "A code for another browser is not shown"
- [x] 1.17 `cmd/console` serves on `PORT` (unit test of the settings)

## 2. The image (console-image)

- [x] 2.1 Scenario "The same code gives the same digest"
- [x] 2.2 Scenario "The image holds what the console needs"
- [x] 2.3 Scenario "Other code gives another digest"
- [x] 2.4 Scenario "A changed CA bundle stops the build"
- [x] 2.5 Scenarios "The digest is handed on" and "A failed build stops the step"
- [x] 2.6 Scenarios "The image is pushed" and "Blobs already there are not sent again"
- [x] 2.7 Scenarios "Another digest is not pushed" and "The registry refuses"
- [x] 2.8 object-writes: "The only PUT is the image push by digest", "A PUT elsewhere is still refused"

## 3. App import (app-key-import)

- [x] 3.1 Scenario "No key is looked for the sign-in App"
- [x] 3.2 Scenario "The sign-in App's client secret is stored"
- [x] 3.3 Scenario "The client secret is never shown or kept"
- [x] 3.4 Scenario "A missing client secret keeps the code"
- [x] 3.5 Scenario "Google refuses the new version"
- [x] 3.6 Scenario "An App that differs from its manifest otherwise is refused"
- [x] 3.7 Scenarios "An App with a webhook is refused" and "A public App is refused"
- [x] 3.8 Scenario "GitHub can't tell whether the App is public or has a webhook"
- [x] 3.9 Scenario "The workflow is started by hand with a code and its App" (five Apps); `config/github/apps/signin.json`

## 4. Stage 0 (stage-code, stage-access)

- [x] 4.1 Scenario "The APIs stage 0 uses are turned on in the seed project" (run, artifactregistry)
- [x] 4.2 Scenario "The console's objects are made"
- [x] 4.3 Scenarios "The service runs the image by digest", "No digest, no service", "A malformed digest is refused"
- [x] 4.4 Scenario "The console reads its secret and nothing else"
- [x] 4.5 Scenario "The console is public"
- [x] 4.6 Scenario "Approved app-import runs import App keys and never touch a state key" (the secret)
- [x] 4.7 Scenario "The bootstrap read-write identity can deploy the console"; every grant-listing scenario file knows the new grants

## 5. Plan and Apply (stage-plan, stage-apply, plan-run)

- [x] 5.1 Scenarios "Stage 0 gets the image once the repository exists" and "Before the repository exists, stage 0 gets no image"
- [x] 5.2 Scenarios "The image digest is missing or malformed" and "A caller's image doesn't reach OpenTofu"
- [x] 5.3 Scenario "Stage 0's Apply gets the image as Plan did"
- [x] 5.4 Scenario "The planned image is pushed before the apply"
- [ ] 5.5 Scenarios "A plan that doesn't touch the service pushes nothing" and "Plans that differ push nothing"
- [ ] 5.6 Scenarios "Another image than the planned one stops Apply" and "A push the registry refuses stops Apply"
- [ ] 5.7 Workflows: "The workflow builds the console image before signing in", "Apply builds the console image", "Apply's steps run in order"

## 6. Docs

- [ ] 6.1 CLAUDE.md (commands, layout), docs/design.md (the console), docs/bootstrap.md (owner steps), docs/owner-review.md (decisions taken without the owner, what to check on the first run)
