# Design

## Context

See proposal.md. Plan acts as the read-only identities, reads only state (refresh off) and has
no registry write; Apply plans again against the live objects as the stage's read-write
identity, applies only when the plans agree, and refuses imports. Stages are applied in order,
and a Plan run stops at the first stage with changes. The provider build (`cmd/build-provider`)
already shows the pattern for something both Plan and Apply build from the checkout before the
sign-in and hand on through `GITHUB_ENV`. Tools are Go standard library only.

## Goals / Non-Goals

**Goals:** the sign-in program (change `signin-web-service`) running on Cloud Run from an image
the approver saw by digest in the sealed plan, deployed by Apply with no stored credential.

**Non-Goals:** a custom domain (#101); cleaning old images out of the repository; more than one
instance; anything the program does (change 1); the App and its secret (change 2).

## Decisions

1. **Repository, account and grants in stage 0; the service in stage 2.** Apply pushes the image
   before OpenTofu applies, so the repository must exist before the stage that deploys is
   applied; stage 0 is always applied first (a Plan run stops at the first stage with changes).
   Stage 0 already holds every grant to Tackler's identities and every seed project object.
   Alternatives: all in stage 0 (on the first Apply the repository wouldn't exist when the push
   comes, and stage 0 would deploy application code with the most privileged identity); stage 1
   (confined to folder `units`, and the service lives in the seed project).

2. **Stage 2 names stage 0's objects from fixed names and its inputs; nothing new is handed
   on.** Stage 2 declares `seed_project` and `seed_project_number` (rows of the existing
   settings table) and a `location` with stage 0's default, and builds the repository path, the
   account's email, the secret's name and the callback address from them and the fixed names
   `tackler`, `tackler-web`, `github-app-signin`. A stage test plans both stages with the same seed
   project and checks the names agree (spec `signin-service`, "Stage 2 names what stage 0
   makes"). Alternative: stage 0 hands them on in `outputs/0-bootstrap.json`; rejected, stage 2
   reads only what stage 1 hands on and stage 0 hands on only the `units` folder (spec
   `stage-code`), and these are fixed names, not generated ones. The callback address is Cloud
   Run's deterministic URL, so the App manifest (change 2) and the service agree before anything
   is deployed.

3. **The image is built in Go as an OCI image layout, by a build step in Plan and in Apply before
   the sign-in.** As `build-provider`: one step after install-toolchain builds the sign-in
   program for `linux/amd64` with the pinned toolchain (no checkout path, no VCS stamp) in a
   fixed environment: of the caller's only `PATH`, `HOME`, `TMPDIR`, the Go caches and paths and
   how modules are fetched and checked, then `GOENV=off`, `GOTOOLCHAIN=local` (install-toolchain
   pins it), `GOFLAGS`, `GOEXPERIMENT` empty, `GOFIPS140=off`, `CGO_ENABLED=0`, `GOAMD64=v1`;
   puts it in one gzip-compressed tar layer with fixed times, owners and modes, on top of the
   base image's layers, writes the configuration (the base's, plus the layer's diff ID, a
   `history` entry for it naming the build, with no time, and the entry point; no creation time) and the manifest, and leaves an OCI image layout under
   `RUNNER_TEMP`. It appends `SIGNIN_IMAGE` (the manifest's digest) and `SIGNIN_IMAGE_LAYOUT` to
   `GITHUB_ENV`. Behaviour tests call it in-process with a stand-in registry (an `httptest`
   server) and real Go, as the provider build's tests do. Alternatives: `docker build` on the
   runner (not reproducible without extra tooling, not testable in-process, and a second tool
   besides Go); `stage` building it itself (it runs after the sign-in, so a credential would be
   in the job while the base is fetched).

4. **Base image: `gcr.io/distroless/static-debian12` (`nonroot`), its `linux/amd64` manifest
   pinned by digest in the repository.** It brings CA certificates (the program calls GitHub and
   Google over TLS), time zones and a non-root user, and no shell. Pinning the platform manifest,
   not the index, leaves the build no platform choice. The build fetches it anonymously over the
   registry HTTP API (anonymous bearer token when challenged), by digest only, and checks every
   part against its digest. Alternatives: `scratch` with the runner's CA bundle (changes with the
   runner image, so not reproducible); an embedded root set (a dependency; tools are standard
   library only). Plan therefore reads a public registry; that is a build input like Go's module
   downloads, not a read of anything Tackler manages.

5. **The digest reaches the stage as a declared setting, and the comparison enforces
   reproducibility.** `signin_image` from `SIGNIN_IMAGE` follows the settings table's rules
   (spec `stage-plan`). The saved plan holds the value, so the seal and the plan ID cover it.
   Apply's new plan uses Apply's own build; if it ever built a different digest, the service's
   image would differ and Apply would be refused for a difference: reproducibility is checked,
   not trusted.

6. **`stage apply` pushes, after the plans agree and before OpenTofu applies, the image the
   agreed plan names.** It reads each Cloud Run service the new plan creates or updates, checks
   that its image is in an Artifact Registry repository (`<location>-docker.pkg.dev`) of
   `SEED_PROJECT` (no empty, `.` or `..` segment in its path, which could lead the push into
   another project's repository), named by the digest `SIGNIN_IMAGE` gives, and then pushes from
   `SIGNIN_IMAGE_LAYOUT` over the registry HTTP API (blob exists? → skip; else upload; then the
   manifest by digest, no tag), with the stage's read-write access token as the credential
   (`oauth2accesstoken`). The registry's endpoint is passed to the entry point like the GitHub
   API's base URL, so tests use a stand-in. Alternatives: a workflow step with `docker`/`crane`
   (a credential in the workflow, and the push could not sit between the comparison and the
   apply); a push at Plan (Plan has no registry write by design). The registry's answer for a
   failure is shown (spec `upstream-errors`), never the token.

7. **Public invocation with `invoker_iam_disabled`, not an `allUsers` binding.** Checked in the
   google provider's documentation at tag v8.12.0 (`website/docs/r/cloud_run_v2_service`):
   `google_cloud_run_v2_service` has `invoker_iam_disabled`, a service-level `scaling` block
   with `max_instance_count` ("combined maximum number of instances for all revisions receiving
   traffic"), and `deletion_protection` (default true, kept). So no Cloud Run IAM resource is
   needed and the stage-code rule (grants only one member at a time) and the object-writes rule
   are untouched. Setting the invoker check off needs `run.services.setIamPolicy`, which
   `roles/run.developer` lacks. `roles/run.admin` has it but also jobs, worker pools, domain
   mappings and more, so stage 0 makes a custom role `tacklerRunDeployer` in the seed project
   (as `key_lister` and `import_jobs`) and grants it to `workloads-rw` there with one
   `google_project_iam_member.run_deployer`: `run.services.{create,get,list,update,delete,
   getIamPolicy,setIamPolicy}`, `run.operations.{get,list}` (the provider waits on the
   long-running operation), `run.revisions.{get,list}`, `run.configurations.{get,list}`,
   `run.routes.{get,list}` and `run.locations.list`, each one of `roles/run.admin`'s. Google's
   role reference (docs.cloud.google.com) couldn't be reached from where this was written; the
   list is kept to permissions known to be in `roles/run.admin`, and the first Apply of stage 2
   confirms it (a missing one fails with Google's message, before anything is half-made). The
   grant can't sit on the service itself: the service doesn't exist before stage 2 makes it.
   Acting as `tackler-web` stays its own grant on that account. The object-writes text check
   tells the role's permission name `run.services.setIamPolicy` (dotted) from the
   `setIamPolicy` API method, which it still refuses.

8. **At most one instance: service-level `max_instance_count = 1` and the template's too.** The
   template's limit is per revision; the service's caps all revisions together, which matters
   while a new revision rolls out. Sessions are lost on a deploy (the approver signs in again).

9. **The push is the one `PUT` in Go code (spec `object-writes`).** The object-writes text check
   refuses any `PUT` in Go code today; the registry protocol needs `PUT` to finish a blob upload
   and to put a manifest. Both write content-addressed objects by digest and replace nothing; the
   check learns to allow exactly those and still fails on any other.

## Risks / Trade-offs

- [Artifact Registry and an untagged manifest] the registry protocol allows a manifest put by
  digest; if Artifact Registry refuses it, the first Apply fails before applying, with its
  message. → verify on the first Apply; fallback is a tag derived from the digest (a spec change).
- [`tacklerRunDeployer` is project-wide] it covers every Cloud Run service in the seed project
  and their IAM. → the seed project holds only this one; an IAM condition on the service's name
  can narrow it later.
- [Base registry down] Plan and Apply stop with the registry's message. → the pin keeps the
  content fixed; mirroring the base into the repository can come later.
- [Toolchain or base bump] changes the digest, so the next Plan proposes a new revision. →
  intended: every change to what runs goes through Plan and Apply.
- [Change ordering] the grant on `github-app-signin` needs change 2's secret; the service's
  settings use change 1's names. → this change lands after both.
- [Images pile up] each new digest stays in the repository; an apply that fails after the push
  leaves an unused image. → harmless (content-addressed); a cleanup policy is a later change.
- [Existing conventions] `stage-plan`'s, `plan-run`'s and `stage-apply`'s scenario conventions
  for stage 2 need `SIGNIN_IMAGE` (and Apply `SIGNIN_IMAGE_LAYOUT`) once stage 2 declares the
  input; a delta can't carry a Purpose paragraph (see tasks.md, follow-up).

## Migration Plan

Owner's steps, after this change and changes 1 and 2 are merged: run Plan and Apply stage 0
(APIs, repository, account, grants, the secret); create the sign-in App from the bootstrap page
and import it (Setup · Import an App key, `signin`); install it on the organization; run Plan and
Apply stage 2; open `https://tackler-<seed project number>.europe-north1.run.app`. Rollback:
remove the service from stage 2 in a change (deletion protection must be turned off in the same
change), then the objects from stage 0.

## Names shared with the other two changes

- The program's settings are change `signin-web-service`'s: `APPROVER_GITHUB_ID`, `GITHUB_ORG`,
  `SERVICE_URL` (the service's own address; the program adds `/callback`) and `SIGNIN_SECRET`
  (the secret's resource name). Cloud Run sets `PORT`.
- The secret is change `signin-app-secret`'s: `github-app-signin` in the seed project.
