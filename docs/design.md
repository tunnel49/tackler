# tackler — tunnel49's GitHub setup as code

Status: draft, not applied (2026-12-11). Follows the probable choice in tunnel49/loom#137;
depends on tunnel49/loom#138 for the private repo.

A tackler is the mill hand who sets up and maintains the looms: here, the repo that sets up
and keeps tunnel49's GitHub settings and guardrails, separate from Loom itself (ADR 0010: a
separate component gets its own product name).

## At a glance

| Question | Answer |
|---|---|
| Engine | OpenTofu 1.12 (saved plans, ephemeral variables, state and plan encryption) |
| Provider | Our own, `tunnel49.local/tunnel49/tackler`, built from `provider/` in each run and loaded from a filesystem mirror. The only provider that talks to GitHub; no `gh` binary, no community GitHub provider |
| State | Cloud Storage bucket in `t49-seed` (europe-north1, versioned), object `tackler/default.tfstate`, written by OpenTofu in the apply job |
| Lock | The workflow's concurrency group, OpenTofu's lock in the bucket during Apply, plus two refusals: the state object changed since Plan, or OpenTofu's stale-plan check |
| Visibility | **Private repo, and encrypted state and plan anyway.** See below |
| Approval | One per run: only the apply job names a protected environment |
| Privilege | One App per module; Plan uses read-only tokens, Apply one write token per module the plan changes, minted after the approval |
| Keys | In Google Cloud KMS, never in GitHub and never on a runner: KMS signs each App's login JWT. Jobs reach KMS with GitHub's OIDC token (Workload Identity Federation), bound to their environment. No stored secrets |

## Visibility: private, and encrypted anyway

Recommendation: create `tunnel49/tackler` as a **private** repo and keep OpenTofu's state and
plan encryption on (it is enforced in `tofu/versions.tf`).

- Public is ruled out, not just discouraged. The plan artifact (downloadable
  by any signed-in user in a public repo) and the run logs would show the full setup, including
  values the plan can't read with a read-only token. Encryption would cover the plan file but not the plan text the run writes to its page, which is the point of the run page.
- Encryption still earns its place in a private repo. Loom's agent Apps (and the Claude GitHub
  App) are typically installed on all repositories with contents access, so they can read
  the plan artifact here. AES-GCM keeps state and plan unreadable to anyone without the KMS key,
  and it is authenticated: a state or plan changed without the key fails to decrypt instead of
  being applied.
- Cost: private repos use Actions minutes. A run is a few minutes (Go build, init, plan), well
  inside the free allowance.
- This needs ADR 0002 to allow private repos for content that must not be public (#138
  proposes exactly that). Until it is superseded, tackler is an exception to note there.

## Layout

```
.github/
  workflows/apply.yaml          Plan → one approval → Apply (the only privileged workflow)
  workflows/ci.yaml             provider tests, tofu fmt + validate, actionlint (no secrets)
  workflows/app-import.yaml     moves a new App's key into KMS (approval, then nothing stored)
  actions/encryption/           sets TF_ENCRYPTION with KMS key `state` (gcp_kms key provider)
  actions/app-token/            KMS signs the App JWT, GitHub returns a narrowed installation token
apps/<module>.json              App manifests, one per module + readonly (as loom's apps/)
apps/<module>.client-id         each App's client ID (not secret), added after app-import
config/*.yaml                   what to manage, as data: repos, labels, dns (edit these)
tofu/
  versions.tf                   provider source, gcs backend (bucket from the workflow), enforced encryption
  providers.tf                  one aliased provider configuration per module, no default one
  variables.tf                  owner + one ephemeral token variable per module
  main.tf                       reads config/, calls the modules with their own provider
  imports.tf                    import blocks to adopt what exists (first apply changes nothing)
  modules/<module>/             one module per App: repos, labels, planning
provider/                       the Go provider (Plugin Framework + go-github)
scripts/build-provider.sh       builds the provider into a filesystem mirror, sets TF_CLI_CONFIG_FILE
scripts/gcp-bootstrap.sh        one-time Google Cloud setup: identity pool, key ring, keys, bindings
docs/                           this file, bootstrap.md (from nothing to Tackler running)
```

## Modules and their Apps

Modules are split by GitHub permission, not by resource type: least privilege is about what a
token can do, and resources that need the same permission gain nothing from separate Apps.

| Module | Manages | Apply App | App permissions | Plan token (from `tunnel49-tackler-readonly`) |
|---|---|---|---|---|
| `repos` | repo creation and settings, merge settings, topics, template flag, issue-creation policy, rulesets, environments (protection, reviewers, branches) | `tunnel49-tackler-repos` | Administration: write | narrowed to Administration: read |
| `labels` | issue labels | `tunnel49-tackler-labels` | Issues: write | narrowed to Issues: read |
| `planning` | org issue types, the Loom Project, repos linked to it | `tunnel49-tackler-planning` | org Issue types: write, org Projects: write | readonly App unnarrowed (all reads; see Open points) |
| `org` (later, off) | org settings: repo creation by members, base permission, Actions policy | `tunnel49-tackler-org` | Organization administration: write | Organization administration: read |
| `dns` | DNS records of tunnel49.net in Gandi LiveDNS (community provider `go-gandi/gandi`) | no App: Gandi tokens from Secret Manager, `gandi-read` (plan) and `gandi-write` (apply) | restricted to tunnel49.net's DNS, 90-day expiry | `gandi-read` |
| state | the state bucket in `t49-seed` | environment `apply` (Workload Identity) | Storage object user, that bucket only | environment `plan`: Storage object viewer |

All Apps are installed on all repositories of `tunnel49` (repos the run creates must be covered
too), have Metadata: read, no webhooks, and are owned by the org. Names fit ADR 0006's rule
(`tunnel49-<product>-<role>`, at most 34 characters). Not managed at all: App creation and keys
(loom#135), secrets of any kind (they would land in state), org membership.

`org` stays out until it is needed: ADR 0006 keeps org settings manual, and an App with
Organization administration is the most powerful thing here. It is listed so the shape is
clear.

## One approval, tokens per module

GitHub asks for approval per job that names a protected environment, at the time that job is
reached. So "one approval" means exactly one such job. In `apply.yaml`:

1. **Plan** (environment `plan`: main only, no reviewer; may sign with KMS key `readonly`).
   Mints one read-only token per module from `tunnel49-tackler-readonly`, each asking only for
   the read half of that module's App. Runs `tofu plan -out`, writes `tofu show` to the run
   page, lists the modules with changes, and uploads the saved plan, the lock file and
   `tofu/.terraform` (which holds the provider binary it planned with) as a one-day artifact.
   No changes: Apply is skipped and nothing asks for approval.
2. **Apply** (environment `apply`: main only, required reviewer; may sign with the module
   keys). Waits for the owner's single tap while the plan is on the page. Only then does GitHub
   issue the job an OIDC token naming environment `apply`, which Google requires before it
   signs with a module key. The job mints a write token only for the modules the plan changes,
   each from that module's own App; the others get the value `none`. It runs
   `tofu apply plan.tfplan`, which writes the state to the bucket (failed applies included,
   because a partial apply has changed GitHub), then revokes the tokens.

How the tokens stay apart inside one job: each module has its own aliased provider
configuration (`providers.tf`) fed by its own variable (`token_<module>`). OpenTofu starts each
provider configuration as a separate plugin process, so the labels provider never holds the
repos token. There is no default provider configuration, so a resource that forgets its
module's provider fails validation instead of borrowing a token.

How Plan and Apply tokens differ:

| | Plan | Apply |
|---|---|---|
| App | `tunnel49-tackler-readonly`, one App | one App per module |
| Permissions | read only, narrowed per module | that module's write permissions, only for modules the plan changes |
| Minted | before any approval; KMS key `readonly` signs | after the approval; KMS key `<module>` signs |
| Environment | `plan`, no reviewer | `apply`, required reviewer |
| How OpenTofu gets it | ephemeral variable `token_<module>` | the same variables, new values |
| In the saved plan or state | never (ephemeral) | never (ephemeral) |
| Lifetime | 1 hour, revoked at job end | 1 hour, revoked at job end |

Ephemeral variables are what make this work: OpenTofu does not store them in the plan file, and
requires them again at apply, so the saved plan made with read tokens is applied with write
tokens. A non-ephemeral variable would be baked into the plan, and Apply would run with the
(expired, read-only) Plan tokens.

Alternatives considered:
- **A job per module, each in its own environment**: strongest separation (no job holds two
  keys), but GitHub asks once per environment, and later jobs ask again when reached: N taps.
- **A matrix of module jobs on one environment, one state per module**: could be approved
  together if they all wait at once, but modules depend on each other (labels need the repo the
  repos module creates), so they can't run in parallel, and separate states lose the graph.
- **One App with all permissions, narrowed tokens per module**: one key to set up, but a leaked
  key has every permission. Per-module Apps keep a leak to that module.

What the single job means: after approval, the apply job may sign with every module's key for
the rest of the job, though it never holds a key. A workflow on `main` that names the
environment can do the same once a run is approved, the boundary loom has today (ADR 0006).
Approve only runs you started.

## Acquiring write privileges: keys in Cloud KMS

Decided (2026-12-11): option D, Google Cloud KMS with Workload Identity Federation. Each App's
private key is imported into its own KMS key, which can sign but never be read out. A job
reaches KMS with GitHub's OIDC token, and Google's bindings name the job's environment, so the
`apply` keys can be used only by a job that has been approved. Nothing secret is stored in
GitHub. The alternatives below were weighed first.

The question was: environment secrets are already released only at approval, but they don't
keep the keys out of GitHub or off the runner.
Once a key reaches the runner, any code in the same job (an action, OpenTofu, a Go dependency
of the provider) could copy it, and an App key never expires.

Leak vectors on the runner, and what an action can do about each:

| Vector | Can an action close it? |
|---|---|
| Logs | Yes: `::add-mask::` every value before use; never echo |
| Environment | Yes: keep the key in the action's own process; never `GITHUB_ENV` or `env:` |
| Files, artifacts, caches | Yes: never write the key to disk; nothing to upload |
| Step outputs | Only tokens leave, by design, as step outputs; a job output holding a masked value is dropped, so tokens never leave the job |
| Other steps in the same job | **No.** Same user, passwordless sudo, shared process table: a background process started by an earlier step can read memory. Running the mint step first, before any other code executes, removes that window; later steps only ever see 1-hour tokens |
| The runner and the action's own code | Hosted runners are fresh VMs; pin the action and its dependencies by SHA and keep it self-contained (no downloads at run time) |

So a mint action can be made leak-proof for the key, given two rules: it is the first step that
runs code in the apply job, and the key never leaves its process. What it hands on are 1-hour
tokens, each requested with only its module's permissions (the access-token request names them).

Options for where the keys live:

| | Keys stored in GitHub | Key reaches the runner | Gate | Needs |
|---|---|---|---|---|
| A. Environment secrets (now) | yes | yes | environment approval | nothing |
| B. 1Password service account | no, but the account's token is stored instead | yes | environment approval | 1Password |
| C. 1Password Credential Broker (GitHub OIDC) | nothing stored | yes, briefly, in the mint step | approval; the broker's trust policy names repo `tunnel49/tackler` and environment `apply`, so an unapproved job can't get the keys | 1Password Business (public preview since July 2026) |
| D. Cloud KMS + GitHub OIDC | nothing stored | **never**: KMS signs the App's JWT, the key can't be exported | approval; the cloud role's condition names environment `apply` | a cloud account, one KMS key per App (about $1 a month each) |
| E. octo-sts | no App keys of ours at all | n/a | OIDC trust policy per module in the repo | a third-party App with broad org permissions, or hosting it ourselves |

| F. YubiKey holds the App keys (PIV) | nothing stored | never: the YubiKey signs | the signing itself | a computer: a cloud runner can't reach the key, and a phone browser can't sign an App's JWT with it (WebAuthn signs only its own challenge format) |
| G. YubiKey approves, keys in KMS (D plus a hardware tap) | nothing stored | never | a WebAuthn tap over a hash of the exact plan, checked by a small broker together with OIDC | D, plus a broker (for example a serverless function) and an approval page |

YubiKey on a phone: a YubiKey 5 NFC (tap on the back of the phone) or 5C (USB-C) works for
WebAuthn in the phone's browser, so G's approval would be: open the link on the run page, tap
the key, and Apply continues. That approval is bound to the plan, which GitHub's Approve button
is not. Without building G, a YubiKey still strengthens A to D cheaply: make it (or a passkey)
the only way to sign in to the GitHub account that approves.

D was chosen because it is the only option where a compromised step can't take a key at all;
the worst case is one run's narrowed tokens for an hour. How it is built:

- `scripts/gcp-bootstrap.sh` (once, in Cloud Shell): Workload Identity pool `github` with
  provider `tackler`, which accepts only `tunnel49/tackler` on `main`; key ring `tackler` with
  import-only signing keys `readonly`, `repos`, `labels`, `planning` and the symmetric key
  `state`; bindings straight to environments, no service account: `plan` may sign with
  `readonly`, `apply` with the module keys, both may use `state`, and `app-import` may only
  import keys (custom role `tacklerKeyImporter`).
- `.github/actions/app-token`: builds the App's JWT, has KMS sign it (`gcloud kms
  asymmetric-sign`), and trades it for an installation token that asks only for the given
  permissions. Tokens are masked and revoked at the end of the job.
- `.github/workflows/app-import.yaml`: converts the one-time code from the App bootstrap page,
  imports the key into KMS and deletes it from the runner. The key is never stored in GitHub.
- Cost: about $0.30 a month for five software keys at $0.06 each
  ([Cloud KMS pricing](https://cloud.google.com/kms/pricing)); signing is $0.03 per 10,000.
- A YubiKey tap over the plan (option G) can be added later as a second check before signing.

## Google Cloud and Gandi

tunnel49's Google Cloud is an organization (Cloud Identity Free on tunnel49.net) in which weave
is one isolated unit, the first of possibly several. All of it stays in EU locations.

**Scope: one Tackler for all of tunnel49, for now.** This repo and its one state cover
everything: GitHub, DNS at Gandi, the Google organization and folders, and the weave unit.
It is split only if more units come and a split pays off. The boundaries are kept so that a
split is moving state, not rewriting: one module per App or service account, one aliased
provider per module, no references between modules except through config, and unit modules
(`unit-<name>`) that touch only their own folder. Splitting a unit out is then a new root for
its module plus `tofu state mv` (or `removed`/`import` blocks) for its resources. The one
separate root from the start is `tofu/seed/`: it holds the identity pool, keys and bucket that
Tackler itself runs on, so an ordinary run can't lock Tackler out.

```
organization tunnel49.net        org policies: no service-account keys, EU locations only
├── foundation/                  shared by every unit; changed only through Tackler's seed root
│   └── t49-seed                 identity pool for GitHub, KMS (europe-north1), Gandi secrets,
│                                Tackler's service accounts
└── weave/                       the first unit (Loom's cloud parts); its service accounts act only inside it
    └── t49-weave-<name>         one project per need, created when one comes up (none yet)
```

- **Foundation vs units.** Tackler manages the whole organization, so it lives in `foundation`,
  not in `weave`. A unit's service accounts (`tackler-<unit>-ro` / `-rw`) get roles only on their
  unit's folder; a unit can't see or change `foundation` or another unit. Projects are named
  `t49-<unit>-<name>`. Every unit shares the one billing account, with a budget per project.
- **Google modules.** Like the GitHub ones, one identity per module: a read-only service account
  that environment `plan` may impersonate and a read-write one for `apply`, never a key.
  `seed` (the root of trust, its own OpenTofu root so an ordinary run can't touch it), `gcp-org`
  (unit folders, org policies), then one module per unit. Google uses the standard `google`
  provider; GitHub stays with ours (loom#137).
- **Bootstrap.** `scripts/gcp-bootstrap.sh` creates the root of trust by hand once; Tackler's
  seed root then imports it, and its first plan must show only imports. Procedure:
  docs/bootstrap.md. Compared with Google's FAST landing zone: same shape in small (seed ≈
  FAST's IaC core project, unit folders ≈ its resource-management branches), with one state
  bucket and one approval instead of FAST's per-stage buckets and approvals.
- **Gandi** has no short-lived credentials. Its two personal access tokens, restricted to
  tunnel49.net's DNS and expiring after 90 days, are the one long-lived credential. They live
  in Secret Manager in `t49-seed`: `gandi-read` readable only by environment `plan`,
  `gandi-write` only by `apply`, and Apply reads it only when the plan changes the `dns` module.
  If Gandi has no read-only DNS permission, the plan's token can also write; it stays limited
  to main, the domain's DNS and 90 days.

## State in a Cloud Storage bucket

- Bucket `<seed project>-tackler-state` in `t49-seed`, europe-north1 (the org policy allows EU
  locations only), created by `scripts/gcp-bootstrap.sh`: uniform access, public access
  prevented, object versioning on. OpenTofu's `gcs` backend writes `tackler/default.tfstate`,
  encrypted with KMS key `state` before it leaves the runner.
- Who: environment `plan` may read objects (Storage object viewer), `apply` may read, write
  and delete them (Storage object user, which covers the lock file). Both on that bucket only,
  through Workload Identity, like the KMS keys. No GitHub token touches the state.
- Why not the orphan branch it started on: real locking, versions kept by Google rather than
  commits, per-environment access instead of `contents: write` on the repo, and the state out
  of reach of every App installed on this repo. Cost: a few KB of Standard storage plus a few
  hundred operations a month, a fraction of a cent.
- Locking, four layers:
  1. `concurrency: tackler-state` at workflow level, so plan and apply of one run are never
     interleaved with another run's. GitHub keeps one run waiting and cancels an older waiting
     one, which is fine: a newer run plans from newer config.
  2. Apply takes OpenTofu's lock in the bucket (`tackler/default.tflock`). Plan runs with
     `-lock=false`, because it may only read.
  3. Apply records the state object's generation Plan read and refuses if it changed.
  4. OpenTofu refuses a saved plan whose state lineage or serial no longer match.
- Recovery: restore an older version of the object (Console → the bucket → Version history).
  A destroyed `state` KMS key loses the state, not GitHub's settings: rebuild it with import
  blocks (`tofu/imports.tf`).

## Encryption

- Method AES-GCM; the data key comes from KMS key `state` through OpenTofu's `gcp_kms` key
  provider. Only environments `plan` and `apply` may use that key. No passphrase exists.
- `TF_ENCRYPTION` is set by `.github/actions/encryption`; the code sets `enforced = true` for
  state and plan, so a run without KMS access stops instead of writing plaintext.
- Rotation: KMS rotates `state` itself (add a rotation period); old versions stay to decrypt.

## The provider

- Opinionated resources for what tunnel49 uses, not a mirror of the API: `tackler_label` (done,
  the pattern), then `tackler_repo` (settings, merge settings, topics, template flag, GraphQL
  issue-creation policy), `tackler_ruleset`, `tackler_environment`, `tackler_issue_type`,
  `tackler_project` (with linked repos).
- Direct API calls: go-github for REST, githubv4 for GraphQL, with the token of the provider
  configuration it was given.
- Built in every run (`scripts/build-provider.sh`) into a packed filesystem mirror; Plan hands
  the installed binary to Apply in the artifact, so Apply runs the binary that made the plan.
- Values the read-only token can't see (a repo's merge settings, a ruleset's bypass list; loom
  #85): the provider keeps the value from state during Plan instead of reporting drift, and
  writes them whenever it updates the resource. So Plan compares those against state, not live
  GitHub. A drift check with write tokens would need an approval; left as an open point.
- Tests: Go tests against a fake API server (`httptest`), the counterpart of loom's fake `gh`.

## Migration from loom's repo-setup and planning

Nothing changes in loom until tackler proves itself.

1. First apply: only `config/labels.yaml`'s smoke label on tackler itself. It exercises every
   step (tokens, plan, approval, apply, state write) without touching what repo-setup manages.
2. Per resource kind, as the provider gains it: add import blocks for what exists (plan shows
   only imports, no changes), apply, then remove that part from `scripts/repo-setup.sh` or
   `scripts/planning.sh` in a loom PR. One owner per object at any time.
3. When nothing is left, retire the repo-setup and planning flows and their Apps (repo-create
   stays until `tackler_repo` creates repos).

## Open points for the first runs

Verified: the provider builds and its tests pass (Go 1.25, Plugin Framework 1.19, go-github
v76); the workflows pass actionlint 1.7.12; ci runs OpenTofu 1.12.6 `fmt -check` and
`validate` on `tofu/` and passes. Not run yet:

1. A plan and apply end to end (needs the Apps and Google Cloud).
2. A saved plan applied with different values for its ephemeral token variables. The OpenTofu
   docs say ephemeral variables must be given again at apply; the first real run confirms the
   provider is then configured with the apply token.
3. `encryption` blocks with only `enforced` in code and the rest from `TF_ENCRYPTION`.
4. `tofu/.terraform` handed over as an artifact: file modes (the job runs `chmod`) and the
   lock file's hash for the locally built provider.
5. The org `issue_types` permission name in the access-token request (the planning tokens ask
   for it by that name).
6. Whether a token minted without `repositories:` covers a repo created later in the same
   apply (repos module creates, labels module labels it).
7. Version pins: OpenTofu 1.12.6, `opentofu/setup-opentofu@v1`, `actions/upload-artifact@v5`,
   `actions/download-artifact@v5`. Pin actions to commit SHAs once settled.
8. Plan on PRs: the identity pool trusts only `main`, so a PR shows only validate.
9. Key import: `gcloud kms keys versions import` with a GitHub App's PEM converted to PKCS#8
   DER (app-import), and the custom role's permissions being enough.
10. Signing: `gcloud kms asymmetric-sign` with Workload Identity credentials and no service
    account (direct resource access), and GitHub accepting the client ID as the JWT's `iss`.
11. The App bootstrap page is in loom (Pages can't serve a private repo): it needs to offer
    tackler's manifests and send the code to tackler's app-import.
12. Gandi: whether a read-only DNS permission exists for `gandi-read`, and the OpenTofu
    registry serving `go-gandi/gandi`.
13. The `gcs` backend with Workload Identity credentials from `google-github-actions/auth`, and
    a saved plan applied after `tofu/.terraform` (holding the backend settings) moved jobs.
