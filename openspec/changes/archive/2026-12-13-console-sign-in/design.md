## Context

See proposal.md. The security review on #9 (Option C) fixes the shape: a service on Cloud Run with
its own origin and headers, a read-only sign-in App, the user token on the server only, the
client secret in Secret Manager, written by app-import. Tackler's rules shape the rest: standard
library only outside the provider, no secret in GitHub/config/state, stage code made of
`_iam_member` grants, Plan reads nothing live (`-refresh=false`), Apply applies only what agrees
with the sealed plan, never a hidden upstream error.

## Goals / Non-Goals

**Goals:** sign-in for the approver alone, one trivial signed-in view, deployed by stage 0 from
an image Plan names by digest, the sign-in App created without changing loom's page.

**Non-Goals:** App status, buttons, WebAssembly, the catalogue (#93); a custom domain; more than
one instance; sessions that survive a restart (signing in again is the answer).

## Decisions

### 1. No script at all; a server-rendered page

`html/template` pages, forms for every action (`/signin`, `/signout`, the manifest form), CSP
`default-src 'none'; style-src 'self'; img-src 'self'; form-action 'self' https://github.com;
frame-ancestors 'none'; base-uri 'none'`. The only static file is `/style.css`. *Alternative:*
the WASM page of #9 — not needed for "show something trivial", and every script is attack surface.

### 2. Cookies: Lax for the flow, Strict for the session, a same-site hop in between

GitHub sends the browser back with a cross-site top-level GET, which carries `SameSite=Lax`
cookies only. So the short-lived flow cookies (`__Host-signin`, `__Host-setup`: a random ID that
points to the state and verifier kept on the server, 10 minutes, one use) are `Lax`. The session
cookie (`__Host-session`) is `Strict`; a redirect chain that started at github.com would not carry
it, so `/callback` answers with a small page that sends the browser on to `/` by `<meta
http-equiv="refresh">` (same-site), with a link as fallback. Sign-out is a POST that also checks
`Origin` equals the console's own.

### 3. Settings

Environment, set by stage 0: `CONSOLE_URL` (Cloud Run's deterministic address
`https://console-<project number>.<region>.run.app`; Cloud Run can't hand a service its own
address before it exists), `APPROVER_GITHUB_ID` (`config/gcp/org.yaml`), `GITHUB_ORG` (the owner
in `repo`), `CLIENT_SECRET` (the secret's resource name; the service reads `…/versions/latest`).
Baked into the image under `/config/`: `signin.json` and `signin.client-id` (when committed), so
committing the client ID makes a new image that the next Plan deploys; no stage setting for it.
For tests only, base URLs: `GITHUB_URL`, `GITHUB_API_URL`, `METADATA_URL`,
`SECRET_MANAGER_URL`, and the config directory; defaults are the real ones.

### 4. The image: built twice, by the same rules, compared by digest

`build-console` builds `cmd/console` with `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build
-trimpath -buildvcs=false -ldflags=-buildid=`, then writes one gzip layer (tar entries sorted, mtime
0, uid/gid 0, fixed modes; gzip header without name or time), an OCI config (no creation time,
`User 65532:65532`, `Entrypoint ["/console"]`, `SSL_CERT_FILE`), an OCI manifest, all in an OCI
layout under `RUNNER_TEMP/console-image`. The digest only depends on the commit and the pinned Go
toolchain. The CA bundle is committed (`internal/consoleimage/ca-certificates.crt`: Mozilla's
set as Ubuntu 24.04's `ca-certificates` 20260816ubuntu0.24.04.2 ships it, 117 certificates; curl's
copy was unreachable from where it was built) with its SHA-256 beside it, checked at every build.

### 5. The chicken-and-egg of the first deploy: the service waits for the repository's state

Cloud Run can't create a service whose image isn't in the registry, and the registry repository
is stage 0's own object. Pushing before `tofu apply` (Decision 6) needs the repository first. So
the stage command gives stage 0 `console_image` only when stage 0's state already holds
`google_artifact_registry_repository.console` (read with `tofu show -json` after init, the stage's
own state, as Plan already does for import blocks); otherwise the input is empty and stage 0 plans
no service (`count`). A new setup therefore takes two rounds of Plan and Apply; Plan and Apply see
the same state generation, so they decide the same. *Alternatives:* a `local-exec` provisioner
that pushes between the repository and the service — `tofu test` runs provisioners even with
mock providers, so every applying stage test would run it; putting the repository in the
bootstrap set — doesn't help the existing organization.

### 6. Apply pushes exactly what the approved plan names

After the plans agree and before `tofu apply`, `stage apply` reads the approved plan's `console`
service change (create or update): its image `<host>/<project>/<repo>/console@sha256:…`. It
checks the job's built image (`CONSOLE_IMAGE`) has that digest, then pushes the layout in
`CONSOLE_IMAGE_DIR` to that host with the stage's read-write token (`Authorization: Basic
oauth2accesstoken:<token>`), through the registry API: `HEAD` each blob, upload the missing ones
(`POST` then `PUT ?digest=`), `PUT` the manifest by digest. `CONSOLE_REGISTRY_URL` replaces
`https://<host>` in tests. The `PUT` lives in `internal/consoleimage` only; the object-writes check
allows it there and nowhere else (spec `object-writes`).

### 7. The client secret: never in state, read when needed

Stage 0 makes the secret with no version. app-import adds a version (`gcloud secrets versions add
--data-file=<private temp file>`, removed after), after checking before the code is used that it
can see the secret (`gcloud secrets describe`). Its grants on that one secret:
`roles/secretmanager.secretVersionAdder` and `roles/secretmanager.viewer` (metadata only, for the
check; no access to a value). The console reads the latest version with a metadata-server token
when it needs it (sign-in, revocation) and keeps it in memory after the first success.

### 8. The sign-in App is created from the console, and app-import knows it by role

loom's page holds a fixed copy of the four manifests; changing it means a loom change. The console
serves `/setup` with the one manifest instead (Decision 1's rules; the page is public: the form
only works for an organization owner on github.com). app-import treats the manifest
`config/github/apps/signin.json` (role `signin`) as the App without a key: no KMS key is looked
for, the client secret is stored instead. Stage 0's `app_keys` stay the four Apps.

### 9. Checking the conversion beyond permissions (review M3)

The conversion answer has `name`, `description`, `external_url`, `owner`, `permissions`, `events`
but no webhook or visibility. app-import also compares `description` and `external_url` with the
manifest, asks `GET /app/hook/config` with a JWT signed by the App's own new key (in memory) and
refuses an App whose `url` is not empty (404 counts as no webhook), and asks `GET /apps/<slug>`
without credentials: GitHub answers it only for a public App, so 200 is refused and 404 passes.
The callback and redirect addresses can't be read back from GitHub; the console's own origin is
the real fix for a tampered page.

### 10. Stage 0's objects and grants

`console.tf`: `google_artifact_registry_repository.console` (`tackler`, DOCKER),
`google_service_account.console` (`tackler-console`), `google_secret_manager_secret.console`,
`google_cloud_run_v2_service.console` (`count` on the digest; 1 vCPU, 256 MiB, `timeout = 30s`,
`deletion_protection = false`: it holds no data), and grants in `access.tf`:
`google_secret_manager_secret_iam_member.console_reader` (tackler-console, accessor),
`google_secret_manager_secret_iam_member.console_import` (app-import: version adder, viewer),
`google_service_account_iam_member.console_deployer` (bootstrap-rw acts as tackler-console),
`google_cloud_run_v2_service_iam_member.public` (allUsers, invoker). `roles/run.admin` and
`roles/artifactregistry.admin` for bootstrap-rw go in `config/gcp/org.yaml`. Read-only identities
need nothing new: Plan doesn't read live objects.

## Risks / Trade-offs

- [Registry auth form] Artifact Registry is expected to accept `oauth2accesstoken` basic auth on
  API calls; if not, the push stops with the registry's message and nothing is applied → switch to
  the token exchange in a follow-up.
- [Unproven GitHub answers] GitHub's answers for `GET /app/hook/config` of an App without a
  webhook, and `organization_administration` as the manifest's key, are unproven without GitHub's
  docs (unreachable from here); both fail safe (the import stops, the code is used: create the
  App again).
- [allUsers] An org policy for domain-restricted sharing would refuse the invoker grant; none is
  set today (`config/gcp/org.yaml`).
- [Two rounds] The first deploy needs Plan → Apply twice (Decision 5).
- [Memory sessions] A new instance (scale to zero, deploy) ends every session; the token is not
  revoked then, and expires on GitHub's side (8 hours).
- [Toolchain drift] A Go update changes the digest; that's a new image, planned and applied like
  any change.

## Migration Plan

Owner steps in proposal.md. Rollback: revert the commit; Plan then plans the console's objects
away (the secret, the service and the repository have no `prevent_destroy`).
