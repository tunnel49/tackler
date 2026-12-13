# Tasks

Test list, taken in this order, one at a time (openspec/config.yaml, apply guidance). Each test
names the scenario it covers. Add the cases the loop finds; strike those the design makes moot.

## 1. Stage 0: the service's objects and access

- [x] 1.1 stage-code, Scenario "The APIs stage 0 uses are turned on in the seed project" (with `artifactregistry` and `run`)
- [x] 1.2 signin-service, Scenario "The image repository is planned"
- [x] 1.3 signin-service, Scenario "The service's account is planned"
- [x] 1.4 stage-access, Scenario "The service's account reads the sign-in secret"
- [x] 1.5 stage-access, Scenario "The workloads read-write identity pushes to the repository"
- [x] 1.6 stage-access, Scenario "The workloads read-write identity acts as the service's account"
- [x] 1.7 stage-access, Scenario "The workloads read-write identity manages Cloud Run"
- [x] 1.8 stage-access, Scenario "The bootstrap read-write identity manages Artifact Registry"
- [x] 1.9 stage-access, Scenario "Nothing new for Plan"

## 2. Stage 2: the Cloud Run service

- [x] 2.1 signin-service, Scenario "The service is planned"
- [x] 2.2 signin-service, Scenario "An image not named by digest is refused" (case `latest`, then case `sha256:abc`)
- [x] 2.3 signin-service, Scenario "One instance at most"
- [x] 2.4 signin-service, Scenario "The invoker check is off and ingress is open"
- [x] 2.5 signin-service, Scenario "No public grant" (with a planted `allUsers` member and a planted Cloud Run IAM resource, each failing the check)
- [x] 2.6 signin-service, Scenario "The service's settings"
- [x] 2.7 signin-service, Scenario "No secret reaches the service's configuration"
- [x] 2.8 signin-service, Scenario "The service's labels"
- [x] 2.9 signin-service, Scenario "Stage 2 names what stage 0 makes"

## 3. The image's digest as a setting

- [x] 3.1 stage-plan, Scenario "Stage 2 gets the sign-in image's digest"
- [x] 3.2 stage-plan, Scenario "Stage 2 stops without the image's digest" (unset, then empty)
- [x] 3.3 stage-plan, Scenario "Only a stage that declares it gets the digest"
- [x] 3.4 stage-apply, Scenario "Stage 2's Apply gets the image's digest"
- [x] 3.5 stage-apply, Scenario "Stage 2's Apply stops without the image's digest"

## 4. Building the image

- [x] 4.1 signin-image, Scenario "The image is handed on"
- [x] 4.2 signin-image, Scenario "What the image holds"
- [x] 4.3 signin-image, Scenario "The base is fetched by its digest only"
- [x] 4.4 signin-image, Scenario "A base named by tag is refused"
- [x] 4.5 signin-image, Scenario "A part that doesn't match its digest" (manifest, then configuration, then layer)
- [x] 4.6 signin-image, Scenario "The base registry fails"
- [x] 4.7 signin-image, Scenario "The build only reads"
- [x] 4.8 signin-image, Scenario "Two builds of one commit give one digest"
- [x] 4.9 signin-image, Scenario "A change to the program changes the digest"

## 5. The workflows build it

- [x] 5.1 plan-run, Scenario "The workflow builds the image before signing in"
- [x] 5.2 stage-apply, Scenario "Apply builds the image before signing in"
- [x] 5.3 stage-apply, Scenario "Apply's steps run in order" (the image build left out, as the provider build is)

## 6. Apply pushes the image

- [x] 6.1 stage-apply, Scenario "A plan that deploys no image pushes nothing" (stage 2 labels only, then stage 1)
- [x] 6.2 stage-apply, Scenario "The built image is missing" (unset, then a layout without the image)
- [x] 6.3 stage-apply, Scenario "Other stages need no GitHub settings" (still passes with `SIGNIN_IMAGE_LAYOUT` unset)
- [x] 6.4 stage-apply, Scenario "The image is pushed before the stage is applied"
- [x] 6.5 object-writes, Scenario "A manifest is pushed by digest, never by tag"
- [x] 6.6 object-writes, Scenario "The image push is the only PUT" (with a planted `PUT` failing the check)
- [x] 6.7 stage-apply, Scenario "What the repository holds is not uploaded again"
- [x] 6.8 stage-apply, Scenario "Plans that differ push nothing"
- [x] 6.9 stage-apply, Scenario "The plan deploys another image" (another digest, then a repository outside the seed project)
- [x] 6.10 stage-apply, Scenario "The push fails"
- [x] 6.11 stage-apply, Requirement "Apply pushes the image the agreed plan deploys" (found in the loop): an upload address the registry gives on another host is refused, so the read-write access goes to the plan's registry only

## 7. Whole suite and documentation

- [x] 7.1 Whole suite green: `go test ./...` with `tofu` on PATH, and `openspec validate --all --strict`
- [x] 7.2 Update `docs/design.md` (the sign-in service: stage placement, the image build, the push at Apply, public invocation), `docs/bootstrap.md` (the owner's steps: Apply stage 0, create and import the sign-in App, install it, Apply stage 2, open the address), `CLAUDE.md` (layout and commands: the image build, `SIGNIN_IMAGE`/`SIGNIN_IMAGE_LAYOUT`, Apply's push, stage 2's new inputs) and `docs/owner-review.md` (run.admin's breadth, the distroless base, untagged pushes); check them by reading against the specs

## 8. From verify

- [x] 8.1 stage-access, Scenario "The workloads read-write identity manages Cloud Run" (reworded: the custom role `tacklerRunDeployer` instead of `roles/run.admin`)
- [x] 8.2 signin-image, Scenario "The caller's Go settings don't change the digest"
- [x] 8.3 signin-image, Scenario "The image's history matches its layers"
- [x] 8.4 stage-apply, Scenario "The plan deploys another image" (an image path holding `..`, then one with an empty segment)
- [x] 8.5 object-writes, Scenario "No program holds a whole-policy call" (found in the loop): a custom role's permission name such as `run.services.setIamPolicy` is no call; the API method is still refused

## Workflow follow-up

- At archive, add `SIGNIN_IMAGE=sha256:` followed by 64 `a` to the stage 2 settings of the
  scenario conventions in `openspec/specs/stage-plan/spec.md` and `plan-run/spec.md`, and that
  plus `SIGNIN_IMAGE_LAYOUT` (a layout holding that image) to "a valid stage 2 apply" in
  `stage-apply/spec.md`, which a delta can't carry.
- Lands after `signin-web-service` and `signin-app-secret`.
