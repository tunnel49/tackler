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
| State | `tackler.tfstate` on the orphan branch `state` of this repo, committed by the apply job |
| Lock | The workflow's concurrency group, plus two refusals: the `state` branch moved since Plan, or OpenTofu's stale-plan check |
| Visibility | **Private repo, and encrypted state and plan anyway.** See below |
| Approval | One per run: only the apply job names a protected environment |
| Privilege | One App per module; Plan uses read-only tokens, Apply one write token per module, minted after the approval |

## Visibility: private, and encrypted anyway

Recommendation: create `tunnel49/tackler` as a **private** repo and keep OpenTofu's state and
plan encryption on (it is enforced in `tofu/versions.tf`).

- Public is ruled out, not just discouraged. The state branch, the plan artifact (downloadable
  by any signed-in user in a public repo) and the run logs would show the full setup, including
  values the plan can't read with a read-only token. Encryption would cover the state and plan
  files but not the plan text the run writes to its page, which is the point of the run page.
- Encryption still earns its place in a private repo. Loom's agent Apps (and the Claude GitHub
  App) are typically installed on all repositories with contents access, so they can read and
  push branches here. AES-GCM keeps the state unreadable to them, and it is authenticated: a
  state or plan changed without the passphrase fails to decrypt instead of being applied.
- Cost: private repos use Actions minutes. A run is a few minutes (Go build, init, plan), well
  inside the free allowance.
- This needs ADR 0002 to allow private repos for content that must not be public (#138
  proposes exactly that). Until it is superseded, tackler is an exception to note there.

## Layout

```
.github/
  workflows/apply.yaml          Plan → one approval → Apply (the only privileged workflow)
  workflows/ci.yaml             provider tests, tofu fmt + validate, actionlint (no secrets)
  actions/encryption/           sets TF_ENCRYPTION from the STATE_PASSPHRASE secret
apps/<module>.json              App manifests, one per module + readonly (as loom's apps/)
config/*.yaml                   what to manage, as data: repos, labels (edit these)
tofu/
  versions.tf                   provider source, local backend → ../.state, enforced encryption
  providers.tf                  one aliased provider configuration per module, no default one
  variables.tf                  owner + one ephemeral token variable per module
  main.tf                       reads config/, calls the modules with their own provider
  imports.tf                    import blocks to adopt what exists (first apply changes nothing)
  modules/<module>/             one module per App: repos, labels, planning
provider/                       the Go provider (Plugin Framework + go-github)
scripts/build-provider.sh       builds the provider into a filesystem mirror, sets TF_CLI_CONFIG_FILE
docs/                           this file, setup.md
state (orphan branch)           tackler.tfstate, one commit per apply that changed it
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
| state | the `state` branch of this repo | the job's `GITHUB_TOKEN` | `contents: write`, this repo only, apply job only | `contents: read` |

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

1. **Plan** (environment `plan`: main only, no reviewer; holds the readonly App's key and the
   passphrase). Mints one read-only token per module from `tunnel49-tackler-readonly`, each
   narrowed with `permission-<name>: read` to the read half of that module's App. Runs
   `tofu plan -out`, writes `tofu show` to the run page, and uploads the saved plan, the lock
   file and `tofu/.terraform` (which holds the provider binary it planned with) as a one-day
   artifact. No changes: Apply is skipped and nothing asks for approval.
2. **Apply** (environment `apply`: main only, required reviewer; holds every module App's key
   and the passphrase). Waits for the owner's single tap while the plan is on the page. Then,
   and only then, it mints one installation token per module, each from that module's own App,
   and runs `tofu apply plan.tfplan`. It always commits the state afterwards, failed applies
   included, because a partial apply has changed GitHub.

How the tokens stay apart inside one job: each module has its own aliased provider
configuration (`providers.tf`) fed by its own variable (`token_<module>`). OpenTofu starts each
provider configuration as a separate plugin process, so the labels provider never holds the
repos token. There is no default provider configuration, so a resource that forgets its
module's provider fails validation instead of borrowing a token.

How Plan and Apply tokens differ:

| | Plan | Apply |
|---|---|---|
| App | `tunnel49-tackler-readonly`, one App | one App per module |
| Permissions | read only, narrowed per module | that module's write permissions |
| Minted | before any approval | after the approval, in the apply job |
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

What the single job means: after approval, the apply job holds every module's key. That is the
same boundary as loom today (ADR 0006): a workflow on `main` that names the environment can use
the keys once a run is approved. Approve only runs you started.

## Acquiring write privileges (open decision)

Today's skeleton keeps each module App's private key as a secret of environment `apply`.
GitHub releases those only to an approved job on `main`, so the keys are already acquired at
approval time. What it doesn't do: keep the keys out of GitHub, and keep them off the runner.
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

C fits "acquired at approval, nothing stored" with no cloud account; D is the only one where a
compromised step can't take the key at all. For C and D the change to the design is the same:
the apply job's first step becomes `.github/actions/write-tokens`, which gets OIDC, acquires
the module keys or signatures, mints one narrowed token per module, masks them, and outputs
only tokens. The workflow stays one job and one approval. The readonly App's key can stay an
environment secret (a leak only reads settings) or move the same way.

## State on an orphan branch

- The branch `state` has no shared history with `main`; it holds `tackler.tfstate` (encrypted)
  and a README. Plan checks it out read-only at `.state/`; Apply checks it out with the job's
  `GITHUB_TOKEN` (`contents: write`) and pushes one commit per changed apply. The commit message
  links the run.
- OpenTofu uses the `local` backend pointed at `../.state/tackler.tfstate`. No HTTP backend
  helper and no bucket.
- Locking, three layers:
  1. `concurrency: tackler-state` at workflow level, so plan and apply of one run are never
     interleaved with another run's. GitHub keeps one run waiting and cancels an older waiting
     one, which is fine: a newer run plans from newer config.
  2. Apply records the `state` commit Plan read and refuses if the branch moved.
  3. OpenTofu refuses a saved plan whose state lineage or serial no longer match.
  The push itself is fast-forward only, so a writer outside this workflow shows up as a failed
  push, not a lost state.
- Ruleset on `state` (setup.md): block force pushes and deletion, so history stays and a
  rollback can only be a new, visible commit.
- Recovery: an old state is a `git revert` away on the `state` branch. A lost passphrase loses
  the state, not GitHub's settings: rebuild it with import blocks (`tofu/imports.tf`).

## Encryption

- Method AES-GCM, key from PBKDF2 over `STATE_PASSPHRASE` (32+ characters of letters, digits,
  `-`, `_`), a secret in both environments. No cloud KMS needed.
- The key settings come from `TF_ENCRYPTION`, set by `.github/actions/encryption`; the code sets
  `enforced = true` for state and plan, so a run without the passphrase stops instead of
  writing plaintext.
- Rotation: add a `fallback` block with the old key for one run, then remove it (OpenTofu docs,
  state encryption).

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
   step (tokens, plan, approval, apply, state commit) without touching what repo-setup manages.
2. Per resource kind, as the provider gains it: add import blocks for what exists (plan shows
   only imports, no changes), apply, then remove that part from `scripts/repo-setup.sh` or
   `scripts/planning.sh` in a loom PR. One owner per object at any time.
3. When nothing is left, retire the repo-setup and planning flows and their Apps (repo-create
   stays until `tackler_repo` creates repos).

## Open points for the first runs

Verified tonight: the provider builds and its tests pass (Go 1.25, Plugin Framework 1.19,
go-github v76); `apply.yaml` and `ci.yaml` pass actionlint 1.7.12. OpenTofu itself couldn't be
downloaded here, so nothing below has run yet:

1. `tofu validate` and `fmt` on `tofu/` (ci does it on the first PR).
2. A saved plan applied with different values for its ephemeral token variables. The OpenTofu
   docs say ephemeral variables must be given again at apply; the first real run confirms the
   provider is then configured with the apply token.
3. `encryption` blocks with only `enforced` in code and the rest from `TF_ENCRYPTION`.
4. `tofu/.terraform` handed over as an artifact: file modes (the job runs `chmod`) and the
   lock file's hash for the locally built provider.
5. `actions/create-github-app-token@v3` and the org `issue_types` permission as a
   `permission-*` input; until confirmed, the planning plan token is not narrowed.
6. Whether a token minted without `repositories:` covers a repo created later in the same
   apply (repos module creates, labels module labels it).
7. Version pins: OpenTofu 1.12.6, `opentofu/setup-opentofu@v1`, `actions/upload-artifact@v5`,
   `actions/download-artifact@v5`. Pin actions to commit SHAs once settled.
8. Plan on PRs: needs the passphrase on PR branches (the `plan` environment is main-only). Not
   done; a PR shows only validate.
