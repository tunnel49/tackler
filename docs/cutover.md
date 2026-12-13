# The cut-over (`gcp-bootstrap cutover`)

**Follow only this page's commands for the cut-over**, in the order of
[The cut-over, step by step](#the-cut-over-step-by-step) just below. Don't run the commands in
`docs/bootstrap.md`: they clone the default branch, which is main's code until step 3, and
without `PLAN=1` they run main's bootstrap for real.

This page exists only on branch `cutover-takes-over-main`, with the job itself (a third argument
of `gcp-bootstrap`, beside the new-organization run and the access sweep of `docs/bootstrap.md`).

Run once, by an organization admin, to take an organization set up from main over (change
`cutover-takes-over-main`). Main's code and the rebuild declare the same objects at partly
different addresses, and main's states are encrypted under names the rebuild can't read; without
this job the rebuild's first Plan would recreate or destroy objects that exist.

**It runs from its own branch.** The job is in branch `cutover-takes-over-main` only, which is
never merged: once the cut-over is done it has no further use. Clone that branch to run it.
Before the run, `spec-first` is renamed `main` (step 3 below); the branch's pull request then
targets `main` and is closed unmerged.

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
   --format='value(projectNumber)'` in Cloud Shell) and `GCP_ALERT_EMAIL` (see `docs/bootstrap.md`, "Setting the
   printed variables"; keep main's if it is set).
7. **Plan and Apply stage 0** (GitHub: Actions → `Setup · Plan` → Run workflow, from `main`).
   The Plan shows the in-place changes, the replaced grants, the destroys and the creates the
   cut-over listed, and nothing else. Read it, then run `Setup · Apply` with its plan ID, from
   `main`.
8. **The access sweep** (Cloud Shell): in the cut-over's clone (or the block under
   [How to run the sweep](bootstrap.md#how-to-run-the-sweep), which after step 3 clones the rebuild),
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

## What the cut-over does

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

## How to run the cut-over

This is step 4. Do steps 1 to 3 first: disable main's workflows and rename the branches.
The clone below still names the branch `cutover-takes-over-main`, since the cut-over is on that
branch only, not on the renamed `main`. Open **Cloud Shell** in the seed project and run:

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

## When the cut-over stops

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
