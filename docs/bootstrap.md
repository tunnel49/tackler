# Bootstrap: from nothing to Tackler running

The hand-run start of trust, then Tackler takes over, root by root (design.md, Roots). Every
step is done in a browser (Gandi, Google Admin, Google Cloud Console and its Cloud Shell,
GitHub) or by running a workflow. After step 12 every change goes through a Tackler PR.

Cost once running: about $0.60 a month (seven KMS keys and two Secret Manager secrets), plus
cents for the state bucket, the audit log bucket and the billing dataset. Cloud Identity Free,
the organization, folders, projects, groups and Workload Identity cost nothing.

## 1. Organization: Cloud Identity Free on tunnel49.net

1. Sign up for **Cloud Identity Free** (Google's sign-up page for it; not Google Workspace).
   Company tunnel49, domain `tunnel49.net`. Create the admin account, for example
   `admin@tunnel49.net`, and give a recovery email outside the domain.
2. Google shows a TXT value `google-site-verification=…`. In **Gandi** → Domain → tunnel49.net
   → **DNS records** → **Add**: type TXT, name `@`, the value as shown. If `@` already has TXT
   records (SPF, for example), keep them: this adds one more value. Back in Google, **Verify**.
   It is usually quick; Google allows up to 72 hours.
3. Accept the Cloud Identity agreement when the Cloud Console asks. The organization
   `tunnel49.net` now exists. Mail for the domain is not touched (no MX change).

This TXT record is adopted by Tackler in step 12 and must stay as long as the organization does.

## 2. Protect the admin account, make the admin groups

1. At myaccount.google.com, signed in as the admin: add two security keys (or a security key
   and a passkey on your phone) and turn off SMS. This account is break-glass only.
2. Google Admin (admin.google.com) → **Directory** → **Groups** → **Create group**, twice:
   `gcp-organization-admins@tunnel49.net` and `gcp-billing-admins@tunnel49.net`, with the
   admin account as the only member. Roles go to these groups, never to a person (root 0 grants
   them, config/gcp/org.yaml), so a second admin later is one membership. Never add an everyday
   account: a member gets the group's roles. Google's security and billing mail goes to your
   everyday address instead, through essential contacts (`GCP_ALERT_EMAIL`, step 6).
3. Give the admin group its roles. A new organization's super admin can grant roles but can't
   yet create folders (the Console says it lacks `resourcemanager.folders.create`). Cloud Console →
   **IAM & Admin** → **IAM**, at the organization `tunnel49.net` → **Grant access**: principal
   `gcp-organization-admins@tunnel49.net`, roles **Folder Admin**, **Project Creator** and
   **Billing Account User** → **Save**. These are the same grants root 0 makes from
   config/gcp/org.yaml (step 7): its first plan lists them as creates, which change nothing,
   since the bindings are additive. IAM changes can take a few minutes to apply.

## 3. Billing account

Cloud Console, as the admin → **Billing** → **Create account** (or **Manage billing accounts**
→ Create), under organization `tunnel49.net`, with a card. Then **Budgets & alerts** →
**Create budget**: whole account, $10 a month, alerts at 50% and 100% to the admin and your
everyday address. Note the billing account ID (`XXXXXX-XXXXXX-XXXXXX`).

## 4. Folder `foundation` and project `t49-seed`

The organization is tunnel49's, not weave's: `foundation` holds what every unit shares, and weave
gets its own isolated folder under `units` later (step 9). Cloud Console → **IAM & Admin** → **Manage
resources**: **Create folder** `foundation` under the organization, then **Create project**
`t49-seed` in that folder, linked to the billing account.
Give it the name `t49-seed`, then **Edit** the project ID to `t49-` plus six random lowercase
letters and digits (for example `t49-k7q2xm`). A project ID can never change, so it says
nothing about purpose; the name can change. This is the only project made by hand, so label it
by hand too (project → **Labels**): `managed-by: tackler`, `tackler-role: seed`,
`integrity-tier: control`, `data-class: internal` (docs/design.md, Classes). Note the
organization ID (IAM & Admin → Settings).

## 5. Start of trust: run the bootstrap script

Open **Cloud Shell** (the `>_` icon top right) in project `t49-seed`. The repo is private, so
fetch the program with the GitHub CLI, signed in for this one download. Paste this as it is:

```
gh auth login --hostname github.com --git-protocol ssh --skip-ssh-key --web --expiring
gh api -H 'Accept: application/vnd.github.raw' repos/tunnel49/tackler/contents/cmd/gcp-bootstrap/main.go > bootstrap.go
gh auth logout --hostname github.com
export PROJECT=$(gcloud config get-value project)
export ORG=$(gcloud projects get-ancestors "$PROJECT" --format='value(id)' | tail -n1)
export BILLING=$(gcloud billing projects describe "$PROJECT" --format='value(billingAccountName.basename())')
echo "project $PROJECT, organization $ORG, billing $BILLING"
GOTOOLCHAIN=go1.26.12 go run bootstrap.go
```

The three `export` lines read the values from Google instead of you typing them: the project
Cloud Shell is open in (`t49-seed`), the organization at the top of its ancestry, and the
billing account it is linked to (step 4). The `echo` line shows what they found. If one is
empty, the program stops before it reads or changes anything: Cloud Shell isn't open in
`t49-seed`, so pick it in the project selector and paste again.

`gh auth login --web` prints a one-time code and a link (github.com/login/device): open it,
enter the code and authorize. The logout right after the download removes the token from Cloud
Shell's home directory, which persists between sessions. `--expiring` (gh 2.103.0 or later; Cloud Shell's gh
is) asks for a token that stops working within hours, in case the logout is skipped or the token
is copied before it. `--git-protocol ssh --skip-ssh-key` keeps gh from asking to become git's
credential helper or to upload an SSH key: only `gh api` uses the sign-in.

`GOTOOLCHAIN` pins Go: whatever Go the Cloud Shell image has, it fetches exactly 1.26.12,
verified against Go's checksum database. The program is one standard-library file (tested in
`tests/behaviour/gcp-bootstrap`) and declarative: the end state is written out in it as data,
and each run reads what exists and changes only what differs, printing each change (`+` create,
`~` update, `-` remove). A run on a finished setup prints "No changes", so it is safe to run
again after a failure; a deleted identity pool or provider (within 30 days) is undeleted and its
settings set back. To see first what it would change, run it with `PLAN=1` in front of
`GOTOOLCHAIN=…`: it only reads. It stops at the first read it can't make (a missing permission,
say) rather than guess.
You hold `orgpolicy.policyAdmin` only while it sets the org policies, unless you had it before. It creates only what root 0 needs to
run: the GitHub identity pool (only tunnel49/tackler on main), a KMS key ring with root 0's
state key (opaque `t49-<random>` names, purpose in labels), the state bucket
`t49-tackler-state-<random>`, folder `units`, root 0's service accounts and their roles;
last, two org policies (no service-account keys, EU locations only). At the end it prints
eight values.

## 6. GitHub: variables, environments, rulesets

In tunnel49/tackler → **Settings**:

1. **Secrets and variables → Actions → Variables**: add the eight values step 5 printed
   (`GCP_WIF_PROVIDER`, `GCP_KMS_KEYRING`, `GCP_SEED_PROJECT`, `GCP_STATE_BUCKET`,
   `GCP_ORG_ID`, `GCP_BILLING_ACCOUNT`, `GCP_FOUNDATION_FOLDER`, `GCP_UNITS_FOLDER`), and
   `GCP_ALERT_EMAIL`: your everyday address, where Google's security, billing and outage mail
   goes (essential contacts, set by root 0). None is secret.
2. **Environments** `plan`, `apply` and `app-import`, each with **Deployment branches and
   tags** → *Selected branches and tags* → `main`, no reviewers and no secrets. Required
   reviewers need GitHub Enterprise on a private repository, and Tackler doesn't use them:
   the approval is your own run of **Setup · Apply** (or **Setup · Import an App key**), which
   Google checks on GitHub's signed token (docs/design.md, Approval). That is only as strong as
   "no tool holds your GitHub token": Claude sessions act as the machine user `t49-wren`
   (Write only, tunnel49/loom#107), never as you. Don't give any agent, CLI or token your
   account.

3. **Rules → Rulesets**: `tackler-main`, target `main`: require a pull request with **1
   approval**, **Dismiss stale approvals** and **Require approval of the most recent push**,
   require status check `ci`, block force pushes and deletion, and **Restrict updates**, with
   **Repository admin** on the bypass list set to *For pull requests only*. Code on `main` runs
   as org admin at your next apply, so only admins may merge to it, only through a PR, and
   what agents push (as `t49-wren`) needs your approval first.

## 7. Root 0: the rest of the foundation

Actions → **Setup · Plan** → **Run workflow**, **Roots to plan**: `0-bootstrap only`.
The plan shows imports of what step 5 made and creates for the rest: the App signing keys, the
other roots' state keys and service accounts, the Gandi secrets (empty), project `t49-logs`
with the audit log bucket, the org log sink and the billing dataset, the full org policy
baseline, the group grants and essential contacts. Read it on the run page; at the bottom it
shows the **plan ID**. Then Actions → **Setup · Apply** → **Run workflow**, paste the plan ID,
**Run workflow**. Starting that run is the approval: Google lets only your own first attempt
of it act as the -rw service accounts. If it fails, fix the cause and start a new run (a
re-run gets no access), or plan again if main has moved.

## 8. Billing export

The one thing the API can't switch on. Cloud Console → **Billing** → **Billing export** →
**BigQuery export** → **Standard usage cost** → **Edit settings**: project `t49-logs`, dataset
`billing_export` → **Save**. It records from today on.

## 9. Root 1: the unit folders

Actions → **Setup · Plan** → **Run workflow**, **Roots to plan**: `0-bootstrap and 1-resman`. The
plan shows folder `weave` under `units` (from `config/gcp/units.yaml`) and root 2's roles on it.
Apply its plan ID with **Setup · Apply**.

## 10. Gandi tokens

Gandi has no short-lived credentials, so two personal access tokens are the one long-lived
credential. They live only in Secret Manager.

1. Gandi → your organization → **Sharing** → **Personal Access Tokens** → **Create**, twice:
   - `tackler-read`: restricted to **selected products: tunnel49.net**, only the domain
     technical configuration (LiveDNS) permission, read-only if Gandi offers that, 90 days.
   - `tackler-write`: the same, with permission to change it, 90 days.
2. Cloud Console → **Security** → **Secret Manager** → `gandi-read` → **New version**, paste the
   read token. The same for `gandi-write` with the write token.
3. Set a reminder for day 80: create new tokens and add them as new versions.

## 11. The GitHub Apps

First, once: publish the App bootstrap page. A private repo can't publish Pages on the free
plan, so the page is served from a public mirror that holds only that file:

1. GitHub → **+** → **New repository**: owner `tunnel49`, name `tackler-pages`, **Public**,
   description "Tackler's App bootstrap page (mirror of tunnel49/tackler site/, no secrets)",
   **Add a README**. Create.
2. In it: **Add file** → **Create new file**, name `apps/index.html`, paste the content of
   tackler's [`site/apps/index.html`](../site/apps/index.html) (open it → **Raw** → select all,
   copy) → **Commit changes**.
3. **Settings** → **Pages** → **Deploy from a branch**: `main`, `/ (root)` → **Save**. A minute
   later https://tunnel49.github.io/tackler-pages/apps/ shows the Apps.

When a manifest changes, `go run ./cmd/build-site` updates `site/apps/index.html` in the same
PR (ci checks it), and after the merge ci warns until the mirror has the new copy: repeat step 2
as an edit.

Then for each of `readonly` (first), `repos`, `labels`, `planning`: on the page, tap **Create**
on the App and confirm on GitHub; the page shows a one-time code. Run **Setup · Import an App
key** with the code within the hour (your run is the approval). It refuses an App whose permissions differ
from its manifest. Install the App on all repositories from the link in the run summary, and
add `config/github/apps/<module>.client-id` in a PR.

## 12. Root 2: Tackler runs everything

1. **First full run**: Actions → **Setup · Plan** (all roots, the default; merges to
   main run it too). Roots 0 and 1 show no changes; root 2 shows one (the `tackler:smoke`
   label) and asks for write access to `labels` only. Apply its plan ID with **Setup · Apply**.
   Apply first checks the roots it will change for drift and stops, applying nothing, if
   anything changed outside Tackler (docs/design.md, Plan, drift and apply).
2. **Adopt DNS**: a PR copies tunnel49.net's current records into `config/gandi/dns.yaml`, with an
   import block for each, including the verification TXT from step 1. Its plan must show only
   imports. Any change means the config doesn't match Gandi yet; fix that before applying.
3. **weave's first project**, when one is needed: add it under `weave.projects` in
   `config/gcp/units.yaml`, with its `integrity_tier` and `data_class`. Root 2 makes
   `t49-weave-<name>` in folder `weave`, linked to billing and labelled with both.
4. **Drift between runs**: **Setup · Check for drift** runs daily with read-only credentials
   and nothing to set up. While anything has drifted, an issue labelled `tackler:drift` stays
   open; it closes itself once all roots are clean.

From here on the bootstrap program is only for break-glass.

## Break-glass

- **Tackler can't reach Google** (identity pool or bindings broken): sign in as the admin,
  run step 5 again (it repairs the identity provider and root 0's grants), then run root 0's
  plan to see what differs.
- **Moving from the environment-based approval** (a root 0 applied before `attribute.approved`;
  not the case for a first setup): re-running step 5 removes `repo_env/…:apply` from
  `tackler-bootstrap-rw` and the ring, but root 0's state still holds them, and the old grants
  on roots 1 and 2's `-rw`, the App keys and `gandi-write` stay until root 0 applies. So right
  after step 5, run **Setup · Plan** with **Roots to plan** `0-bootstrap only` and **Changes made outside Tackler** `undo them` and apply it at
  once (its drift check is skipped for an "undo them" plan); only then plan roots 1 and 2.
- **The approver changes** (a new GitHub account): set `approver_github_id` in
  `config/gcp/org.yaml` and `approverID` in `cmd/gcp-bootstrap` in a PR; the old account
  applies it. If the old account is gone, run step 5 with the new ID (break-glass).
- **A bad state written**: Cloud Console → Cloud Storage → the state bucket → the root's
  prefix (for example `2-workloads/`) → `default.tfstate` → **Version history**, restore the
  last good version, then run a plan.
- **A KMS key destroyed**: restorable for 30 days in the Console (KMS → key → versions).
  After that: rebuild that root's state with import blocks; for an App key, create a new key
  and import it.
- **Gandi token leaked**: revoke it at Gandi, create a new one, add it as a new secret version.
- **The domain verification TXT removed**: the organization stays, but Google may ask to
  verify again; restore the record from `config/gandi/dns.yaml` with a Tackler run.
