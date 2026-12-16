## Why

An independent security review of the sign-in service's deployment (`signin-deploy`, PR #109)
found gaps the owner approved fixing before the first real Apply (items 1-3 approved at 23:18
UTC on 2026-12-13; 4-6 are the review's own M6, L7 and L9):

- **M2** Cloud Run throttles a service's CPU between requests, so the service's minute sweep,
  which revokes idle sessions' tokens, may not run.
- **M7** Nothing stops a service account of one project being attached to a resource in another.
- **New /setup page** (change `signin-web-service`): the service needs the sign-in App's
  manifest to offer it to GitHub, and the manifest's callback must stay the service's own
  address.
- **M6** Apply's image guard reads only `google_cloud_run_v2_service`: another Cloud Run
  resource type (a job, a worker pool, the v1 service) would run an image nobody checked, and
  a planned image that is unknown until apply passes unchecked.
- **L7** The custom role `tacklerRunDeployer`, with `run.services.setIamPolicy`, is granted on the
  whole seed project.
- **L9** The image runs as the base's user, whatever the base's configuration names.

## What Changes

- Stage 2's service keeps its CPU while an instance runs (`cpu_idle = false`); still one
  instance at most, none when idle.
- Stage 0 enforces `iam.disableCrossProjectServiceAccountUsage` on the organization.
- Stage 2 gives the service the sign-in App's manifest (`config/github/apps/signin.json`) as
  `SIGNIN_MANIFEST`; a plan whose manifest's callback isn't `<the service's address>/callback`
  fails.
- No stage declares a Cloud Run resource other than `google_cloud_run_v2_service`; Apply stops,
  applying and pushing nothing, when a plan creates or updates another Cloud Run resource type
  or deploys an image left unknown until apply.
- `tackler-workloads-rw`'s Cloud Run grant is split: the role `tacklerRunDeployer`, limited by
  an IAM condition to the service `tackler`, and a new role `tacklerRunLister` for what is
  checked on the project or location (listing, operations), unconditioned.
- The built image's user is `65532` (distroless's `nonroot`), set by the build.
- docs/bootstrap.md's "Bringing up the sign-in page": stage 2 before the App, which is created
  from the service's own `/setup` page.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `signin-service`: requirement "The service is given its settings and no secret" (the
  manifest) modified; requirements "The service keeps its CPU while it runs", "The App's
  callback is the service's own address" and "No other Cloud Run resource" added.
- `organization-baseline`: requirement "The configured organization policies are in force"
  modified (the new rule among main's).
- `stage-access`: requirement "Stage 2's read-write identity can deploy the sign-in service"
  modified (two roles, the condition).
- `stage-apply`: requirement "Apply pushes the image the agreed plan deploys, before applying"
  modified (other Cloud Run types, unknown images).
- `signin-image`: requirement "The image is the pinned base with the sign-in program on top"
  modified (user 65532).

## Impact

`tofu/0-bootstrap/` (seed.tf, access.tf), `config/gcp/org.yaml`, `tofu/2-workloads/signin.tf`,
`internal/stage` (image guard), `internal/signinimage` (config), stage tests, Apply's behaviour
tests, docs (bootstrap.md, design.md, owner-review.md, CLAUDE.md).
