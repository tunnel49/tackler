# Bootstrap: from nothing to Tackler running

The hand-run root of trust, then Tackler takes over. Every step is done in a browser (Gandi,
Google Admin, Google Cloud Console and its Cloud Shell, GitHub) or by running a workflow. Steps
1 to 7 are done once; after that every change goes through a Tackler PR. The layout behind
this is in design.md and the proposal "Google Cloud structure and bootstrap".

Cost once running: about $0.45 a month (five KMS keys and two Secret Manager secrets). Cloud
Identity Free, the organization, folders, projects and Workload Identity cost nothing.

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

This TXT record is adopted by Tackler in step 9 and must stay as long as the organization does.

## 2. Protect the admin account

At myaccount.google.com, signed in as the admin: add two security keys (or a security key and
a passkey on your phone) and turn off SMS. This account is break-glass only; it holds
Organization Administrator and owns billing.

## 3. Billing account

Cloud Console, as the admin → **Billing** → **Create account** (or **Manage billing accounts**
→ Create), under organization `tunnel49.net`, with a card. Then **Budgets & alerts** →
**Create budget**: whole account, $10 a month, alerts at 50% and 100% to the admin and your
everyday address. Note the billing account ID (`XXXXXX-XXXXXX-XXXXXX`).

## 4. Folder `foundation` and project `t49-seed`

The organization is tunnel49's, not weave's: `foundation` holds what every unit shares, and weave
gets its own isolated folder later (step 9). Cloud Console → **IAM & Admin** → **Manage
resources**: **Create folder** `foundation` under the organization, then **Create project**
`t49-seed` in that folder, linked to the billing account.
If the ID `t49-seed` is taken, accept what Google suggests and use that ID below. This is the
only project made by hand. Note the organization ID (IAM & Admin → Settings).

## 5. Root of trust: run the bootstrap script

Open **Cloud Shell** (the `>_` icon top right) in project `t49-seed` and type, with your values:

```
export PROJECT=t49-seed ORG=<organization id> BILLING=<billing account id>
```

Then open [`scripts/gcp-bootstrap.sh`](../scripts/gcp-bootstrap.sh) on GitHub, choose **Raw**,
copy all of it, and paste it into Cloud Shell. It is safe to run again. It creates, in
`europe-north1`: the GitHub identity pool (only tunnel49/tackler on main), the KMS keys, the
empty Gandi secrets, Tackler's Google service accounts and who may use what; last, the org
policies (no service-account keys, EU locations only). At the end it prints three values.

## 6. GitHub: variables, environments, rulesets

In tunnel49/tackler → **Settings**:

1. **Secrets and variables → Actions → Variables**: add `GCP_WIF_PROVIDER`,
   `GCP_KMS_KEYRING`, `GCP_SEED_PROJECT` and `GCP_STATE_BUCKET` with the values step 5
   printed. None is secret.
2. **Environments**, none holding a secret:

   | Environment | Deployment branches | Required reviewer |
   |---|---|---|
   | `plan` | `main` only | none |
   | `apply` | `main` only | you |
   | `app-import` | `main` only | you |

3. **Rules → Rulesets**:
   - `tackler-main`, target `main`: require a pull request, require status check `ci`, block
     force pushes and deletion.

## 7. Gandi tokens

Gandi has no short-lived credentials, so two personal access tokens are the one long-lived
credential. They live only in Secret Manager.

1. Gandi → your organization → **Sharing** → **Personal Access Tokens** → **Create**, twice:
   - `tackler-read`: restricted to **selected products: tunnel49.net**, only the domain
     technical configuration (LiveDNS) permission, read-only if Gandi offers that, 90 days.
   - `tackler-write`: the same, with permission to change it, 90 days.
2. Cloud Console → **Security** → **Secret Manager** → `gandi-read` → **New version**, paste the
   read token. The same for `gandi-write` with the write token.
3. Set a reminder for day 80: create new tokens and add them as new versions.

## 8. The GitHub Apps

For each of `readonly`, `repos`, `labels`, `planning`: create the App from `apps/<module>.json`
on the App bootstrap page, run **Setup · Import an App key** with the code and approve it
within the hour, install the App on all repositories from the link in the run summary, and add
`apps/<module>.client-id` in a PR. (The bootstrap page lives in loom and needs a change to offer
these manifests.)

## 9. Tackler takes over

1. **First run**: Actions → **Setup · Plan and apply**. The plan shows one change (the
   `tackler:smoke` label) and asks for write access to `labels` only. Approve **apply**.
2. **Adopt DNS**: a PR copies tunnel49.net's current records into `config/dns.yaml`, with an
   import block for each, including the verification TXT from step 1. Its plan must show only
   imports. Any change means the config doesn't match Gandi yet; fix that before approving.
3. **Adopt the seed**: the seed root (`tofu/seed/`, to be written) imports what step 5 created.
   Same rule: only imports. From then on `scripts/gcp-bootstrap.sh` is only for break-glass.
4. **First Google change**: module `gcp-org` creates folder `weave` (the first unit, where Loom's cloud parts run), and in
   the seed root the unit's service accounts `tackler-weave-ro` / `-rw`, which may act only
   inside folder `weave` (create projects there, link them to billing). weave's projects are
   named `t49-weave-<name>`; nothing in `weave` can reach `foundation` or a later unit.

## Break-glass

- **Tackler can't reach Google** (identity pool or bindings broken): sign in as the admin,
  run step 5 again, then run a seed plan to see what differs.
- **A bad state written**: Cloud Console → Cloud Storage → the state bucket → `tackler/` →
  `default.tfstate` → **Version history**, restore the last good version, then run a plan.
- **A KMS key destroyed**: restorable for 30 days in the Console (KMS → key → versions).
  After that: rebuild state with import blocks; create a new App key and import it.
- **Gandi token leaked**: revoke it at Gandi, create a new one, add it as a new secret version.
- **The domain verification TXT removed**: the organization stays, but Google may ask to
  verify again; restore the record from `config/dns.yaml` with a Tackler run.
