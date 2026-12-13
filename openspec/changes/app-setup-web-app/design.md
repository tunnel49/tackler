# Design

## Context

See proposal.md for why. What exists: the App manifests and client IDs in `config/github/apps/`;
the readiness rule of PR #104 in `internal/stage` (manifest, client ID, one key labelled
`tackler-role=app-<role>` with an `ENABLED` version), read today through `gcloud` and the
checkout; the manifest check and the code's redemption in `internal/appimport`; GitHub App logins
signed by Cloud KMS in `internal/apptoken`; the static App bootstrap page in tunnel49/loom's
`site/tackler/apps/` on `https://tunnel49.github.io/loom/tackler/apps/` (tackler is private and
has no Pages). Approval is Google's: a run is approved when `assertion.event_name ==
'workflow_dispatch'` and `assertion.actor_id` is `approver_github_id`
(`tofu/0-bootstrap/locals.tf`), so a dispatch made with the approver's own user token is approved
exactly as one started by hand.

Facts about the platforms this design rests on (to confirm against the vendors' documentation
while applying, not from memory):

- GitHub's `POST https://github.com/login/oauth/access_token` sends no CORS headers and needs the
  client secret even with PKCE; browser-only sign-in is paused
  (github.com/orgs/community/discussions/15752). `api.github.com` does answer CORS.
- GitHub has no API to create an App (only the manifest flow, one browser confirmation), to install
  one for the first time, to change an App's permissions, or to accept new permissions on an
  installation. `PUT`/`DELETE /user/installations/{id}/repositories/{repo_id}` work with a GitHub
  App user token, one repository per call.
- A GitHub App user token reaches only what both the user and the App's installation reach.
- Google has no API for the OAuth consent screen or for an OAuth client of a Google sign-in web
  application (the IAP OAuth Admin API that could make some is being shut down). Google's Cloud
  KMS and Secret Manager REST APIs accept browser calls with an OAuth access token.
- The organization's policies (`config/gcp/org.yaml`) don't restrict `allUsers` grants
  (domain-restricted sharing is not enforced) and allow only EU locations; the key ring is in
  `europe-north1`.

## Goals / Non-Goals

**Goals:** one readiness rule for Plan and the console; every action taken as the signed-in
approver; one small backend that holds GitHub's client secret; owner steps limited to what GitHub
and Google require.

**Non-Goals:** the catalogue (#93), Temporal status (loom#145), committing client IDs from the
console, removing repositories from an installation (no manifest asks for fewer than all), changing
loom's bootstrap page (a loom change once the console is up), a custom domain.

## Decisions

### 1. Where the console is served (owner to choose; recommended: the console service's own origin)

The approved design put the page on loom's Pages. Recommended instead: **the Cloud Run service
that holds the sign-in exchange also serves the page**, so the page and the exchange share one
origin, `https://console-<seed project number>.europe-north1.run.app` (Cloud Run's deterministic
URL), and the image deployed by stage 0 is the whole console.

Why: every Pages site of the organization shares the origin `tunnel49.github.io`. Google's OAuth
client and the exchange can only allow an origin, so any page of any tunnel49 repository with Pages
could ask Google for the owner's token silently once consent is given, and could call the exchange;
session storage is per origin too. An origin of its own avoids all of that. It also needs no way to
publish from private tackler into public loom, and the exchange then needs no CORS at all.

Alternatives:
- **Keep loom's Pages** (the approved hosting). The built page has to cross from private tackler to
  loom: (i) a tackler workflow opens a PR in loom with the built files, as a new App
  `t49-tackler-publish` holding `contents: write` and `pull_requests: write` on loom only, merged by
  the owner (one more App and one more merge per console change); (ii) loom's Pages workflow
  downloads a tackler release asset, which needs a credential to private tackler inside public loom,
  rejected; (iii) a public mirror repository with its own Pages, same publishing problem, other
  origin, rejected. If the owner keeps Pages, (i) is the way, and the shared-origin risk is
  accepted.
- **A custom domain** on Cloud Run (needs DNS, tackler#101): later, it changes only the origin.

Specs are written for the recommended choice (`console-image` builds page and service together; the
exchange allows only the console's origin). Choosing Pages adds a publishing requirement and the
exchange's CORS answer for `https://tunnel49.github.io`.

### 2. Which GitHub App signs the owner in: a new `t49-tackler-console` (recommended)

A new App, with a manifest `config/github/apps/console.json` like the others: `public: false`,
permissions `actions: write` and `contents: read` (start `app-import.yaml`, read the client IDs on
`main`), `organization_administration: read` (list the organization's installations),
`metadata: read`; no events, no webhook; `callback_urls` and `redirect_url` filled by Create with
the console's address, as the bootstrap page fills `redirect_url` today. Its user tokens expire
(GitHub's default for new Apps, 8 hours); the exchange gives the console no refresh token, so an
expired token means signing in again.

It keeps **no private key**: the App import drops it (spec `app-key-import`), so no one can ever
get an installation token for it, and the App can only act as a signed-in user, whose own rights
bound everything; the exchange gives tokens only to the approver. It is installed on all
repositories of the organization, because a user token sees only what the installation covers and
the console has to see every repository to check the other Apps' installations; with no key, that
breadth is reachable only through the approver's own sign-in.

Alternatives: reuse the read-only App `t49-tackler-plan` for sign-in, rejected: it would need
`actions: write`, which its installation tokens (minted at every Apply) would then carry too; reuse
a loom App, rejected: another product's App, and the owner keeps one App per job; an OAuth App,
rejected: its tokens carry broad scopes (`repo`, `admin:org`) rather than the App's permissions.
Cost: one more App to create by hand, once.

### 3. Which stage and project hold the console (owner to choose; recommended: stage 0, seed project)

Recommended: **stage 0, in the seed project**, beside what the console touches: the App keys, the
new client secret (next to where `app-import`'s grants already are), and the key ring that the
console's readers list. Stage 0's objects exist right after the bootstrap program, before any App
is needed, and stage 0 already holds the grants `app-import` needs, so there is no cross-stage
grant. The service runs as its own `tackler-console` with one grant (read the client secret), and
nothing else in the seed project is public. `bootstrap-rw` gains `roles/run.admin` and
`roles/artifactregistry.admin` on the seed project (`config/gcp/org.yaml`) and the right to deploy
as `tackler-console` (`roles/iam.serviceAccountUser` on that account only); next to
`roles/cloudkms.admin`, `roles/secretmanager.admin` and `roles/iam.serviceAccountAdmin`, which it
has, that adds little.

Alternatives: **a console project of its own made by stage 0 in `foundation`** (as the logs project
is): a public service outside the project holding the keys and states, at the cost of a project, a
random kept ID that the App import and the console then need as a setting, and cross-project grants
for the secret; the better choice if the owner wants nothing public in the seed project. **A unit
project in stage 2**: rejected: the secret's writer (`app-import`) and the key ring's readers are
stage 0's, so stage 2 would grant on stage 0's environments, and the console would exist only after
stages 1 and 2 are applied.

### 4. Standard Go to WebAssembly, not TinyGo (recommended)

The page's logic is compiled with the repository's pinned Go (`GOOS=js GOARCH=wasm`), the same
compiler and the same packages as Plan, so the readiness rule and the manifest check are one code.
The cost is size: a few MB, about 1–2 MB compressed; the service sends it compressed and with a
name that changes with its content, so a browser loads it once per version. TinyGo would give a few
hundred KB, but it is a second toolchain to pin and check, its standard library support differs
(`encoding/json`, `net/http`), and a difference between what Plan and the console run is exactly
what sharing the code is meant to rule out. The browser layer (`syscall/js`: buttons, forms,
storage, fetch through `net/http`'s js transport) stays thin; everything decided is in packages that
build and test natively.

### 5. One readiness rule, fed by different readers

The rule becomes a function of facts: the manifests, each client ID, the keys found per label and
whether one has an enabled version, giving per App what is wrong and per module whether Plan leaves
it out. `stage plan` feeds it from the checkout and `gcloud`, the console from GitHub's contents API
and Google's REST APIs. Installation and App-existence checks are the console's only (Plan can't see
them), as is the "Apply would stop" list. The console reads the client IDs on `main`, live, since
that is what the next Plan reads; the manifests are built into the page, so the console shown is
the one Apply last deployed.

The console App's readiness: its manifest, its client ID, and the secret
`console-github-client-secret` having an enabled version, read by name (the readers' grant is on
that secret only, so they can't list the project's secrets). It is not one of stage 2's Apps:
`internal/stage`'s roles stay `readonly`, `repos`, `labels`, `planning`.

### 6. Sign-in and tokens

- **Google:** Google Identity Services' token client (a popup; the token comes back by
  `postMessage`, never in an address), with scope `cloud-platform.read-only` if KMS and Secret
  Manager listings accept it, else `cloud-platform`; the reads are bounded by the readers' grants.
  Its client ID (public) is in `config/gcp/org.yaml` with the readers' group, built into the page.
  Until it is set, Google checks show as unknown, "Google sign-in isn't set up". Google's script is
  the one outside script the page loads; a Content-Security-Policy allows only it and the APIs.
- **GitHub:** the authorization-code flow with PKCE and a `state`: the page sends the browser to
  GitHub, which returns a code to the page, which posts code and verifier to the exchange
  (same origin). The exchange swaps them using the client secret, reads `GET /user` with the new
  token, revokes it (`DELETE /applications/{client_id}/token`) if the user isn't the approver, and
  returns the access token and its expiry, never the refresh token.
- **Storage:** session storage, recommended. Create and GitHub sign-in leave the page and come back;
  memory alone would lose the tokens on each round trip, and Google's popup needs a fresh tap after
  every reload. Session storage is per tab and per origin (Decision 1), gone when the tab closes, and
  cleared on sign-out and expiry; never local storage or a cookie.
- **Approval:** the dispatch is made with the approver's token, so `actor_id` is the approver's and
  Google's `attribute.approved` holds as for a run started by hand; a re-run stays unapproved.

### 7. The exchange's secret

Cloud Run mounts the secret's latest version as a file, read for each exchange, so a new version
from the App import is used without a new deployment. The exchange holds no other credential: it
makes no Google call itself.

### 8. The console image

A reproducible image, built from the checkout by a Go program (standard library only) in Plan and
Apply before the Google sign-in, as `build-provider` is: the page (wasm, `wasm_exec.js`, HTML) and
the service's binary (`-trimpath -buildvcs=false`, `CGO_ENABLED=0`) laid into a single layer with
fixed owners, modes and times, on no base image, plus a CA bundle committed with its SHA-256 (the
service calls `github.com` and `api.github.com`; a bundle copied from the runner would change the
digest with the runner image). The digest reaches stage 0 as its `console_image` setting through the
stage's settings, like the other settings, so a caller's `TF_VAR_` can't replace it. Apply pushes the
image (registry API, `bootstrap-rw`'s token) after the plans agree and before `tofu apply`, only for
stage 0. Alternatives: Cloud Functions from a source archive, rejected: Google builds it (Cloud
Build, its own identity), so the plan can't name the code that runs; a public registry, rejected:
tackler is private, and Cloud Run pulls from Artifact Registry.

### 9. The `PUT` list

`tests/behaviour/object-writes/` reads every `PUT` it finds in Go code with its path, and allows one
only when the path is one literal on the spec's list (`/user/installations/%d/repositories/%d` or
its equivalent); a path it can't read stops the check. Workflows and actions stay with no `PUT`.

### 10. Tests

The console's logic is tested natively (`package x_test`) against httptest fakes: the fake GitHub
API grows Apps by slug, organization installations with their repositories, the contents of a file
on `main`, workflow dispatch, `PUT` of an installation's repository, and GitHub's sign-in and token
revocation endpoints; a new fake Google API serves Cloud KMS keys and versions and Secret Manager
versions, with refusals. Behaviour tests call the console's entry point with base URLs and a
stand-in storage, and the exchange's handler in-process. "The console and Plan agree" runs both on
one fixture. CI builds the page for `js/wasm` so the browser layer compiles; the DOM itself is kept
too thin to need tests.

## Risks / Trade-offs

- [`GET /apps/{slug}` may refuse a private App to a user token] → the console falls back to the
  installation list (an installed App exists, with its slug and the permissions it asks) and shows
  an uninstalled App's existence as unknown with GitHub's message, never as ready.
- [The console App on all repositories, `actions: write`] → no private key, so only the approver's
  own sign-in can use it, bounded by the approver's rights; if GitHub allows the checks with fewer
  repositories, the installation shrinks to tackler.
- [A public Cloud Run service in the seed project] → one handler for one path, its own identity
  with one grant, no other public object (stage test). Owner may choose its own project
  (Decision 3).
- [Google's script on the page] → Google already issues the token; CSP limits scripts to it.
- [The code travels as a workflow input] → as today, visible to the repository's readers in the
  run's event; it is single-use and redeemed within minutes.
- [The page's size] → loaded once per version, compressed.
- [Two stage 0 applies at first] → the Google client needs the console's origin, which exists only
  after the first apply; the client ID then goes into the config, and a second apply rebuilds the
  page with it. The console works for GitHub in between.

## Migration Plan

1. Merge; Plan stops at stage 0 (new APIs, account, repository, service, secret, grants; new
   `bootstrap-rw` roles). Apply stage 0: the image is pushed and the console is up, GitHub sign-in
   not yet possible.
2. Owner steps 2–3 of proposal.md: Google consent screen and OAuth client (its client ID committed),
   then Create, import (by hand, once) and install `t49-tackler-console`; commit its client ID.
3. Plan and Apply stage 0 again (page with the Google client ID). From here the console drives the
   other Apps.
4. Rollback: removing the console objects from stage 0 removes the service; the secret and the App
   can be deleted by hand. Plan and Apply don't depend on the console.

## Open Questions

- Whether `cloud-platform.read-only` suffices for the listings (else `cloud-platform`); either way
  the readers' grants bound the reads.
- Whether loom's bootstrap page should then redirect to the console (a loom change).
