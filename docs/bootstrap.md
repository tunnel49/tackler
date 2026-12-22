# Bootstrap program

`gcp-bootstrap` (`cmd/gcp-bootstrap`, logic in `internal/bootstrap`; spec
`openspec/specs/bootstrap-program`) is the one-time program an organization admin runs by hand
in Cloud Shell. It is the run allowed to change Google Cloud outside any stage's state. It has
two jobs, named by its argument:

- **no argument: set up a new organization** (below). For an organization that has only the
  seed project, billing and your access: it applies the whole of stage 0's own code once, as
  Fabric FAST's first run does, moves stage 0's state into the new state bucket and prints the
  repository variables, so that Plan and Apply take stage 0 over.
- **`access`: the access sweep**, a cut-over job for an organization set up from main (waits for
  adoption, tunnel49/tackler#48): it leaves the three read-only identities and the `plan`
  environment with exactly stage 0's minimal access.

Any other argument prints the usage and stops before any call. Either job run on the wrong
organization stops before changing anything: the new-organization run refuses an organization
that already has Tackler's objects, and the sweep stops on the missing key ring.

## Setting up a new organization

### What it does

1. Checks its settings (below), before any call.
2. Unless a run of its own is under way, reads the seed project and stops, changing nothing, if
   it already holds a bucket labelled `tackler-role=state`, an identity pool `github` (also a
   deleted one: its ID stays taken for 30 days) or a `tackler-…` service account. Such an
   organization comes in through adoption, not this run.
3. Picks the names, once per seed project, and keeps them for every later preview and run: the
   key ring, the three state keys and the four App keys `t49-<6>`, the bucket
   `t49-tackler-state-<6>` (6 random lowercase letters or digits, all different).
4. Downloads the OpenTofu release the pipeline pins (`TOFU_VERSION` and `TOFU_SHA256` in
   `.github/actions/install-toolchain/action.yaml`, read from your clone) and checks its SHA-256
   before running anything from it. A release that doesn't match stops it.
5. Plans the whole of stage 0's code from your clone, prints the plan and applies exactly that
   saved plan, with a local state encrypted with a one-time random
   passphrase.
6. Moves the state to the place stage 0 names (`tofu/0-org-setup/state-place.json`):
   `0-org-setup/` in the bucket stage 0 labels `tackler-role=iac-org-state`, encrypted with stage 0's state key (the
   key labelled `tackler-role=state-0-org-setup`), reads it back with that key alone, and only
   then deletes the local state and the passphrase.
7. Starts the states of `2-project-factory` and `2-workloads`: for each one that isn't there yet,
   writes an empty state at the place the stage names (its `state-place.json`; without one,
   `gs://<state bucket>/<stage>/`) with OpenTofu, encrypted with that stage's own
   state key (the key labelled `tackler-role=state-<stage>`), and reads it back with that key
   alone; it must hold no resource. A state already there is left as it is, and the program
   never runs OpenTofu against it. From then on Plan and Apply manage each state.
8. Prints the repository variables to set.

It creates nothing itself: every object comes from stage 0's code, the stages' states from
OpenTofu, and its own `gcloud` calls only read. It needs your access: organization admin and owner of the seed project (as on main), and the
roles stage 0's read-write identity gets for the rest of the stage (`stages:` in
`config/gcp/org-setup/organization/.config.yaml` and `billing-accounts/default.yaml`), since the
run applies all of it. The Cloud Identity groups stage 0 grants to must exist first (made by
hand; only admin accounts as members).

You make the seed project yourself, before the run; the run takes it into stage 0, which gives it
FAST's display name `t49-prod-iac-core-0` and its labels. Give it an
opaque ID: `t49-` and six random lowercase letters or digits, as every Tackler project ID is
(docs/fast.md, "Opaque, random IDs").

### How to run it

Open **Cloud Shell** in the seed project. Check `go version` (1.21 or later fetches the pinned
toolchain from `go.mod`, checked against Go's checksum database). The repository is private, so
sign in to GitHub for the clone, and read the repository's and its owner's GitHub IDs (stage 0
trusts only runs of that repository and owner) before signing out.
The GitHub sign-in is throwaway: its settings and the git credential helper live in temporary
files, nothing is kept in your home directory, and the token expires without refresh.
`gh auth setup-git --force` comes first, so the sign-in doesn't ask about the credential helper.

```
export GH_CONFIG_DIR=$(mktemp -d)
export GIT_CONFIG_GLOBAL=$(mktemp)
gh auth setup-git --hostname github.com --force
gh auth login --hostname github.com --git-protocol https --web --expiring
gh repo clone tunnel49/tackler -- --depth 1
export REPO=tunnel49/tackler
read -r REPO_ID OWNER_ID < <(gh api "repos/$REPO" --jq '"\(.id) \(.owner.id)"'); export REPO_ID OWNER_ID
gh auth logout --hostname github.com
cd tackler
export PROJECT=$(gcloud config get-value project)
export ORG=$(gcloud projects get-ancestors "$PROJECT" --format='value(id)' | tail -n1)
export BILLING=$(gcloud billing projects describe "$PROJECT" --format='value(billingAccountName.basename())')
read -r -p 'Alert address (as GCP_ALERT_EMAIL): ' ALERT_EMAIL; export ALERT_EMAIL
echo "project $PROJECT, organization $ORG, billing $BILLING, repository $REPO_ID, owner $OWNER_ID"
PLAN=1 go run ./cmd/gcp-bootstrap
```

`PROJECT`, `ORG`, `BILLING`, `REPO_ID`, `OWNER_ID` (these two digits only) and `ALERT_EMAIL`
(the essential contacts' address, the same as the repository variable `GCP_ALERT_EMAIL`; the
program passes it to stage 0 in OpenTofu's environment and never prints it) are needed;
`REPO` defaults to `tunnel49/tackler`. A missing or malformed one stops it before any call,
naming each. `PROJECT` must be `t49-<6>`, which stage 0 checks.

`PLAN=1` previews: it prints the names, the plan of the whole of stage 0, where the
state will go (place and key; stage 0 picks FAST's buckets' names, so a new organization's
preview names them by label), the stages' states it would start (only the missing ones) and the
repository variables, and changes nothing in Google
Cloud (it does write its work directory, below: the names, the downloaded release, a copy of the
code). Read the plan. Then run it:

```
go run ./cmd/gcp-bootstrap
```

It prints the same, OpenTofu's apply output, `State moved into gs://<bucket>/0-org-setup/.` and
the variables.

### Setting the printed variables

In GitHub: `tunnel49/tackler` → Settings → Secrets and variables → Actions → Variables, one for
each printed line (none is secret):

| Variable | What it is | Reaches the stage as |
|---|---|---|
| `GCP_WIF_PROVIDER` | The workload identity provider Plan and Apply sign in with | (the sign-in) |
| `GCP_SEED_PROJECT` | The seed project's ID | `SEED_PROJECT` → `seed_project` |
| `GCP_STATE_BUCKET` | The state bucket | `STATE_BUCKET` → `state_bucket` |
| `GCP_KMS_KEYRING` | The key ring, `projects/<p>/locations/<l>/keyRings/<r>` | `KEYRING` → `kms_key_ring` |
| `GCP_SEED_PROJECT_NUMBER` | The seed project's number | `SEED_PROJECT_NUMBER` → `seed_project_number` |
| `GCP_ORG_ID` | The organization's ID | `ORG_ID` → `org_id` |
| `GCP_BILLING_ACCOUNT` | The billing account | `BILLING_ACCOUNT` → `billing_account` |

Also set one the program doesn't print, since it is not in Google Cloud:

| Variable | What it is | Reaches the stage as |
|---|---|---|
| `GCP_ALERT_EMAIL` | The address Google's security, billing and outage mail goes to (essential contacts). An outside address, not a group: Cloud Identity Free has no mailboxes, and a group member would get the group's roles. Kept out of the repository; no plan text shows it | `ALERT_EMAIL` → `alert_email` |

All eight are read by Plan and Apply; a stage gets the settings it declares, and a declared one
left unset stops the run with a message naming it (stage 0's Plan stops naming `ALERT_EMAIL`
until it is set). The repository's and
owner's IDs are not variables: the runner's own reach stage 0. Then run **Setup · Plan** for
stage 0.

The first Plan shows no change for stage 0: the run applied all of it, the organization
baseline (`config/gcp/org-setup/`) included: folder `foundation`, the admin groups' roles, the
organization policies, the logs project (`t49-<6>`, named `t49-prod-audit-logs-0`, FAST's name) with its log bucket
`audit-logs`, the organization sink and its grant, the dataset `billing_export`, the essential
contact, the folder `units` with a folder inside it for each unit in
`config/gcp/project-factory/` (`weave`), and the object stage 0 hands on,
`outputs/0-bootstrap.json` (the folders' IDs). So the first Plan goes straight on to the
project factory stage, `2-project-factory`.

**The billing export, by hand, after the bootstrap run.** The API can't turn it on: Console → Billing →
the billing account → Billing export → BigQuery export → Edit settings, for both **Standard
usage cost** and **Detailed usage cost**: project the logs project (`t49-prod-audit-logs-0`), dataset
`billing_export`. Google may ask to turn on an API in the logs project; let it.

**Gaps on a new organization** (not solved yet, `docs/owner-review.md`; not a problem at the
cut-over, where main's state carries these objects):

- Google sets `iam.disableServiceAccountKeyUpload`,
  `iam.automaticIamGrantsForDefaultServiceAccounts` and `storage.uniformBucketLevelAccess`
  itself on a new organization, and creating a policy that exists fails, so that first Apply
  fails at them until adoption (tackler issue 48) or a bootstrap step takes them over.
- Stage 0 makes `foundation`, but the seed project stays where you made it, linked to the
  billing account you linked it to: stage 0 holds it but never moves it or changes its billing.
  main kept the seed project in `foundation`. Moving it in is by hand until that is decided.

### The work directory

`~/.tackler-bootstrap/<PROJECT>/`, readable only by you (Cloud Shell keeps your home directory
across sessions):

- `names.json`: the names, kept from the first preview or run;
- `passphrase` and `terraform.tfstate`: the local state and the passphrase it is encrypted with,
  only between the apply and the read-back (the passphrase is never printed or passed as an
  argument);
- `tofu-<version>.tar.gz` and `bin/tofu`: the checked release;
- `code/`: a fresh copy of your clone's `tofu/0-org-setup/` and `config/` on every run, so a fix
  pulled into the clone between runs is used;
- `done`, once the run finished.

**Don't delete it while a run is under way.** Objects created but not yet in the bucket's state
are only in `terraform.tfstate`; without it (or without its passphrase) only adoption can bring
them back under a state.

### When it stops

A failed step stops it naming the step (planning, applying, moving the state, reading it back,
starting a stage's state, naming the stage),
with OpenTofu's or gcloud's own error above. Fix the cause and **run it again**: it picks up
from what the work directory and the bucket hold.

- A stopped apply (permissions, an API just turned on and not usable yet, an expiring access
  token) leaves a local state: the next run doesn't refuse the objects it created, plans from that
  state and applies what is left.
- A stopped move or read-back keeps the local state; the next run moves it, or, if the state is
  already in the bucket, never moves it again: it only reads it back and cleans up.
- A stopped start of a stage's state (you can't encrypt with that stage's key, say): stage 0's
  state is already in the bucket; fix the cause and run again: it starts only the states still
  missing. A stage's state that can't be looked up, or that holds a resource once started, stops
  it naming the stage.
- `PLAN=1` on a stopped run shows what is left.
- A local state without its passphrase stops it: don't delete one without the other.
- Run again after it finished, it says the organization is already set up, prints the variables
  and changes nothing.
- A random bucket name taken by someone else (very unlikely) fails the apply at the bucket.
  Delete the work directory by hand only if `terraform.tfstate` holds nothing.

## Creating the GitHub Apps

Stage 2 acts on GitHub as the Apps in `config/github/apps/<role>.json`. Signed in at
https://tackler-737222645890.europe-north1.run.app, the page shows each App's checks, one column each with
`✓` or `✗` (Created, Key imported, Installed, Permissions; `⚠` under Installed for an App on
selected repositories only), and the next
step for the first that failed. For each App not created:

1. Follow its row's **create it** link (`/setup?app=<name>`), press **Create** and confirm on
   GitHub. The page then shows one
   string to copy, `<App name>:<code>`. (Stage 2 gives the service every manifest in
   `config/github/apps/`, so a new or changed manifest reaches the page with the next stage 2
   Apply.)
2. Within the hour, run Actions → **Setup · Import an App key** with that string. It first checks
   Cloud KMS (every App's key, a new import job); if that fails the code is not used and the
   same code works once the cause is fixed. Then it checks the App against its manifest and puts
   the App's private key into Cloud KMS (the key labelled `tackler-role=app-<role>`). The key is
   never shown or stored in GitHub. If the hour has passed, the row's Key imported is `✗`:
   delete the App from its row's settings link and create it again (step 1).
3. Install the App on all repositories (the link is on the setup page and in the run's summary).
4. Add `config/github/apps/<role>.client-id`, holding the client ID from the summary, in a PR.

An App that isn't ready yet blocks only the modules that need it. Setup · Plan, on reaching
stage 2, leaves out of the plan each module whose App (or the read-only App, `t49-tackler-plan`,
which every module reads through) has no manifest, no client ID, or no key with an enabled
version, and plans the rest. Its run page has a section "Stage 2-workloads: modules left out"
naming each module, its App, what is missing and where to fix it (the sign-in page's
`/setup?app=<App>`, this page's steps 1 to 4), and its last section says "Left out until their
Apps are ready: …". The same steps reach you as a GitHub issue, "Tackler: steps to take by hand"
(label `tackler:manual` once stage 2 has made it), which each Plan run that reaches stage 2
opens or updates, and closes once nothing is left out. Nothing in a module left out
changes, and Setup · Apply leaves out the same modules, until a new Plan run finds its App ready.
Plan can't see whether an App is installed: a missing installation still stops Apply, after
approval, with GitHub's reason.

## Bringing up the sign-in page

On GitHub and in the browser only; no local checkout. The service comes first: the sign-in App
is created from the service's own setup page, `/setup?app=t49-tackler-signin`, which offers GitHub the App's manifest
(`config/github/apps/signin.json`, given to the service by stage 2).

1. Approve and merge the PR that brings the sign-in service.
2. Setup · Plan runs on the merge and stops at stage 0; start Actions → **Setup · Apply** with
   the plan ID from its run page. Stage 0 makes the APIs, the image repository `tackler`, the
   account `tackler-web`, the secret `github-app-signin` (no version yet) and the grants.
3. Run **Setup · Plan** again; it stops at stage 2 with the service. Start **Setup · Apply**
   with its plan ID: Apply builds the image again, pushes it to the repository and deploys it.
   The service starts without a version of the secret (it reads the secret at each use) and
   says sign-in isn't set up yet.
4. Open https://tackler-737222645890.europe-north1.run.app/ and press **Sign in**: it says the
   sign-in App isn't set up and links to its Create page. Press **Create**, and confirm
   on GitHub. Within the hour, run Actions → **Setup · Import an App key** with the string the
   page shows (`t49-tackler-signin:<code>`). Its client ID and secret go into the secret;
   nothing else is kept.
5. Install the App on the organization (the link is on the setup page, in the run's summary,
   and on the signed-in page while the App isn't installed).
6. Open https://tackler-737222645890.europe-north1.run.app and sign in.

## Untaint an object

When an Apply creates an object but fails before it is done (it couldn't read the object back,
say), OpenTofu marks the object tainted, and every later Plan replaces it. If the live object is
right, clear the taint through Plan and Apply; no console, no other run.

1. Read the failed Apply's log for the tainted objects' addresses (such as
   `google_cloud_run_v2_service.tackler`) and their stage.
2. Start Actions → **Setup · Plan** → **Run workflow** on `main`, with **untaint-stage** the
   stage (such as `2-workloads`) and **untaint** the addresses, separated by spaces.
3. Read the run page. The stage's section lists "Objects Apply will untaint" above the plan,
   which is the plan as it will be once they are untainted (`Changes: untaint only` when that is
   all). If an earlier stage has changes, the run stops: apply that stage first (a Plan without
   the untaint inputs, then Apply), then start step 2 again. If an address is not in the state,
   or not tainted, the run stops naming it.
4. Start **Setup · Apply** with the plan ID. Apply checks the objects again, untaints them,
   plans against the live objects and applies when that plan agrees with the one you read. Its
   run page lists them under "Stage <stage>: untainted".

If Apply's plans disagree after the untaint, nothing else is applied but the objects stay
untainted and the state records the live objects (its message and run page say so): the state
has changed, so the same plan ID can't be used again. Start **Setup · Plan** again without the
untaint inputs, read the new plan, and apply its plan ID.

## When Apply says the plans disagree

Apply plans again against the live objects. When that plan proposes other changes than the one
you approved, Apply applies nothing and changes no live object, but records the live objects in
the stage's state (its log and run page list the differing objects and attributes, by name).
The plan ID can't be applied any more:

1. Start **Setup · Plan** again. Its plan now starts from the live objects, so it shows the
   change they need (such as an update that sets an object changed in the console back to the
   code).
2. Read it, and start **Setup · Apply** with its new plan ID, or change the code first if the
   live value is the one to keep.

If Apply says recording the live objects failed, its log holds OpenTofu's error; the state may
not have been updated. Fix the cause and run **Setup · Plan** again.

## Maintain the state

Moving an address, forgetting an object or bringing one in is done with a maintenance pull
request (spec `state-maintenance`):

1. Any preparation the blocks need (a code change, a rename in `config/`) goes in an earlier,
   normal pull request, with its own `moved` blocks where the change needs them.
2. The maintenance pull request changes only `maintenance.tf` files under `tofu/`, in the stage
   directory (`tofu/<n>-<name>/maintenance.tf`) or a module directory under it, and new
   descriptions in a stage's `imports/` (see "Import an object" below), and only adds: whole
   blocks and new files; it removes or changes no line and deletes or renames no file.
3. Each block has, directly above it, a comment whose first line is `# YYYY-MM-DD: <why>`.
   The comment run directly above a block is its dated comment, so a file's header comment
   is kept apart from the first block's dated comment by a blank line.
   A `removed` block says `lifecycle { destroy = false }`: it forgets the object and leaves it
   in place. An `import` goes only in the stage's own `maintenance.tf`, with its description.
4. ci takes the maintenance track: it checks the blocks and descriptions, lists them on its run
   page and skips the build and the acceptance tests. Once merged, Plan and Apply the stage as
   usual.

Blocks and descriptions stay after their Apply for now; taking them out is done in a normal
pull request.

### Import an object

An object that exists but isn't in a stage's state (made by hand, or by `main`) is imported
from a committed description of it as it is now (spec `stage-import`). Plan never reads the
live object; Apply does, and imports it only when it is exactly as described.

1. **The resource's code.** The object must have its resource in the stage's code. When it is
   new, add the code, the `import` block and the description together in one normal pull
   request; when the code is already there, a maintenance pull request with the block and the
   description is enough.
2. **The block**, in `tofu/<n>-<name>/maintenance.tf`, with its dated comment, `to` one literal
   address and `id` one literal string (no `for_each`):

   ```hcl
   # 2026-12-20: the service made by hand during the outage
   import {
     to = google_cloud_run_v2_service.tackler
     id = "projects/example-seed/locations/europe-north1/services/tackler"
   }
   ```

3. **The description**, `tofu/<n>-<name>/imports/<YYYY-MM-DD>-<name>.json` (a real date, a
   name of lower-case letters, digits and dashes), a JSON object with exactly these keys:
   `to` and `id` as in the block; `provider`, the provider configuration address as the state
   writes it (`provider["registry.opentofu.org/hashicorp/google"]`, `.<alias>` for an aliased
   one; a module's resource gets the root's); `schema_version`; and `attributes`, every
   attribute and nested block of the type, nulls included, exactly as OpenTofu's state holds
   them for the live object. It must be complete: Plan checks it against the provider's schema
   (the type, its schema version and exactly its attribute names) and stops naming what is
   missing or extra. A type with any sensitive attribute can't be imported this way: the
   description is public, as the repository is. One block, one description, paired by `to`.
4. **Plan.** Start **Setup · Plan**. The stage's section says `Changes: import only` (or `yes …`
   when the code changes something too) and lists "Objects Apply will import:" with each
   address and ID above the plan. The plan is planned as if the described objects were already
   in the state: it shows any change the code makes to them, and no import. Read both.
5. **Apply.** Start **Setup · Apply** with the plan ID. Apply reads the live objects while it
   plans, and imports only the sealed objects, with the sealed IDs; its run page lists them
   under `Imported:`.

When Apply says a live object differs from its description, nothing was applied, nothing was
imported and the state wasn't touched. Its log and its run page's "not imported" section name
the object, its description file and the attributes that differ (never their values). The
object changed since it was described, or the description was wrong: describe it as it is now
in a new pull request (a normal one when it changes the description already there: a
maintenance pull request only adds new files), then Plan and Apply again. If Apply says the
new plan imports another object, or a sealed one with another ID, run Setup · Plan again.

## The access sweep (`gcp-bootstrap access`)

### What the sweep does

Only the access of four members (design.md, "Bootstrap program"), on an organization set up
from main:

- **`tackler-bootstrap-ro`, `tackler-resman-ro` and `tackler-workloads-ro`** each end with
  exactly their stage access: read the objects under their own stage's prefix (`0-bootstrap/`,
  `1-resman/`, `2-workloads/`) in the state bucket (and list the bucket's object names, which OpenTofu's init needs),
  and encrypt and decrypt with their own stage's state key (the key labelled
  `tackler-role=state-<n>-<name>`). `tackler-resman-ro` also reads the object stage 0 hands on,
  `outputs/0-bootstrap.json` (given if missing, with stage 0's condition), and nothing else under
  `outputs/`; `tackler-workloads-ro` also reads `outputs/`.
- **The `plan` environment** of the repository ends able to act as the three read-only
  identities and holding the custom role `tacklerKeyLister` (only `cloudkms.cryptoKeys.list` and
  `cloudkms.cryptoKeyVersions.list`) on the key ring.

Every other grant naming one of them on the seed project, the organization, the billing
account, the `units` folder, the key ring and its keys, the state bucket, `gandi-read`,
`gandi-write` and the three read-only accounts is removed: `tackler-bootstrap-ro`'s thirteen
viewer roles, every read-only identity's first-state and lock grants and its read that also
lists the bucket (replaced by the prefix-only one), `tackler-resman-ro`'s read of all of `outputs/` and
its `roles/browser` and `roles/iam.securityReviewer` on the `units` folder, the `plan`
environment's `roles/cloudkms.viewer` on the ring, its signing with the read-only App's key and
its `gandi-read` access. Nothing else is touched: the read-write identities, approved runs, the
admin groups and every other principal. Each change adds or removes one grant; the program never
replaces a whole policy. Main's viewer roles of `tackler-workloads-ro` on the unit folders inside
`units` (stage 1 no longer grants them) are not among them: the owner removes those at the
cut-over.

It **creates nothing**, `tacklerKeyLister` included: stage 0 creates that role. It stops,
changing nothing, when a setting is missing; when the key ring, a stage's state key, the state
bucket, the folder `units` or a read-only account can't be found or is found twice; when
`tacklerKeyLister` is missing or deleted (apply stage 0 first) or allows any permission but
`cloudkms.cryptoKeys.list` and `cloudkms.cryptoKeyVersions.list`, or lacks one of them; or when any read fails. A change that fails stops it before the next
one; run it again after fixing the cause, it picks up from what exists.

### When to run it: at the cut-over, after stage 0's first apply

It removes grants main's own Plan, drift check and stage 1 need. Run it only once the rebuild
has replaced main (the cut-over, `docs/owner-review.md`), in this order:

1. The rebuild's Plan replaces main's. It lists the keys with main's `roles/cloudkms.viewer` on
   the ring, which the `plan` environment still holds.
2. The rebuild's Apply takes over stage 0 and applies it: that creates `tacklerKeyLister` and
   grants it to the `plan` environment.
3. The sweep, first with `PLAN=1`, then for real. Run earlier, it stops on the missing role.
   It adds before it removes, so the `plan` environment never loses the key listing.

### How to run the sweep

Open **Cloud Shell** in the seed project. Check `go version` (1.21 or later fetches the pinned
toolchain from `go.mod`, checked against Go's checksum database). The repository is private, so
sign in to GitHub for the clone only:

```
export GH_CONFIG_DIR=$(mktemp -d)
export GIT_CONFIG_GLOBAL=$(mktemp)
gh auth setup-git --hostname github.com --force
gh auth login --hostname github.com --git-protocol https --web --expiring
gh repo clone tunnel49/tackler -- --depth 1
gh auth logout --hostname github.com
cd tackler
export PROJECT=$(gcloud config get-value project)
export ORG=$(gcloud projects get-ancestors "$PROJECT" --format='value(id)' | tail -n1)
export BILLING=$(gcloud billing projects describe "$PROJECT" --format='value(billingAccountName.basename())')
echo "project $PROJECT, organization $ORG, billing $BILLING"
PLAN=1 go run ./cmd/gcp-bootstrap access
```

The three `export` lines read the settings from Google (as on main); if one is empty the
program stops before any call. `REPO` defaults to `tunnel49/tackler`.

`PLAN=1` only reads and prints every grant a run would add (`+`) or remove (`-`), under a
heading per object, each naming the role, the object, the member and any condition title, and
ends with how many changes a run would make. Read the removals. Then run it:

```
go run ./cmd/gcp-bootstrap access
```

It prints the same lines as it makes each change (all additions first, then the removals) and
ends with `<n> changes made.`; run again, it says `No changes: everything already matches.`
To undo, grant back by hand from the preview's lines.
