# Setting up tackler

Everything is done in a browser (GitHub, Google Cloud Console and its Cloud Shell) or by running
a workflow. Nothing secret is stored in GitHub: the App keys and the state key live in Cloud
KMS (design.md).

## 1. Google Cloud: billing and a project

In [console.cloud.google.com](https://console.cloud.google.com), signed in with the Google
account that will own this:

1. **Check billing.** Menu → **Billing**. If it says the account has no billing account, choose
   **Create account** (or **Manage billing accounts** → **Create**), add a card, and finish. A
   new account may be offered free trial credit; either way the cost here is about $0.30 a
   month (five KMS keys at $0.06, design.md).
2. **Optional, recommended: a budget alert.** Billing → **Budgets & alerts** → **Create
   budget**, amount $5, alerts at 50% and 100%. It only emails; it doesn't stop anything.
3. **Create the project.** Project picker at the top → **New project**, name `tackler`. Note
   the **project ID** it shows (for example `tackler-481207`); it may differ from the name.
   When asked, link it to the billing account from step 1 (Billing → **Link a billing
   account**, if not asked).
4. **Protect the Google account** with a security key or passkey (myaccount.google.com →
   Security), if it isn't already: whoever controls it controls the keys.

## 2. Google Cloud: identity, key ring and keys

Open **Cloud Shell** (the `>_` icon top right in the Console; it works in a phone browser).
Type `export PROJECT=<project id>` and press Enter. Then open
[`scripts/gcp-bootstrap.sh`](../scripts/gcp-bootstrap.sh) on GitHub, choose **Raw**, copy all of
it, and paste it into Cloud Shell. It is safe to run again. At the end it prints two values.

## 3. GitHub: variables, environments and rulesets

In tunnel49/tackler → **Settings**:

1. **Secrets and variables → Actions → Variables → New repository variable**: the two values
   step 2 printed, `GCP_WIF_PROVIDER` and `GCP_KMS_KEYRING`. They are not secret.
2. **Environments → New environment**, three times. None holds a secret.

   | Environment | Deployment branches | Required reviewer |
   |---|---|---|
   | `plan` | `main` only | none |
   | `apply` | `main` only | you |
   | `app-import` | `main` only | you |

3. **Rules → Rulesets → New branch ruleset**:
   - `tackler-main`, target `main`: require a pull request, require status check `ci`, block
     force pushes and deletion.
   - `tackler-state`, target `state`: block force pushes and deletion (no PR rule: the apply
     job pushes there).

## 4. The Apps

For each of `readonly`, `repos`, `labels`, `planning`:

1. Create the App from its manifest `apps/<module>.json` on the App bootstrap page. It shows a
   one-time code.
2. Actions → **Setup · Import an App key** → Run workflow, paste the code, then approve the run
   (environment `app-import`). Do it within the hour: the code expires.
3. The run's summary gives the install link (install on **all repositories**) and the client
   ID: add it as `apps/<module>.client-id` in a PR.

The bootstrap page lives in loom (GitHub Pages can't serve this private repo); it needs one
change to offer tackler's manifests (design.md, Open points).

## 5. First run

Actions → **Setup · Plan and apply** → Run workflow. The Plan job's summary shows one change
(the `tackler:smoke` label on this repo) and asks for write access to `labels` only. Open
**Review deployments**, approve **apply**. Then the `state` branch has a new commit and the
label exists.
