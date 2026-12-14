# Proposal

## Why

Tackler's sign-in page (tackler#106, first deliverable of #9, Option C) needs somewhere to run.
Change `signin-web-service` builds the program and change `signin-app-secret` the App and its
secret; nothing yet builds an image of the program, gives it a place in Google Cloud, or lets
Plan and Apply deploy it without a stored credential or a registry write at Plan.

## What Changes

- Stage 0 turns on `run.googleapis.com` and `artifactregistry.googleapis.com` in the seed
  project, and makes an Artifact Registry Docker repository `tackler` and the service's own
  account `tackler-web`, both in the seed project at stage 0's location.
- Grants (stage 0): `tackler-web` may read the sign-in secret `github-app-signin` (made by
  `signin-app-secret`) and nothing else; `tackler-workloads-rw` may push to the repository, act
  as `tackler-web` and manage Cloud Run services in the seed project (a custom role stage 0
  makes, holding only what deploying the service needs); `tackler-bootstrap-rw` may
  manage Artifact Registry in the seed project. Read-only identities and the `plan` environment
  get nothing new.
- New: the sign-in image is built from the checked-out code, before the Google sign-in, by Plan
  and by Apply alike: the pinned base image (by digest) with the sign-in program on top, so the
  same commit gives the same digest. The build never writes to a registry.
- Stage 2 declares the image's digest as a setting (`signin_image` from `SIGNIN_IMAGE`, which
  the build hands on), so the sealed plan names the exact image.
- Stage 2 runs the Cloud Run service `tackler` in the seed project: that image by digest, as
  `tackler-web`, at most one instance across revisions, invocable by anyone without an IAM
  binding (`invoker_iam_disabled`), given the approver's ID, the organization, the callback
  address and the secret's name, and no secret value.
- Apply, after the plans agree and before OpenTofu applies, pushes the image the agreed plan
  deploys to the seed project's repository, with the stage's read-write access, and stops when
  the plan names any other image.
- Docs: how it fits (docs/design.md) and the owner's steps to bring the page up.

## Capabilities

### New Capabilities

- `signin-image`: building the sign-in service's container image from the checked-out code:
  reproducible digest, pinned base, what the image holds, what the build hands on, no registry
  write.
- `signin-service`: where and how the sign-in service runs: stage 0's image repository and
  service account, and stage 2's Cloud Run service (image, account, scaling, public invocation,
  settings, marks).

### Modified Capabilities

- `stage-code`: modifies "Stage 0 turns on the seed project's APIs its objects use" (adds
  `run.googleapis.com` and `artifactregistry.googleapis.com`).
- `stage-access`: adds "The sign-in service's account reads only the sign-in secret", "Stage
  2's read-write identity can deploy the sign-in service", "Stage 0's read-write identity can
  make the image repository" and "No read-only identity reaches the sign-in service's objects".
- `stage-plan`: adds "Stage 2 gets the sign-in image's digest as a setting" (`signin_image`
  from `SIGNIN_IMAGE`, with the table's rules: declared only, missing stops, caller can't set).
- `plan-run`: adds "Plan builds the sign-in image from the checked-out code".
- `stage-apply`: modifies "The Apply workflow only runs the commands" (the image build step is
  left out of the ordered steps, as the provider build is) and "Stage 2's settings are checked
  before anything is called" (the built image); adds "Apply builds the sign-in image from the
  checked-out code", "Apply pushes the image the agreed plan deploys, before applying" and
  "Apply gives stage 2 the sign-in image's digest as Plan does".
- `object-writes`: adds "Only the image push writes whole objects to a registry": the push's
  `PUT`s (blob, manifest by digest) are the one exception to the text check that today refuses
  any `PUT` in Go code; none may reach the GitHub API.

## Impact

- Depends on `signin-web-service` (the program the image runs, and the names of the settings it
  reads) and `signin-app-secret` (the secret `github-app-signin` in stage 0). This change lands
  after both.
- Stage code: `tofu/0-bootstrap/` (APIs, repository, account, the Cloud Run custom role,
  grants), `config/gcp/org.yaml` (seed project role of `bootstrap-rw`), `tofu/2-workloads/` (new inputs
  `seed_project`, `seed_project_number`, `signin_image`; the Cloud Run service).
- Go: a new build tool for the image (standard library only, OCI image layout, registry client
  for the base); `internal/stage` (settings row, Apply's push); stage tests and workflow tests.
- Workflows: `plan.yaml` and `apply.yaml` each gain one build step before the sign-in.
- Network at Plan: the build reads the base image from its public registry, anonymously, by
  digest; no Google or GitHub call.
- No secret, token or secret value in config, state, the image or a log.
