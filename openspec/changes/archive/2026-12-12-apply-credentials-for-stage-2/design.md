# Design

## Context

What exists on this branch (motivation: proposal.md, Why):
- `stage apply <stage>` (`internal/stage/apply.go`, change 4): checks, the `-rw` token by
  impersonation, the state generation, `tofu show -json plan.tfplan` (the approved plan),
  `tofu plan -out=fresh.tfplan` against the live objects, `stage.ComparePlans`, `tofu apply
  fresh.tfplan`, the run page sections. `stage apply 2-workloads` stops before any call
  ("can't be applied yet", change 4's Decision 9).
- `TofuEnvironment(env, token, key)` (`internal/stage/env.go`) drops `TF_VAR_token_*`,
  `GANDI_*`, `GITHUB_TOKEN`, `GH_TOKEN` and other credentials, and sets the placeholders
  `TF_VAR_token_repos`, `TF_VAR_token_labels`, `TF_VAR_token_planning` and `TF_VAR_token_gandi`
  to `none`.
- `stage.Modules(showJSON)` (`internal/stage/modules.go`) lists the top-level modules a plan
  changes; `stage plan-run` seals that list in the record and `plan-id open` reports it as the
  output `modules`, which `apply.yaml` does not pass on.
- Test support: `fakecli` (argv rules, `Answer.Files` relative to the working directory),
  `githubapi` (workflow runs, roles), `tofuplan` (module addresses supported), `clitest`.
- No `tofu/` and no `config/` on this branch yet: the behaviour tests make the stage directory
  and the config files themselves, and the stages' OpenTofu code comes with later changes.

What main does (`origin/main`, read for names and tested behaviour): composite actions
`mint-app-token` (finds the App's key by label `tackler-role=app-<role>`, builds an RS256 JWT
with `iss` = client ID, `iat` = now − 60, `exp` = now + 540, has `gcloud kms asymmetric-sign`
sign it, then `GET /orgs/<owner>/installation` and `POST
/app/installations/<id>/access_tokens` with the permissions), `mint-read-only-tokens` (one
readonly-App token per module, narrowed to that module's read permissions, planning included,
plus `gandi-read`), `fetch-gandi-token` (`gcloud secrets versions access latest`), and
`revoke-app-tokens` (`DELETE /installation/token`, a warning when it fails), all wired into
`apply.yaml` with `if:` conditions. Module Apps: manifests `config/github/apps/<role>.json`,
client IDs `config/github/apps/<role>.client-id`, key versions `<MODULE>_KEY_VERSION` (default
1). Unchanged modules got `none` at apply.

## Goals / Non-Goals

**Goals:**
- Every credential decision (which module gets what, when, from which App, with which
  permissions, and revoking) is in `stage apply`, reached by behaviour tests; `apply.yaml`
  gains one setting and no step or condition.
- Write access exists only between "the plans agree" and the end of the run.
- Unit tests pin the mechanics of Decisions 5 to 9.

**Non-Goals:**
- The Google grants this relies on (environment `apply` may sign with the App keys and read
  both Gandi secrets): stage 0's code, change 5.
- The stage 2 OpenTofu code (`tofu/2-workloads/`, its ephemeral `token_<module>` variables and
  aliased providers): a later change; this one relies on main's shape of it (Decision 4).
- Importing App keys (`app-import.yaml`) and the App bootstrap page.
- Revoking tokens of a cancelled run (Risks).

## Decisions

### 1. Conventions of the stage 2 scenarios

The spec's scenarios use the conventions below; they are added to the Purpose of
`openspec/specs/stage-apply/spec.md` when the change is archived (tasks.md, Workflow
follow-up), since a delta spec carries requirements only.

"A valid stage 2 apply" is `stage apply 2-workloads`, made as a valid apply but for stage
`2-workloads`: started in a directory that holds `tofu/2-workloads/` (a `main.tf` and the files
`plan-id open` lays there) and `config/github/apps/` with main's App manifests `readonly.json`,
`repos.json`, `labels.json` and `planning.json` and, beside each, its client ID
`<role>.client-id` holding `Iv-<role>`; with the valid apply's settings and
`STATE_KEY_2_WORKLOADS=…/key-2`, `PLANNED_GENERATION=1700000000000003`,
`KEYRING=projects/example-seed/locations/europe-north1/keyRings/example-ring`,
`GITHUB_REPOSITORY_OWNER=tunnel49` and `GITHUB_API_URL` naming the fake GitHub API. In it the
read-write access of `tackler-workloads-rw@example-seed.iam.gserviceaccount.com` gives
`ya29.token-rw`; the state object's generation is `1700000000000003`; the key ring holds, for
each App role `readonly`, `repos`, `labels` and `planning`, one key labelled
`tackler-role=app-<role>`, with which Cloud KMS signs; the fake GitHub API has each App
`tunnel49-tackler-<role>` installed on `tunnel49`, accepts an App's login only when Cloud KMS
signed it with that App's key, and makes a token only for permissions the App has; Secret
Manager in `example-seed` holds `example-gandi-read` in `gandi-read` and `example-gandi-write`
in `gandi-write`; and the approved plan and the new plan both update
`module.labels.github_issue_label.bug` (its `color`) and `module.dns.gandi_livedns_record.www`
(its `values`), so the approved plan changes the modules `dns` and `labels`. "A read token for
`<module>`" is a token the fake GitHub API made for `tunnel49-tackler-readonly` with exactly the
permissions of `<module>`'s manifest, each as `read`; "a write token for `<module>`" is one it
made for `tunnel49-tackler-<module>` with exactly that manifest's permissions. "The module
credentials" are every token the run made and the two Gandi tokens. A module's credential
"reaches OpenTofu as its token" when OpenTofu gets it as that module's token (for `dns`, as the
Gandi token).

### 2. `stage apply` obtains, scopes and revokes every credential itself

**Chosen:** the credentials are obtained in `stage apply 2-workloads` (Go, standard library),
with the job's single Google sign-in that `apply.yaml` already makes. The workflow gets one more
setting (`KEYRING`) and nothing else: no mint step, no `if:`, no token in `env:`.

**Alternatives rejected:**
- Main's composite actions (`mint-app-token`, `mint-read-only-tokens`, `fetch-gandi-token`,
  `revoke-app-tokens`) wired with `if: contains(fromJSON(steps.plan.outputs.modules), …)`: the
  decision would live in workflow conditions that no behaviour test reaches (owner's rule), and
  write tokens would exist before the comparison.
- A separate command (`app-token mint`) run by workflow steps: still needs a step per module and
  a condition or an empty-token convention, and hands tokens between steps through outputs.

### 3. Which modules get write access: from the approved plan itself

**Chosen:** `stage apply` runs `stage.Modules` on the approved plan's JSON (`tofu show -json
plan.tfplan`, which it already reads for the comparison) and gives write access to the modules
in that list that have a credential (Decision 4). The approved plan is the sealed plan the
approver read; its bytes are covered by the plan ID, and `plan-run` sealed the record's
`modules` from the very same document by the same function, so the two lists are the same for
any plan `plan-id open` accepted. No setting, argument or environment variable is read for it,
so nothing typed (the plan ID is the only input), set or inherited can widen it.

**Alternatives rejected:**
- Passing `plan-id open`'s output `modules` to `stage apply` through `env:` (as
  `PLANNED_GENERATION` is): it would then be a setting, which is what point 4 of the request
  rules out, and a behaviour test could only check the workflow's wiring.
- Having `plan-id open` place the record in `tofu/<stage>/`: changes `plan-id`'s "nothing else
  is placed" for the same answer.

### 4. Modules, Apps and token inputs

Fixed in `internal/stage` (main's names):

| Module | Read credential (new plan) | Write credential (apply, when changed) | OpenTofu input |
|---|---|---|---|
| `repos` | readonly App, read half of `repos.json` | App `tunnel49-tackler-repos`, `repos.json`'s permissions | `TF_VAR_token_repos` |
| `labels` | readonly App, read half of `labels.json` | App `tunnel49-tackler-labels`, `labels.json`'s permissions | `TF_VAR_token_labels` |
| `planning` | readonly App, read half of `planning.json` | App `tunnel49-tackler-planning`, `planning.json`'s permissions | `TF_VAR_token_planning` |
| `dns` | secret `gandi-read` | secret `gandi-write` | `TF_VAR_token_gandi` |

Any other module (`unit`, and `org` until it gets a row) needs no GitHub or Gandi credential and
gets none; a changed module without a row gets no write access. Permissions come from each
manifest's `default_permissions`; "the read half" maps every value to `read` (so `repos`
reads with `administration: read, metadata: read`, `labels` with `issues: read, metadata:
read`, `planning` with `issue_types: read, organization_projects: read, metadata: read`). The
write token asks for exactly the manifest's permissions. The readonly App's manifest holds all
of them as `read`. Tokens are not narrowed to repositories (main's behaviour; whether a token
covers a repository created earlier in the same apply stays main's open point).

The stage 2 code is expected to keep main's shape: one aliased provider per module fed by its
own **ephemeral** variable `token_<module>` (`token_gandi` for `dns`), no default provider. That
is what keeps a token to its own module inside OpenTofu and out of the saved plan and the state,
and what lets the apply take other values than the plan (Decision 5).

### 5. When each credential exists (write access only after the plans agree)

Order for stage `2-workloads`, extending change 4's Decision 4 (steps 1 to 3 unchanged):

1. `-rw` token; 2. state generation; 3. `tofu show -json plan.tfplan` → the approved plan, and
   the write set W = `stage.Modules(approved)` ∩ {repos, labels, planning, dns}.
4. **Read credentials:** one login for the readonly App (Decision 6), then one token per
   GitHub module in the order `labels`, `planning`, `repos`; then `gandi-read`. Each is masked
   as soon as it exists.
5. `tofu plan … -out=fresh.tfplan` with the read credentials as every module's input.
6. `tofu show -json fresh.tfplan` (on exit 2) and the comparison; a difference stops here (no
   write credential was made).
7. **Write credentials**, only now: for each GitHub module in W (same order) one login for its
   own App and one token; then `gandi-write` if `dns` ∈ W. Each masked at once.
8. The run page section (Decision 9).
9. `tofu apply … fresh.tfplan` with the write credential for each module in W and the read
   credential for every other.
10. The "applied" section; revocation (Decision 8) on every path after step 4 began.

Only `tofu plan` and `tofu apply` get credentials; the `tofu show` calls get `none` for every
module (they read schemas, not GitHub). `TofuEnvironment` gets a credentials argument (module
input → value) that replaces the placeholder for those inputs; every other rule stays.

Why this works: the token variables are ephemeral, so OpenTofu stores none in `fresh.tfplan`
and requires them again at apply, where they may differ (main's design; its open point 2 for
Gandi). A changed module plans with its read token, which is all a plan needs.

**Alternatives rejected:** write tokens for W before the new plan (main's order, as the request
allows): write access would exist during a run that may then be refused.

### 6. App tokens: JWT signed by Cloud KMS

New package `internal/apptoken` (logic; no command of its own), used by `internal/stage`:

- **Key:** `gcloud kms keys list --project=<p> --location=<l> --keyring=<r>
  --filter=labels.tackler-role=app-<role> --format=value(name)` (`KEYRING` split into its
  parts); exactly one line, else "no key labelled …" or "<n> keys labelled …". Then `gcloud kms
  keys versions list --key=<key> --keyring=<r> --location=<l> --project=<p>
  --filter=state=ENABLED --format=value(name)`, and the highest version number is used.
- **Login (JWT):** header `{"alg":"RS256","typ":"JWT"}`, payload `{"iat":now−60,"exp":now+540,
  "iss":<client ID>}`, base64url without padding. The signing input is written to a file in a
  fresh `0700` temporary directory, removed afterwards; `gcloud kms asymmetric-sign --key=<key>
  --version=<v> --keyring=<r> --location=<l> --project=<p> --digest-algorithm=sha256
  --input-file=<in> --signature-file=<out>` (argument order fixed, so the fakes can match by
  prefix); the signature file is read and base64url-encoded. The JWT is masked
  (`::add-mask::`) before any request.
- **Token:** `GET <api>/orgs/<owner>/installation` with `Authorization: Bearer <jwt>` → `id`;
  `POST <api>/app/installations/<id>/access_tokens` with `{"permissions":{…}}` → `token`, and
  the answer's `permissions` must equal those asked (else refused, the token revoked). Headers
  `Accept: application/vnd.github+json`, `X-GitHub-Api-Version: 2022-11-28`; 30-second timeout;
  no redirect followed (as `planid`'s client). One login per App per run step (the readonly
  login serves its three tokens; a login lasts 9 minutes and is used at once).
- **Whose sign-in:** the KMS calls run with the job's own sign-in (`GcloudEnvironment`, no
  `--impersonate-service-account`), as on main, where the App keys are granted to the approved
  `apply` principal set, not to a service account.

No private key is ever fetched: the only KMS operations are `keys list`, `keys versions list`
and `asymmetric-sign`.

### 7. Gandi tokens

`gcloud secrets versions access latest --secret=gandi-read --project=<SEED_PROJECT>` (and
`gandi-write`), with the job's own sign-in. Stdout is the token (one trailing newline trimmed);
empty or a failure → can't get. Masked at once. `gandi-write` is read only in step 7 and only
when `dns` ∈ W. Gandi tokens are long-lived and are not revoked.

### 8. Revocation

Every token made is recorded with its module and kind as soon as GitHub returns it. A deferred
step, armed before the first token request, sends `DELETE <api>/installation/token` with
`Authorization: Bearer <token>` for each, once, whatever the outcome; 204 is success. Any other
answer or error writes `::warning::a GitHub token (module <m>, <read|write>) could not be
revoked; it expires within the hour` to stderr and does not change the exit code.

### 9. What is shown

- Stops, as one `::error::` line, never with a credential, a response body or gcloud's stderr:
  - `can't get read access for module <m>: <cause>` (before the new plan);
  - `can't get write access for module <m>: <cause>; nothing was applied to stage 2-workloads`.
  Causes, from a fixed list: `no key labelled tackler-role=app-<role> in <ring>`, `<n> keys
  labelled tackler-role=app-<role>`, `Cloud KMS did not sign for tunnel49-tackler-<role>`,
  `GitHub answered <status> for the installation of tunnel49-tackler-<role>`, `GitHub answered
  <status> for a token of tunnel49-tackler-<role>`, `GitHub gave other permissions than asked`,
  `the secret <name> can't be read`. A readonly-App failure before any token names the first
  module in order (`labels`).
- Run page, after step 7 and before `tofu apply`:

  ```text
  ## Stage 2-workloads: write access

  Write access: dns, labels
  Read access only: planning, repos
  ```

  Sorted lists, `none` when empty. Written only for stage 2. Then, as before, `## Stage
  2-workloads: applied` on success.

### 10. Settings and config for stage 2

Checked with the other settings, in the same message (change 4's Decision 3), only for
`2-workloads`: `KEYRING` (`^projects/[^/]+/locations/[^/]+/keyRings/[^/]+$`), `GITHUB_API_URL`
(as `planid`: an http or https URL), `GITHUB_REPOSITORY_OWNER` (a GitHub login), and for each
role `readonly`, `repos`, `labels`, `planning`: `config/github/apps/<role>.json` parses, has
`name` `tunnel49-tackler-<role>` and a non-empty `default_permissions` of `read`/`write` values,
and `config/github/apps/<role>.client-id` holds one token `^[A-Za-z0-9._-]{1,64}$` (trimmed).
All four Apps are checked even when a module is unchanged: a missing file is a setup error.
`apply.yaml` sets `KEYRING: ${{ vars.GCP_KMS_KEYRING }}` in the `stage apply` step;
`GITHUB_API_URL` and `GITHUB_REPOSITORY_OWNER` are the runner's own. This change adds main's
four manifests to `config/github/apps/` unchanged; the client IDs are added when the Apps are
imported (`app-import`, later).

### 11. Workflow `apply.yaml`

Unchanged steps, permissions and order. The `stage apply` step's `env:` gains `KEYRING`; the
header comment says that only `stage apply` obtains credentials, after the Google sign-in, from
Cloud KMS and Secret Manager (worded without "gandi", which the workflow test forbids). The job
token is not given to `stage apply`.

### 12. Test support and mechanics covered by unit tests

Test support (test code, standard library only, own unit tests):
- `githubapi`: `SetApp(App{Role, Name, ClientID, Owner, InstallationID, Permissions,
  Signature})`. A request's bearer JWT is accepted for an App when it has three base64url parts,
  header `alg` `RS256`, payload `iss` = its client ID and `exp − iat` ≤ 600, and its signature
  decodes to the App's `Signature` bytes (what the fake KMS writes for that App's key); else
  401. Serves `GET /orgs/{org}/installation`, `POST /app/installations/{id}/access_tokens`
  (201 with `token` `ghs_<role>_<n>`, `expires_at`, `permissions`; 422 when a permission is not
  the App's or above its level), `DELETE /installation/token` (204, recorded). `RefuseToken(app,
  permissions, status, body)` refuses one exact request; `FailRevoke(status)`. `Tokens()` lists
  each token made with its App, permissions, the key signature its login carried, and how many
  times it was revoked.
- `fakecli`: `Answer.ArgFiles` (argument prefix such as `--signature-file=` → content), written
  to the path that argument names, so the fake `gcloud kms asymmetric-sign` can answer with a
  signature per key (`sig-<key>`).
- A shared behaviour-test helper for "a valid stage 2 apply" (fakes, files, settings), in
  `tests/behaviour/stage/`.

Unit tests (red first, in the task of the scenario they serve):
- `internal/apptoken`: the JWT (header, claims, base64url, clock injected); the key and version
  calls and their argument order; one key / none / two; the highest enabled version; signing
  failure; the temporary input file's mode and removal; the installation and token requests
  (method, path, headers, body, timeout, no redirect) against an `httptest.Server`; permissions
  that differ from those asked; revocation requests and their failure; no body or token in an
  error.
- `internal/stage`: the module table and the read half; W from the approved plan, ignoring
  settings; the order of Decision 5 (no write credential before the comparison, `gandi-write`
  only for `dns` ∈ W); `TofuEnvironment` with credentials (each to its own input, `show` calls
  with placeholders, every dropped prefix still dropped); revocation armed on every path; the
  messages and the run page section; the stage 2 settings and config checks.

## Risks / Trade-offs

- [A cancelled or timed-out run is killed before it revokes] → its tokens expire within the
  hour; the next step could be catching SIGTERM (not done here).
- [Keys, signing and both secrets use the job's own sign-in] → the grants must name the
  approved `apply` principal set (change 5); with them missing, Apply stops naming the module.
- [The readonly App's login is made once for three tokens] → a login lasts 9 minutes and is
  used within seconds.
- [Write tokens are made after the new plan, which can take minutes] → each lasts one hour from
  then, enough for an apply bounded by the job's 30 minutes.
- [Planning's read token is narrowed, unlike main's design table] → if the provider needs more
  to read, the new plan fails with a provider error; the fallback is an un-narrowed readonly
  token for `planning` (one table row).
- [OpenTofu's stderr could quote a token in a diagnostic] → every credential is masked before
  OpenTofu runs, so the runner hides it in the log.
- [Tokens not narrowed to repositories] → as main; a token covers every repository the App is
  installed on.

## Migration Plan

Nothing live changes on this branch. At the cut-over, the Apps' client IDs go to
`config/github/apps/<role>.client-id`, and change 5's grants let environment `apply` sign with
the App keys and read `gandi-read` and `gandi-write`. Rollback: restore the stage 2 refusal
(one check) and drop `KEYRING` from `apply.yaml`.

## Open Questions

None blocks this change; each was decided so the rebuild could go on overnight, and each is to
be appended to `docs/owner-review.md` under "Change 4b" (tasks.md, last group).

1. **(decided, owner to review) Write access only after the plans agree** (Decision 5): changed
   modules plan with read tokens; write tokens and `gandi-write` exist only from "agree" to the
   end of the run. Alternative: main's order, write before the new plan.
2. **(decided, owner to review) The write set comes from the approved plan itself**
   (Decision 3), not from `plan-id open`'s `modules` output passed as a setting. The two are
   equal by construction.
3. **(decided, owner to review) Credentials are obtained by `stage apply`** (Decision 2); main's
   `mint-app-token`, `mint-read-only-tokens`, `fetch-gandi-token` and `revoke-app-tokens`
   actions are not carried over.
4. **(decided, owner to review) Planning's read token is narrowed** to the read half of its
   App (`issue_types`, `organization_projects`, `metadata`: read), as main's
   `mint-read-only-tokens` did, against main's design table ("readonly App unnarrowed").
5. **(decided, owner to review) Keys, signing and the Gandi secrets use the job's own
   sign-in**, not the `-rw` account (Decision 6): the grants go to the approved `apply`
   principal set, as on main.
6. **(decided, owner to review) The highest enabled key version signs**; no
   `<MODULE>_KEY_VERSION` variables (main's, default 1).
7. **(decided, owner to review) All four Apps' manifests and client IDs are required** for any
   stage 2 apply (Decision 10), and are read from `config/github/apps/` in the checkout.
8. **(decided, owner to review) Names:** setting `KEYRING` (main's), package
   `internal/apptoken`, run page heading `## Stage 2-workloads: write access` with lines
   `Write access:` and `Read access only:`, the messages and the warning of Decisions 8 and 9.
9. **(decided, owner to review) Tokens of a cancelled run are not revoked**; they expire within
   the hour (Risks).
10. **Still open from main, for the first real run:** whether a token made without naming
    repositories covers a repository created earlier in the same apply; whether GitHub accepts
    the client ID as the JWT's `iss` and the `issue_types` permission name; a saved plan applied
    with other values for the Gandi provider's ephemeral token.
