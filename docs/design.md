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
| Provider | Our own, `tunnel49.local/tackler/github`, built from `cmd/terraform-provider-github` in each run and loaded from a filesystem mirror. The only provider that talks to GitHub; no `gh` binary, no community GitHub provider |
| Roots | Three, FAST's stages in small: `0-bootstrap` (root of trust, org baseline), `1-resman` (unit folders), `2-workloads` (GitHub, Gandi, unit projects). Planned together, applied in order by one approved run |
| State | One Cloud Storage bucket in `t49-seed` (europe-north1, versioned), one prefix and one KMS key per root, written by OpenTofu in the apply job |
| Plan, drift, apply | Plan against the state only and seal the plans (plan ID); the approver's own Apply run with that ID first runs a refresh-only check that stops on any drift, then applies exactly the sealed plans. Daily drift check between runs |
| Lock | The workflow's concurrency group, OpenTofu's lock per root during Apply, plus two refusals: a root's state changed since Plan, or OpenTofu's stale-plan check |
| Visibility | **Private repo, and encrypted state and plan anyway.** See below |
| Approval | One per run: only the apply job names a protected environment |
| Privilege | One App per module; Plan uses read-only tokens, Apply one write token per module the plan changes, minted in the approved run |
| Keys | In Google Cloud KMS, never in GitHub and never on a runner: KMS signs each App's login JWT. Jobs reach KMS with GitHub's OIDC token (Workload Identity Federation), bound to their environment. No stored secrets |

## Visibility: private, and encrypted anyway

Recommendation: create `tunnel49/tackler` as a **private** repo and keep OpenTofu's state and
plan encryption on (it is enforced in each root's `versions.tf`).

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
  workflows/plan.yaml           Plan (state only), sealed with a plan ID; on merge or by hand
  workflows/apply.yaml          the approver starts it with a plan ID → drift check → Apply (the only privileged workflow)
  workflows/drift.yaml          daily read-only drift check, keeps the tackler:drift issue
  workflows/ci.yaml             provider tests, tofu fmt + validate, actionlint (no secrets)
  workflows/app-import.yaml     moves a new App's key into KMS (the approver's own run; nothing stored)
  actions/install-toolchain/    Go and OpenTofu at pinned versions, checked against pinned SHA-256s
  actions/require-operator/     stops the job unless the actor is Admin or Maintain (vendored from loom)
  actions/mint-app-token/       KMS signs the App JWT, GitHub returns a narrowed installation token
  actions/mint-read-only-tokens/  root 2's read-only credentials (readonly App tokens, gandi-read)
  actions/fetch-gandi-token/    reads a Gandi token from Secret Manager
  actions/revoke-app-tokens/    revokes the run's installation tokens when the job ends
config/                         what to manage, as data, by system (edit these)
  github/repos.yaml, labels.yaml  repositories and their labels (root 2)
  github/apps/<module>.json     GitHub App manifests, one per module + readonly (as loom's apps/),
                                and <module>.client-id beside each (not secret), after app-import
  gandi/dns.yaml                DNS records at Gandi (root 2)
  gcp/org.yaml                  organization baseline: policies, roots' roles, groups, contacts (root 0)
  gcp/units.yaml                units: a folder each (root 1) and their projects (root 2)
tofu/
  0-bootstrap/                  root 0: t49-seed (identity pool, keys, bucket, secrets, every
                                root's service accounts), t49-logs, org policies, groups, contacts
  1-resman/                     root 1: a folder per unit under `units`, root 2's roles there
  2-workloads/                  root 2: GitHub and Gandi modules, unit projects
    versions.tf                 provider sources, gcs backend, enforced encryption
    providers.tf                one aliased provider configuration per GitHub module, no default one
    variables.tf                owner + one ephemeral token variable per module
    main.tf                     reads config/, calls the modules with their own provider
    imports.tf                  import blocks to adopt what exists (first apply changes nothing)
    modules/<module>/           repos, labels, planning (one per App), dns, unit
go.mod                          one Go module; Go pinned by its toolchain line
cmd/                            Tackler's Go commands (no bash), tested with go test
  terraform-provider-github/    the GitHub provider, tunnel49.local/tackler/github (only code with dependencies)
  root/                         plans, checks for drift or applies one root as its own service account
  drift-issue/                  opens, updates or closes the tackler:drift issue
  build-provider/               builds the provider into a filesystem mirror, sets TF_CLI_CONFIG_FILE
  gcp-bootstrap/                one-time Google Cloud start, one stdlib-only file for Cloud Shell
  build-site/                   writes site/apps/index.html (the App bootstrap page) from the manifests
site/apps/index.html            the App bootstrap page, generated; served from tunnel49/tackler-pages
internal/
  githubprovider/               the provider's resources (Plugin Framework + go-github); its
                                behaviour tests are in tests/behaviour/terraform-provider-github
  root/ drift/ providerbuild/   the logic behind the commands, standard library only
  run/                          the command runner and its in-process fake (unit tests)
  testsupport/                  for behaviour tests: fakecli (a fake gcloud/tofu/gh executable),
                                clitest (runs built commands against it), githubapi (fake API)
  stdlib/                       checks that the tools import only the standard library
tests/behaviour/<command>/      behaviour tests: run the built command only (fakes in internal/testsupport)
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
| state | the state bucket in `t49-seed` | each root's `-rw` service account | Storage object user, its own prefix only | the root's `-ro`: Storage object viewer, its own prefix |

All Apps are installed on all repositories of `tunnel49` (repos the run creates must be covered
too), have Metadata: read, no webhooks, and are owned by the org. Names fit ADR 0006's rule
(`tunnel49-<product>-<role>`, at most 34 characters). Not managed at all: App creation and keys
(loom#135), secrets of any kind (they would land in state), org membership.

`org` stays out until it is needed: ADR 0006 keeps org settings manual, and an App with
Organization administration is the most powerful thing here. It is listed so the shape is
clear.

## Plan, drift and apply

Decided (2026-12-11): three stages by default. Plan reads only the state; the live objects are
compared at the start of Apply, read-only, and any drift stops the run before anything is written.

| Stage | When | Identity | Reads | Writes |
|---|---|---|---|---|
| 1. Plan (`tofu plan -refresh=false`) | `plan.yaml` | each root's `-ro`; readonly App tokens; `gandi-read` | the state (and data sources, see below) | nothing; the saved plan goes to Apply |
| 2. Drift (`tofu plan -refresh-only -detailed-exitcode`) | first in `apply.yaml`, for every root about to be applied, before any is | each root's `-rw`; readonly App tokens; `gandi-read` | the state and the live objects | nothing (no lock, the plan is thrown away) |
| 3. Apply (`tofu apply plan.tfplan`) | only if no root drifted | each root's `-rw`; module App write tokens; `gandi-write` | the state | the objects in the plan, and the state |

**Different roles for plan and apply, per provider.** OpenTofu stores most provider settings in
a saved plan, which is why using another role at apply is usually hard. Tackler passes every
credential where the plan can't keep it:
- Google (the `google` provider, the `gcs` backend, `gcp_kms` for encryption): an access token
  in the environment variable `GOOGLE_OAUTH_ACCESS_TOKEN`, which `cmd/root` mints per
  stage by impersonating `-ro` or `-rw`. Environment variables are never saved in a plan, and
  the provider blocks carry no credentials, so Apply configures the providers with its own token.
- GitHub (our provider, one aliased configuration per module) and Gandi: ephemeral variables
  `token_<module>` and `token_gandi`. OpenTofu doesn't save ephemeral values in the plan and
  asks for them again at apply (open point 2 confirms it on the first run).
- The state key is the same for both: each root's `-ro` and `-rw` may use it.

**Why plan against the state only.** The plan's question is "what does this code change", and
the state answers it without reading the objects under management, so Plan needs no access
to them beyond what the read-only identities have. Drift is a separate question, asked only in the approver's Apply run, right before writing.
It runs as `-rw`: write access to Google in the same run the approver started anyway, and one
identity per root in Apply. GitHub and Gandi stay on read tokens for it, because write tokens
exist only for the modules the plan changes, and the check reads every module.

What `-refresh=false` does not cover: **data sources** are still read live during plan (root 2
reads `outputs/1-resman.json`, root 0 the seed project), and **import blocks** read the object
being imported. Both need only read access, which `-ro` has.

**When the drift check finds something,** the Apply job fails, no root is applied, and the run
page shows the drift. Plan again; its input **Changes made outside Tackler** then decides:
- `undo them`: plan against the live objects (`tofu plan` with refresh). The plan sets drifted
  objects back to the code; approve it like any other. No drift check, since the plan saw the
  live objects.
- `keep them`: a refresh-only plan. Applying it records the live objects in the state and changes
  nothing else; the next normal run then shows the code's difference from them, so change the
  code to match or let it set them back.

**Between runs,** `drift.yaml` runs the same check daily (05:17 UTC) with the read-only
identities (`-ro`) and keeps one issue labelled `tackler:drift`: opened or updated while any root
drifts or can't be checked, closed when all are clean (`cmd/drift-issue`).

Trade-offs:
- **The check is the safety net, the schedule an early warning.** GitHub can delay or drop
  scheduled runs and disables them after 60 days without repository activity. Nothing relies
  on the schedule: Apply always checks the roots it writes.
- **Drift between the check and the apply** (seconds) is not caught. Then apply behaves as a
  plan-and-apply would: our provider reads before it writes and changes only the attributes in
  the plan, so a drifted attribute the plan touches is overwritten, and an object deleted or
  conflicting outside Tackler makes that resource fail. The state records what was done.
- **Any drift in a root blocks that run,** even in objects the plan doesn't touch. Strict on
  purpose; `undo them` or `keep them` clears it.
- **The check doesn't see what the read-only GitHub token can't** (a repo's merge settings, a
  ruleset's bypass list; see The provider). Those keep the value in state and are rewritten
  whenever their resource is updated.
- **The check in Apply runs with Google write access.** A refresh-only plan writes nothing and
  takes no lock, and Apply holds that access for these minutes anyway. Apply may also sign with
  the readonly App key and read `gandi-read`, for the check.
- **The scheduled check can overlap an apply** (its own concurrency group, so it never
  replaces a run waiting for approval). It takes no lock; a drift it reports mid-apply clears
  on the next run.

## One approval, tokens per module

### Approval

Decided (2026-12-11): the approval is the approver's own run of `apply.yaml`, and Google checks
it, not GitHub. GitHub's environment reviewers (and wait timers and custom protection rules)
are available on private repositories only with GitHub Enterprise; on Team, environments only
restrict branches. So:

- `plan.yaml` plans root 0, 1 and 2 (each as its `-ro` service account), writes the plans to
  the run page and seals them (`cmd/plan-id`): the saved plans, lock files and `.terraform`
  directories, plus a record of the run (changes per root, state generations, modules), are
  hashed, and the run page shows the **plan ID** `<run id>-<16 hex digits of that hash>`.
- `apply.yaml` is `workflow_dispatch` only, with the plan ID as its input. Before any
  credential, it checks the run (a finished `plan.yaml` run on main, at the very commit Apply
  checked out, so main can't have moved), downloads that run's artifact and opens it only if
  it hashes to the ID. Then it signs in and applies, each root as its `-rw` service account.
- The identity provider maps GitHub's signed token to `attribute.approved =
  "<repo>:<environment>"` only when `event_name` is `workflow_dispatch`, `actor_id` is the
  approver (`config/gcp/org.yaml`, `approver_github_id`; an ID, since names can be reused),
  `run_attempt` is 1, `workflow_ref` is the workflow named after the environment on main
  (`apply.yaml` for `apply`, `app-import.yaml` for `app-import`), and `job_workflow_ref` equals
  it (the job is in that file, not in a reusable workflow it calls); otherwise `none`
  (`tofu/0-bootstrap/seed.tf`). Every grant for environments `apply` and `app-import` (the -rw
  service accounts, the App keys, `gandi-write`, key import) names `attribute.approved`, so:
  a run on push or schedule, another workflow that names `apply`, a run someone else started,
  and a re-run (GitHub keeps the original actor on a re-run, so `run_attempt` is what stops
  it) all get nothing. `plan` keeps `attribute.repo_env` (any run of it on main).

  The provider's condition also pins the repository's ID and its owner's ID
  (`repository_owner_id`), so a repository recreated under the name, or moved, isn't trusted.

What this costs against a reviewer's tap: the approval is the same single act (start one run,
having read the plan), bound to the exact plan by its hash, which GitHub's Approve button never
was. It is enforced in Google's token exchange from claims GitHub signs, so changing a workflow
on main can't add who may approve. What runs when the approver starts `apply.yaml` is whatever
main holds: `apply.yaml` itself and everything it runs (`cmd/root`, the local actions, the
providers) runs as org admin at the next apply. That is why only admins may merge to main,
through PRs (docs/bootstrap.md, step 6). A second approver is a second ID in the mapping.

**Precondition: no tool holds the approver's GitHub token.** `actor_id` proves which account
started the run, not that a person did. Anything with the approver's token and Actions write
access can start `apply.yaml` (and read the plan ID from the run page), and the same token is a
repository admin, so it can merge to main under the ruleset's bypass. Met since 2026-12-11:
Claude sessions act as the machine user `t49-wren` (tunnel49/loom#107), an org member with
Write only on the repos agents work in, no Maintain or Admin, no bypass and no org roles, so it
can neither start an approved apply nor merge to main alone (main requires one approving
review, dismissed on new pushes, and approval of the last push). The approver account is held
only by the owner, signed in with a passkey in a browser or GitHub Mobile; no agent, CLI or
personal access token uses it. Keep it that way: giving any tool the approver's token undoes
the approval. What follows
is about root 2's GitHub tokens; Google access works the same way through service accounts.

1. **Plan** (environment `plan`: main only, no reviewer; may sign with the readonly App's KMS key).
   Mints one read-only token per module from `tunnel49-tackler-readonly`, each asking only for
   the read half of that module's App. Runs `tofu plan -refresh=false -out`, writes `tofu show` to the run
   page, lists the modules with changes, and uploads the saved plan, the lock file and
   `tofu/.terraform` (which holds the provider binary it planned with) as a one-day artifact.
   No changes: no plan ID, nothing to apply.
2. **Apply** (`apply.yaml`, environment `apply`: main only; may sign with the module keys only
   as the approver's own first attempt, Approval above). Started by the approver with the plan
   ID, after reading the plan. It first runs the drift check with read tokens (Plan, drift and
   apply), then mints a write token only for the modules the plan changes,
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
| Minted | in the plan run; the readonly App's KMS key signs | in the approver's apply run; the module App's KMS key signs |
| Environment | `plan`, any run on main | `apply`, only the approver's own first attempt of `apply.yaml` |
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

What the single job means: the apply job may sign with every module's key for the rest of the
job, though it never holds a key. No other workflow can, even one that names the environment:
Google's mapping names `apply.yaml` itself.

## Acquiring write privileges: keys in Cloud KMS

Decided (2026-12-11): option D, Google Cloud KMS with Workload Identity Federation. Each App's
private key is imported into its own KMS key, which can sign but never be read out. A job
reaches KMS with GitHub's OIDC token, and Google's bindings name the job's environment, so the
`apply` keys can be used only by the approver's own run of `apply.yaml` (Approval). Nothing secret is stored in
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

What runs in these jobs is therefore fixed by this repository alone: every action is pinned to
a commit SHA, Go and OpenTofu are checked against SHA-256 hashes committed here and installed
before the Google sign-in, the operator check is vendored from loom (`.github/actions/require-operator`) rather than
following loom's `main`, and app-import installs pyca/cryptography from Ubuntu's signed archive,
before any credential reaches the job. The same holds for `main` itself: whatever lands there
runs as org admin at the next apply, so only admins may merge to it (docs/bootstrap.md,
step 6, the ruleset).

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

- Root 0 (`tofu/0-bootstrap`, started by `cmd/gcp-bootstrap`): Workload Identity pool
  `github` with provider `tackler`, which accepts only `tunnel49/tackler` (by name and
  repository ID) on `main`, and grants go to that repository's environments
  (`attribute.repo_env`, `tunnel49/tackler:<environment>`), so another provider added to the
  pool can't inherit them; a key ring
  with an import-only signing key per App (label `tackler-role=app-<module>`) and one state key
  per root (`tackler-role=state-<root>`), all with opaque names, found by label; App-key
  bindings straight to environments, no service account: `plan`
  may sign with `readonly`, `apply` with the module keys, and `app-import` may only import
  into the App keys (custom roles `tacklerImportJobs` on the ring, `tacklerKeyImporter` on each
  App key; never a state key). The state bucket has no project-wide reader bindings: each
  service account reads only its own root's prefix (and `outputs/`).
- `.github/actions/mint-app-token`: builds the App's JWT, has KMS sign it (`gcloud kms
  asymmetric-sign`), and trades it for an installation token that asks only for the given
  permissions. Tokens are masked and revoked at the end of the job.
- The App bootstrap page (`site/apps/index.html`) posts a manifest to GitHub's manifest flow and
  shows the one-time code. Tackler owns it: `cmd/build-site` generates it from
  `config/github/apps/*.json` with the manifests built in (ci fails when it is out of date), so
  it reads nothing from this private repo and only ever creates Tackler's own Apps. A private
  repo can't publish Pages on the free plan, so the page is served from a public mirror,
  `tunnel49/tackler-pages`, which holds only that file (no secrets, no workflows), at
  https://tunnel49.github.io/tackler-pages/apps/ (`?app=<module>` shows one App). After a merge,
  ci warns when the mirror serves an older page. Once tackler is public (#3) the mirror goes.
- `.github/workflows/app-import.yaml`: converts the one-time code from the App bootstrap page,
  checks that the App's permissions and events are exactly its manifest's, imports the key into
  KMS and deletes it from the runner. The key is never stored in GitHub.
- Cost: about $0.42 a month for seven software keys at $0.06 each
  ([Cloud KMS pricing](https://cloud.google.com/kms/pricing)); signing is $0.03 per 10,000.
- A YubiKey tap over the plan (option G) can be added later as a second check before signing
  (tunnel49/tackler#2, Future considerations).

## Google Cloud and Gandi

tunnel49's Google Cloud is an organization (Cloud Identity Free on tunnel49.net) in which weave
is one isolated unit, the first of possibly several. All of it stays in EU locations.

**Scope: one Tackler for all of tunnel49, for now.** This repo covers everything: GitHub, DNS
at Gandi, the Google organization, and the weave unit. It is split into more repos only if more
units come and a split pays off. The boundaries are kept so that a split is moving state, not
rewriting: one module per App or service account, one aliased provider per GitHub module,
roots that hand each other values only through `outputs/` in the bucket, and a `unit` module
that touches only its own folder.

```
organization tunnel49.net        org policies (config/gcp/org.yaml), audit log sink, contacts
├── foundation/                  shared by every unit; root 0 only
│   ├── t49-seed                 identity pool for GitHub, KMS (europe-north1), state bucket,
│   │                            Gandi secrets, every root's service accounts
│   └── t49-logs                 audit log bucket (all projects), billing export dataset
└── units/                       root 1 may act only in here
    └── weave/                   the first unit (Loom's cloud parts); root 2 makes projects here
        └── t49-weave-<name>     one project per need, created when one comes up (none yet)
```

**Names.** Purpose shifts; IDs that can't change shouldn't carry it. And project IDs and
bucket names are global across all of Google (Cloud Storage still has one shared bucket
namespace; only dotted names under a verified domain are reserved to their owner). So:

| Kind | Name | Why |
|---|---|---|
| Projects | `t49-<6 random>`; purpose in the display name (`t49-seed`, `t49-logs`, `t49-weave-<name>`) and labels | IDs never change, are global, and stay taken 30 days after deletion |
| KMS key ring and keys | `t49-<6 random>`; purpose in the label `tackler-role` (`app-<module>`, `state-<root>`, `state`); workflows find keys by label | can never be deleted or renamed |
| Buckets | purpose plus a suffix, `t49-tackler-state-<6 random>`, label `tackler-role=state` | global, but easy to recreate if the purpose changes |
| Folders | numeric IDs from Google; `foundation`, `units`, `weave` are display names | already opaque |
| Kept meaningful | service accounts (`tackler-<root>-ro/-rw`), the identity pool `github` and provider `tackler`, the custom roles `tacklerKeyImporter` and `tacklerImportJobs`, secrets `gandi-read/-write`, the log bucket and sink `audit-logs`, the dataset `billing_export` | deletable and recreatable, scoped to one project, and they name a role in Tackler's structure rather than a purpose that drifts |

The `t49-` prefix stays on everything, so a name seen elsewhere is recognisably ours.

## Roots

FAST's split between stage 0 and stage 1, with its stages 2 and 3 merged:

| Root | FAST | Manages | Identity (plan / apply) | Power |
|---|---|---|---|---|
| `0-bootstrap` | 0 bootstrap | t49-seed (identity pool, keys, bucket, secrets, all roots' service accounts and their grants), folders `foundation` and `units`, t49-logs with the org audit sink and billing dataset, org policies, group grants, essential contacts | `tackler-bootstrap-ro` / `-rw` | organization-wide: the only root that can change who may do what |
| `1-resman` | 1 resman | one folder per unit under `units` (config/gcp/units.yaml), root 2's roles on each | `tackler-resman-ro` / `-rw` | folder admin on `units` only |
| `2-workloads` | 2 and 3 | GitHub (our provider), DNS at Gandi, each unit's projects | `tackler-workloads-ro` / `-rw`, plus GitHub App tokens and Gandi tokens | project creation in unit folders; GitHub per module |

- **Why split 0 and 1.** Most changes are in root 2, some in root 1, and root 0 rarely changes.
  The everyday identities can't change org IAM or the keys Tackler runs on, so a mistake in a
  unit or a GitHub module can't lock Tackler out. A plan that touches root 0 says so in its own
  section of the run page.
- **One approval.** Plan plans every root; the approver's one Apply run applies the changed ones
  in order 0, 1, 2 and stops at the first failure. Roots read only their own state.
- **Handing values on.** Root 1 writes unit folder IDs to `outputs/1-resman.json`; root 2
  reads it. A new unit therefore takes two runs: its folder, then its projects. Root 0's
  values reach roots 1 and 2 as repository variables (the folder IDs), not through state.
- **Bootstrap order.** Setup · Plan's **Roots to plan** input lets the first runs stop at
  root 0, then root 1, until the Apps and Gandi tokens exist (docs/bootstrap.md).
- **What FAST has that we skip:** networking and security stages, per-stage pipelines and
  approvals, generated provider files, VPC Service Controls, and Security Command Center.
  Domain-restricted sharing is left out of the policy baseline until it is checked against
  Workload Identity principals.
- **Bootstrap.** `cmd/gcp-bootstrap` creates only what root 0 needs to run; root 0's
  first apply imports that and makes the rest (docs/bootstrap.md). Like the provider, it is
  declarative: its end state is data, each run reads first and changes only differences, and
  `PLAN=1` shows them without changing anything.
- **Groups.** Roles for people go to Cloud Identity groups (`gcp-organization-admins`,
  `gcp-billing-admins`), made by hand; root 0 grants their roles.
- **Gandi** has no short-lived credentials. Its two personal access tokens, restricted to
  tunnel49.net's DNS and expiring after 90 days, are the one long-lived credential. They live
  in Secret Manager in `t49-seed`: `gandi-read` readable by environments `plan` and `apply`
  (for its drift check), `gandi-write` only by `apply`, and Apply reads it only when the plan
  changes the `dns` module.
  If Gandi has no read-only DNS permission, the plan's token can also write; it stays limited
  to main, the domain's DNS and 90 days.

## State in a Cloud Storage bucket

- Bucket `t49-tackler-state-<random>` in `t49-seed`, europe-north1 (the org policy allows EU
  locations only): uniform access, public access prevented, object versioning on. Each root's
  `gcs` backend writes `<root>/default.tfstate`, encrypted with that root's KMS key (label
  `tackler-role=state-<root>`, found by `cmd/root`) before it leaves the runner.
- Who: each root's `-ro` service account may read objects under its prefix, its `-rw` may read,
  write and delete them (Storage object user, which covers the lock file). IAM conditions on
  the object name do this; listing is allowed bucket-wide because conditions can't narrow it,
  and object names are not secret. `outputs/` is written by root 1 and read by root 2. No
  GitHub token touches the state.
- Why not the orphan branch it started on: real locking, versions kept by Google rather than
  commits, per-root access instead of `contents: write` on the repo, and the state out of reach
  of every App installed on this repo. Cost: a fraction of a cent a month.
- Locking, four layers:
  1. `concurrency: tackler-state` on both `plan.yaml` and `apply.yaml`, so a plan never reads
     a state an apply is writing. GitHub keeps one run waiting and cancels an older waiting
     one, which is fine: a newer plan comes from newer config, and an Apply waiting behind it
     would refuse anyway once main has moved (start it again with the new plan ID). The
     scheduled drift check has its own group.
  2. Apply takes OpenTofu's lock per root (`<root>/default.tflock`). Plan runs with
     `-lock=false`, because it may only read. One exception: when a root has no state yet,
     OpenTofu's gcs backend writes an empty one under the lock, even in a plan. So each -ro may
     create its root's `default.tfstate` (not replace it, which needs delete too) and use its
     `default.tflock`, and nothing else under the prefix.
  3. Apply records the generation of each root's state object that Plan read and refuses if
     it changed.
  4. OpenTofu refuses a saved plan whose state lineage or serial no longer match.
- Recovery: restore an older version of the object (Console → the bucket → Version history).
  A destroyed state key loses that root's state, not what it manages: rebuild it with import
  blocks.

## Encryption

- Method AES-GCM; the data key comes from the root's KMS key through OpenTofu's `gcp_kms` key
  provider. Only that root's two service accounts may use it. No passphrase exists.
- `TF_ENCRYPTION` is set per root by `cmd/root`; the code sets `enforced = true` for
  state and plan, so a run without KMS access stops instead of writing plaintext.
- Rotation: KMS rotates state keys itself (add a rotation period); old versions stay to decrypt.

## Classes: integrity tier and data class

Two independent classes for every repo and unit project, because a public repo can still be
governance-critical:

- **`integrity-tier`**: how much an agent may change unreviewed. This drives the rulesets and
  Loom's agent permissions (#7).
  - `control`: tackler, temple, loom. Agents propose, never merge; the owner approves every
    change; strictest rulesets.
  - `product`: the normal Loom flow. Agents implement, and merge after review and checks.
  - `sandbox`: e2e and experiments. Agents may merge on green.
- **`data-class`**: who may see the content. These are the usual classification levels:
  `public`, `internal`, `confidential` or `restricted`. Repo visibility must not be wider than
  the class allows.

Set per repo in `config/github/repos.yaml` and per project in `config/gcp/units.yaml`; the
modules refuse an entry without both. Tackler's own projects: t49-logs is
`control`/`confidential`. t49-seed is made by hand and not managed as a project, so it is
labelled by hand for now.

## Marking what Tackler manages

Policy: every object Tackler manages says so where its system allows, in the place people look
(console, settings page, `dig`). Tackler's state is still the full record; markings are for
people, and nothing reads them back except the label lookups below.

| System | Object | Marking |
|---|---|---|
| Google Cloud | everything that takes labels (projects, buckets, KMS keys, log buckets, datasets, …) | `managed-by=tackler`, `tackler-root=<root>` from each root's provider `default_labels`; plus `tackler-role` (what it is for, which workflows look keys up by), and on projects `tackler-unit`, `integrity-tier` and `data-class` |
| | service accounts, the identity pool and its provider | description "Managed by Tackler (tunnel49/tackler, root …)" |
| | folders, key rings, IAM bindings, org policies | nothing: no labels or descriptions. Folders could take resource-manager tags (a `tackler` tag key in root 0) — not done yet |
| GitHub | repos (`github_repo`, planned) | org custom properties `managed-by=tackler`, `integrity-tier`, `data-class` (the repos App needs custom-properties permission), and topics `tackler`, `integrity-<tier>`, `data-<class>` that anyone can see and search |
| | rulesets, issue types, Project (planned) | name prefix `tackler: ` for rulesets; description ending "Managed by Tackler." for issue types and the Project |
| | labels | nothing: a label has only a name, colour and a description people read on every issue. The state lists them; the drift check reports changes |
| Gandi | DNS records | nothing per record (LiveDNS has no labels or comments). Each managed zone gets one public marker: `_tackler TXT "managed-by=tackler repo=tunnel49/tackler"` |

## The provider

- Opinionated resources for what tunnel49 uses, not a mirror of the API: `github_label` (done,
  the pattern), then `github_repo` (settings, merge settings, topics, template flag, GraphQL
  issue-creation policy), `github_ruleset`, `github_environment`, `github_issue_type`,
  `github_project` (with linked repos).
- Replacement (delete and create) only where GitHub can't change something in place, and
  never where it loses data:
  - `github_label`: renamed in place (issues keep it); only a new repository replaces it.
    Labels are keyed by `<repo>/<name>`, so a rename in `labels.yaml` needs a `moved` block
    (`tofu/2-workloads/moved.tf`); without one OpenTofu sees a new label and deletes the old.
  - `github_repo`: never replaced or deleted by a plan. Renames are in place (GitHub
    redirects); what can't change in place is a plan error to resolve by hand, and the module
    sets `prevent_destroy`. Deleting a repo loses its issues, PRs and history.
  - `github_ruleset`, `github_environment`: updated in place; replacing them loses nothing
    Tackler keeps (no environment secrets), so replace is allowed where the API needs it.
  - `github_issue_type`, `github_project`: renamed in place; never replaced (issues lose their
    type, a project its items), and `prevent_destroy` in the planning module.
- Direct API calls: go-github for REST, githubv4 for GraphQL, with the token of the provider
  configuration it was given.
- Built in every run (`cmd/build-provider`) into a packed filesystem mirror; Plan hands
  the installed binary to Apply in the artifact, so Apply runs the binary that made the plan.
- Values the read-only token can't see (a repo's merge settings, a ruleset's bypass list; loom
  #85): the provider keeps the value from state during Plan instead of reporting drift, and
  writes them whenever it updates the resource. So the drift check can't see drift in those.
  A check with write tokens would need an approval; left as an open point.
- Tests: behaviour tests in `tests/behaviour/terraform-provider-github` build the provider and run
  it under real OpenTofu against a fake GitHub API (`internal/testsupport/githubapi`), the
  counterpart of loom's fake `gh`. Each new resource adds its scenarios there.

## Migration from loom's repo-setup and planning

Nothing changes in loom until tackler proves itself.

1. First apply: only `config/github/labels.yaml`'s smoke label on tackler itself. It exercises every
   step (tokens, plan, approval, apply, state write) without touching what repo-setup manages.
2. Per resource kind, as the provider gains it: add import blocks for what exists (plan shows
   only imports, no changes), apply, then remove that part from `scripts/repo-setup.sh` or
   `scripts/planning.sh` in a loom PR. One owner per object at any time.
3. When nothing is left, retire the repo-setup and planning flows and their Apps (repo-create
   stays until `github_repo` creates repos).

## Open points for the first runs

Verified in ci: unit tests and behaviour tests pass (Go 1.26.12, Plugin Framework 1.19,
go-github v76, OpenTofu 1.12.6), including the provider under real OpenTofu and every command
run as a built binary against fakes; the workflows pass actionlint 1.7.12 with shellcheck;
every root passes `fmt -check` and `validate`. Not run yet:

1. A plan and apply end to end (needs the Apps and Google Cloud).
2. A saved plan applied with different values for its ephemeral token variables: shown for our
   provider by its behaviour tests (planned with one token, applied with another, the fake API
   sees only the apply token write). The first real run confirms it for the Gandi provider.
3. `encryption` blocks with only `enforced` in code and the rest from `TF_ENCRYPTION`.
4. `tofu/.terraform` handed over as an artifact: file modes (the job runs `chmod`) and the
   lock file's hash for the locally built provider.
5. The org `issue_types` permission name in the access-token request (the planning tokens ask
   for it by that name).
6. Whether a token minted without `repositories:` covers a repo created later in the same
   apply (repos module creates, labels module labels it).
7. Version pins: Go 1.26.12 and OpenTofu 1.12.6, installed by `install-toolchain` and checked
   against SHA-256 hashes committed there, before the Google sign-in; every action pinned to a
   commit SHA (Dependabot proposes bumps as PRs); the Google, random and Gandi providers pinned to exact versions. Lock files
   stay out of git for now: the locally built provider's hash changes with every build.
   Whether the pinned provider versions are published on the OpenTofu registry is checked by
   ci's validate.
8. Plan on PRs: the identity pool trusts only `main`, so a PR shows only validate.
9. Key import: `gcloud kms keys versions import` with a GitHub App's PEM converted to PKCS#8
   DER (app-import), and the custom role's permissions being enough.
10. Signing: `gcloud kms asymmetric-sign` with Workload Identity credentials and no service
    account (direct resource access), and GitHub accepting the client ID as the JWT's `iss`.
11. The App bootstrap page on the public mirror: GitHub accepting the manifest POST and the
    redirect back to `tunnel49.github.io/tackler-pages/apps/`.
12. Gandi: whether a read-only DNS permission exists for `gandi-read`, and the OpenTofu
    registry serving `go-gandi/gandi`.
13. One access token per root (`cmd/root`, `GOOGLE_OAUTH_ACCESS_TOKEN`, from
    `gcloud auth print-access-token --impersonate-service-account`) being used by the `gcs`
    backend, the `gcp_kms` key provider and the `google` provider alike; and a saved plan
    applied after `.terraform` (holding the backend settings) moved jobs.
14. Bucket IAM conditions on object-name prefixes being enough for the `gcs` backend (state
    read, write and lock) and for `gcloud storage objects describe`.
15. Root 0's first plan against what the script made: attribute differences (display names,
    labels from `default_labels`, key settings) show as updates to review, not just imports.
16. `-refresh=false` plans and `-refresh-only` checks behaving as described in Plan, drift
    and apply with our provider and with `go-gandi/gandi`, and a refresh-only plan
    (`keep them`) applying with no write tokens.
17. The org policy baseline in config/gcp/org.yaml not blocking anything Tackler needs (each one
    is standard in FAST; `compute.requireOsLogin` and `sql.restrictPublicIp` matter only once
    a unit runs VMs or databases).

## Future considerations

- **A YubiKey tap to approve a run** (tunnel49/tackler#2): first, a YubiKey passkey as the
  only second factor on the approving GitHub account (no code); later, a small broker (Cloud
  Run) that the apply job must pass before it may sign, asking for a WebAuthn tap over the
  plan's hash (option G above).
- **Make tackler public** (tunnel49/tackler#3): only after a security audit; prerequisites
  are listed in the issue (no secrets in logs, how much plan text run pages show, fork PRs
  never reaching plan, identity pool conditions pinning repo ID, ref and environment).
- Tracked as issues: a test-first rewrite once the development style is set up (#4),
  `tofu test` with mocked providers per root (#5), App drift against the manifests (#6),
  integrity tiers driving rulesets and agent permissions (#7), policy as code with a shared
  classes module and an independent plan gate (#8), and telling the owner which App steps a
  run needs (#9).
- **Splitting Tackler** per unit, if more units come (Google Cloud and Gandi, Scope).
