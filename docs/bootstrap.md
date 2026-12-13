# Bootstrap program

`gcp-bootstrap` (`cmd/gcp-bootstrap`, logic in `internal/bootstrap`; spec
`openspec/specs/bootstrap-program`) is the one-time program an organization admin runs by hand
in Cloud Shell. It is the run allowed to change Google Cloud outside any stage's state. It has
three jobs, named by its argument:

- **no argument: set up a new organization** (below). For an organization that has only the
  seed project, billing and your access: it runs stage 0's own code once, limited to
  `tofu/0-bootstrap/bootstrap.targets`, moves stage 0's state into the new state bucket and
  prints the repository variables, so that Plan and Apply can take stage 0 over.
- **`access`: the access sweep**, a cut-over job for an organization set up from main, run after
  stage 0's first Apply: it leaves the three read-only identities and the `plan` environment with
  exactly stage 0's minimal access.
- **`cutover`: the cut-over** (below), the one-off that takes an organization set up from main
  over: it rewrites main's three OpenTofu states into the rebuild's layout and encryption and
  changes nothing else. It exists only on its own branch, `cutover-takes-over-main` (below).

Any other argument prints the usage and stops before any call. Each job run on the wrong
organization stops before changing anything: the new-organization run refuses an organization
that already has Tackler's objects, the sweep and the cut-over stop on the missing key ring or
keys.

**Cutting over from main?** Follow [The cut-over, step by step](#the-cut-over-step-by-step)
at the end of this page, and only its commands. Don't run the commands under "Setting up a new
organization": they clone the default branch, which is main's code until the cut-over's step 3,
and without `PLAN=1` they run main's bootstrap for real.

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
5. Plans stage 0's code from your clone, limited to `bootstrap.targets`, prints the plan and
   applies exactly that saved plan, with a local state encrypted with a one-time random
   passphrase.
6. Moves the state into `gs://<bucket>/0-bootstrap/`, encrypted with stage 0's state key (the
   key labelled `tackler-role=state-0-bootstrap`), reads it back with that key alone, and only
   then deletes the local state and the passphrase.
7. Starts the states of `1-resman` and `2-workloads`: for each one not yet in the bucket, writes
   an empty state at `gs://<bucket>/<stage>/` with OpenTofu, encrypted with that stage's own
   state key (the key labelled `tackler-role=state-<stage>`), and reads it back with that key
   alone; it must hold no resource. A state already there is left as it is, and the program
   never runs OpenTofu against it. From then on Plan and Apply manage each state.
8. Prints the repository variables to set.

It creates nothing itself: every object comes from stage 0's code, the stages' states from
OpenTofu, and its own `gcloud` calls only read. It needs your access: organization admin and owner of the seed project (as on main).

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
export ALERT_EMAIL=$(gh variable get GCP_ALERT_EMAIL --repo "$REPO")
gh auth logout --hostname github.com
cd tackler
export PROJECT=$(gcloud config get-value project)
export ORG=$(gcloud projects get-ancestors "$PROJECT" --format='value(id)' | tail -n1)
export BILLING=$(gcloud billing projects describe "$PROJECT" --format='value(billingAccountName.basename())')
echo "project $PROJECT, organization $ORG, billing $BILLING, repository $REPO_ID, owner $OWNER_ID"
PLAN=1 go run ./cmd/gcp-bootstrap
```

`PROJECT`, `ORG`, `BILLING`, `REPO_ID` and `OWNER_ID` are needed (the last two digits only);
`REPO` defaults to `tunnel49/tackler`. A missing or malformed one stops it before any call,
naming each. `PROJECT` must be `t49-<6>`, which stage 0 checks.

`PLAN=1` previews: it prints the names, stage 0's plan limited to the bootstrap set, where the
state will go (bucket and key), the stages' states it would start (only the missing ones) and the
repository variables, and changes nothing in Google
Cloud (it does write its work directory, below: the names, the downloaded release, a copy of the
code). Read the plan. Then run it:

```
go run ./cmd/gcp-bootstrap
```

It prints the same, OpenTofu's apply output, `State moved into gs://<bucket>/0-bootstrap/.` and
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
until it is set; the bootstrap program's own run needs no address). The repository's and
owner's IDs are not variables: the runner's own reach stage 0. Then run **Setup · Plan** for
stage 0.

The first Plan shows stage 0's changes outside the bootstrap set, among them the folder `units`
and the object stage 0 hands on to stage 1, `outputs/0-bootstrap.json` (the folder's ID);
Apply writes them. Until then a Plan of stage 1 stops with `stage 0 has handed nothing on yet`;
the run after that Apply reaches stage 1. On an organization whose stage 0 was applied before
stage 0 handed anything on, a Plan run likewise shows a stage 0 change first (the object and its
two grants) and stops there; stage 1 is planned in the run after its Apply. The same goes for an
organization whose stage 0 was applied before `tackler-resman-rw`'s `outputs/` grants were
narrowed (it now writes only `outputs/1-resman.json` and reads `outputs/0-bootstrap.json`). Stage
1's first Plan shows a folder inside `units` for each unit in `config/gcp/units.yaml` (`weave`),
its grants to `tackler-workloads-rw` and `outputs/1-resman.json`.

Stage 0's first Plan also shows the organization baseline (`config/gcp/org.yaml`): folder
`foundation`, the admin groups' roles, the organization policies, the logs project
(`t49-<6>`, named `t49-logs`) with its log bucket `audit-logs`, the organization sink and its
grant, the dataset `billing_export` and the essential contact. The Cloud Identity groups it
grants to must exist first (made by hand; only admin accounts as members).

**The billing export, by hand, after that Apply.** The API can't turn it on: Console → Billing →
the billing account → Billing export → BigQuery export → Edit settings, for both **Standard
usage cost** and **Detailed usage cost**: project the logs project (`t49-logs`), dataset
`billing_export`. Google may ask to turn on an API in the logs project; let it.

**Gaps on a new organization** (not solved yet, `docs/owner-review.md`; not a problem at the
cut-over, where main's state carries these objects):

- Google sets `iam.disableServiceAccountKeyUpload`,
  `iam.automaticIamGrantsForDefaultServiceAccounts` and `storage.uniformBucketLevelAccess`
  itself on a new organization, and creating a policy that exists fails, so that first Apply
  fails at them until adoption (tackler issue 48) or a bootstrap step takes them over.
- Stage 0 makes `foundation`, but the seed project stays where you made it; main kept the seed
  project in `foundation`. Moving it in is by hand until that is decided.

### The work directory

`~/.tackler-bootstrap/<PROJECT>/`, readable only by you (Cloud Shell keeps your home directory
across sessions):

- `names.json`: the names, kept from the first preview or run;
- `passphrase` and `terraform.tfstate`: the local state and the passphrase it is encrypted with,
  only between the apply and the read-back (the passphrase is never printed or passed as an
  argument);
- `tofu-<version>.tar.gz` and `bin/tofu`: the checked release;
- `code/`: a fresh copy of your clone's `tofu/0-bootstrap/` and `config/` on every run, so a fix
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

## The access sweep (`gcp-bootstrap access`)

### What the sweep does

Only the access of four members (design.md, "Bootstrap program"), on an organization set up
from main:

- **`tackler-bootstrap-ro`, `tackler-resman-ro` and `tackler-workloads-ro`** each end with
  exactly their stage access: read the objects under their own stage's prefix (`0-bootstrap/`,
  `1-resman/`, `2-workloads/`) in the state bucket, without listing the bucket's object names,
  and encrypt and decrypt with their own stage's state key (the key labelled
  `tackler-role=state-<n>-<name>`). `tackler-resman-ro` also reads the object stage 0 hands on,
  `outputs/0-bootstrap.json` (given if missing, with stage 0's condition), and nothing else under
  `outputs/`; `tackler-workloads-ro` also reads `outputs/`.
- **The `plan` environment** of the repository ends able to act as the three read-only
  identities and holding the custom role `tacklerKeyLister` (only `cloudkms.cryptoKeys.list`)
  on the key ring.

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
`cloudkms.cryptoKeys.list`; or when any read fails. A change that fails stops it before the next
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

## The cut-over (`gcp-bootstrap cutover`)

Run once, by an organization admin, to take an organization set up from main over (change
`cutover-takes-over-main`). Main's code and the rebuild declare the same objects at partly
different addresses, and main's states are encrypted under names the rebuild can't read; without
this job the rebuild's first Plan would recreate or destroy objects that exist.

**It runs from its own branch.** The job is in branch `cutover-takes-over-main` only, which is
never merged: once the cut-over is done it has no further use. Clone that branch to run it.
Before the run, `spec-first` is renamed `main` (step 3 below); the branch's pull request then
targets `main` and is closed unmerged.

### What the cut-over does

1. Checks its settings (the new-organization run's: `PROJECT`, `ORG`, `BILLING`, `REPO_ID`,
   `OWNER_ID`, `REPO`; and `ALERT_EMAIL`, the address of stage 0's essential contact, main's
   `GCP_ALERT_EMAIL`) before any call, and downloads and checks the pinned OpenTofu. It gives
   the alert address to stage 0's rehearsal only and never prints it.
2. Finds the seven keys stage 0 finds by label (three state keys, four App keys), the accounts
   `tackler-bootstrap-ro` and `tackler-bootstrap-rw` and the state bucket (which must keep
   previous versions), and checks that no stage's state is locked.
3. Reads main's three states (`<stage>/default.tfstate` in the bucket) with the rebuild's
   encryption and main's as fallback.
4. Rehearses on a local copy, encrypted with a one-time passphrase in its work directory: moves
   the entries the rebuild keys differently, drops data sources from the states, refreshes stage
   0 against the live objects with the rebuild's stage 0 code, plans stage 0 as Plan will, and
   imports into stage 0 each object stage 0 declares that exists live but is in no state, the
   organization baseline included (with main's stage 0 state empty or missing, all of it): the
   folder `foundation` by name, the logs project by its label `tackler-role=audit-logs` or as
   main's `t49-logs` in `foundation` (and `random_string.logs` as its ID's suffix, with stage 0's
   settings), what is in it, the audit sink, the organization policies set on the organization,
   the groups' grants and the essential contact whose address is `ALERT_EMAIL`. It only reads
   (`gcloud … describe`, `list`, `get-iam-policy`; the billing dataset with `bq show`, the
   Cloud SDK's bq CLI, which Cloud Shell has) and creates no Google Cloud object: what isn't
   live is left for stage 0's first Apply.
5. Prints, per stage, every change: moves (`old → new`), imports (`address = ID`), data sources
   dropped, what the first Apply will create, change in place, replace or destroy (flagged ⚠,
   every destroy stage 0's first Plan makes included),
   and where the state will be written, with which key, and which version of main's state is
   kept.
6. Without `PLAN=1`, and only after a preview of the same seed project that read the same states
   and showed the same changes: writes each stage's state with the rebuild's encryption alone,
   reads it back, printing `Written and read back: gs://…/<stage>/default.tfstate` for each,
   and ends with `Main's states are taken over`. Each copy to the bucket succeeds only at the
   generation of the object it read (none, for a missing state), so a state written by anyone
   else meanwhile is never written over. Main's last state of each stage
   stays in the bucket as the object's previous version (printed), readable with main's
   encryption: that is the way back.

Main-only entries (main's six `random_string.key[*]`) and the read-only grants the rebuild drops
stay in the states: stage 0's first Apply deletes them, and its Plan shows them. Main's
organization baseline is kept where it is: stage 0 manages it.

### How to run the cut-over

Open **Cloud Shell** in the seed project, as for the other jobs, and clone the cut-over's
branch:

```
export GH_CONFIG_DIR=$(mktemp -d)
export GIT_CONFIG_GLOBAL=$(mktemp)
gh auth setup-git --hostname github.com --force
gh auth login --hostname github.com --git-protocol https --web --expiring
gh repo clone tunnel49/tackler -- --depth 1 --branch cutover-takes-over-main
export REPO=tunnel49/tackler
read -r REPO_ID OWNER_ID < <(gh api "repos/$REPO" --jq '"\(.id) \(.owner.id)"'); export REPO_ID OWNER_ID
export ALERT_EMAIL=$(gh variable get GCP_ALERT_EMAIL --repo "$REPO")
gh auth logout --hostname github.com
cd tackler
git branch --show-current
export PROJECT=$(gcloud config get-value project)
export ORG=$(gcloud projects get-ancestors "$PROJECT" --format='value(id)' | tail -n1)
export BILLING=$(gcloud billing projects describe "$PROJECT" --format='value(billingAccountName.basename())')
echo "project $PROJECT, organization $ORG, billing $BILLING, repository $REPO_ID, owner $OWNER_ID"
PLAN=1 go run ./cmd/gcp-bootstrap cutover
```

If you already have a clone (in `~/tackler`, say of `main`), move it aside first
(`mv ~/tackler ~/tackler-main`): the clone above needs the directory, and `git branch
--show-current` must print `cutover-takes-over-main`. Stop if it prints anything else.

`ALERT_EMAIL` is main's `GCP_ALERT_EMAIL` (the `echo` leaves it out: it is a personal address).
If main has none (`gh variable get` fails), set it by hand (`read -r ALERT_EMAIL; export ALERT_EMAIL`) to the address the
organization's essential contact has now (Google Cloud console → IAM & Admin → Essential
contacts); another address would replace the contact, and the cut-over stops on that.

`PLAN=1` previews: it prints the lines above and changes nothing (it records what it read and
showed in its work directory, `~/.tackler-bootstrap/<PROJECT>/cutover/`, and leaves no copy of a
state behind). Read every line, the flagged ones above all. Then run it, in the same Cloud
Shell session and directory (it needs the same settings; if the session was restarted, run the
block above again from `export GH_CONFIG_DIR`, after `mv ~/tackler ~/tackler-old`, and preview
again):

```
go run ./cmd/gcp-bootstrap cutover
```

It prints the same lines and ends with `Main's states are taken over`.

### When the cut-over stops

It stops with a non-zero exit, naming the cause and changing nothing, when:

- a setting is missing or malformed (`ALERT_EMAIL` included), or the downloaded OpenTofu doesn't
  match its pin;
- one of the seven keys is missing or found twice, or `tackler-bootstrap-ro` or
  `tackler-bootstrap-rw` is missing (it never creates them: make them first, the way they were
  made on main);
- the bucket keeps no previous versions, a stage's state is locked (`<stage>/default.tflock`: a
  run of main's is under way or crashed), or a state can be read with neither encryption;
- a state holds an address it can't place, or stage 0's rehearsed Plan fails or would replace or
  destroy anything but a grant or an object the rebuild doesn't manage, or would create an
  object of a type it can't look up live (as every object of the organization baseline is when
  main's stage 0 state is empty or missing), or a read that looks an object up live fails for
  another reason than the object not existing;
- the logs project is live and in no state, but its ID isn't `t49-` and six lowercase letters or
  digits (stage 0's `random_string.logs` can't hold it, so its first Plan would replace the
  project);
- there was no preview, a state was written since the preview, or the changes differ from it:
  run `PLAN=1` again, read it, then run it again.

A run that stops while writing (a write or read-back that fails, a state written by someone else
between its read and its write) names the stage, and the stages it already wrote and read back.
**Run it again** after fixing the cause: each stage already written and read back is left alone,
and the rest are written. `PLAN=1` after a stopped run lists such a stage as `already taken
over`, with no change lines, and previews the rest; that preview is then the one the run follows.
A stage whose state reads with the rebuild's encryption alone but doesn't hold the entries the
preview showed (a write whose read-back failed) stops `PLAN=1`, naming the stage and the entries:
check it, restore main's state (the object's previous version, printed by the run) to take it
over again, then preview again. Run again after it finished, it says the
states are already taken over and changes nothing.

## The cut-over, step by step

Every step is done in GitHub's web UI or in Cloud Shell in a browser. Rollback until step 7:
rename the branches back (`main` → `spec-first`, `main-before-rebuild` → `main`) if step 3 was
done, restore each state object's previous version (printed by step 5) if step 5 ran, enable
main's workflows and keep running main.

1. **Inventory** (read only, Cloud Shell): read what the cut-over and the first Plans depend on,
   items Q-1 to Q-14 of the mapping (`docs/owner-review.md`, "To check on the first real run"):
   names, main's states and locks, the seven keys, folder `weave` and `outputs/1-resman.json`,
   the accounts, pool and provider, the bucket, the IAM policies, custom roles, leftovers, the
   seed APIs, main's baseline objects and the Gandi secrets.
2. **Stop main's workflows** (GitHub: `tunnel49/tackler` → Actions → each of `Setup · Plan`,
   `Setup · Apply`, `Setup · Check for drift` and `Setup · Import an App key` → `…` → Disable
   workflow). Check that no run is in progress. From here on nothing but the cut-over writes the
   states.
3. **Make the rebuild `main`** (GitHub: Settings → Branches, or the branch list's rename;
   decided 2026-12-13): rename `main` to `main-before-rebuild`, then `spec-first` to `main`,
   and make `main` the default branch again (Settings → General → Default branch: the default
   follows the first rename). Google trusts Plan and Apply runs from `main` only, so the rebuild's Plan and Apply run from
   there from now on. Done before the cut-over so that a plain clone gets the rebuild; it
   changes no commit, and the cut-over runs from its own branch whatever the names. Leave the
   workflows disabled (GitHub keeps a workflow's enabled state by its file's path, which the
   rebuild shares, so step 2's still holds). GitHub moves the pull requests that targeted
   `spec-first`, the cut-over branch's included, to `main`; the cut-over's stays unmerged.
4. **Preview** (Cloud Shell): the whole block under
   [How to run the cut-over](#how-to-run-the-cut-over), which signs in, clones the branch
   `cutover-takes-over-main`, reads the settings and ends with `PLAN=1 go run
   ./cmd/gcp-bootstrap cutover`. It changes nothing. Read it.
5. **Run** (Cloud Shell, same session and directory): `go run ./cmd/gcp-bootstrap cutover`.
   Note the kept versions it prints. Then close the cut-over branch's pull request unmerged,
   and in Actions enable `Setup · Plan` and `Setup · Apply` (leave `Setup · Check for drift`
   and `Setup · Import an App key` disabled).
6. **Set the new variables** (GitHub: Settings → Secrets and variables → Actions → Variables):
   `GCP_SEED_PROJECT_NUMBER` (`gcloud projects describe "$PROJECT"
   --format='value(projectNumber)'` in Cloud Shell) and `GCP_ALERT_EMAIL` (see "Setting the
   printed variables"; keep main's if it is set).
7. **Plan and Apply stage 0** (GitHub: Actions → `Setup · Plan` → Run workflow, from `main`).
   The Plan shows the in-place changes, the replaced grants, the destroys and the creates the
   cut-over listed, and nothing else. Read it, then run `Setup · Apply` with its plan ID, from
   `main`.
8. **The access sweep** (Cloud Shell): in the cut-over's clone (or the block under
   [How to run the sweep](#how-to-run-the-sweep), which after step 3 clones the rebuild),
   `PLAN=1 go run ./cmd/gcp-bootstrap access`, read it, then
   `go run ./cmd/gcp-bootstrap access`.
9. **Plan and Apply stage 1**, as in step 7. Its first Apply writes over main's placeholder
   `outputs/1-resman.json`.
10. **Plan and Apply stage 2**, as in step 7.
11. **Delete main's old variables** (GitHub: Settings → Secrets and variables → Actions →
    Variables), which main's workflows read and the rebuild's don't: `GCP_FOUNDATION_FOLDER`,
    `GCP_UNITS_FOLDER`, `READONLY_KEY_VERSION`, `REPOS_KEY_VERSION`, `LABELS_KEY_VERSION` and
    `PLANNING_KEY_VERSION`. Keep `GCP_WIF_PROVIDER`, `GCP_SEED_PROJECT`, `GCP_STATE_BUCKET`,
    `GCP_KMS_KEYRING`, `GCP_ORG_ID`, `GCP_BILLING_ACCOUNT` and `GCP_ALERT_EMAIL`, which both
    read, and `GCP_SEED_PROJECT_NUMBER` (step 6).
