# Bootstrap program

`gcp-bootstrap` (`cmd/gcp-bootstrap`, logic in `internal/bootstrap`; spec
`openspec/specs/bootstrap-program`) is the one-time program an organization admin runs by hand
in Cloud Shell. It is the run allowed to change access outside any stage's state.

## What it does now

Only the access of four members (design.md, "Bootstrap program"):

- **`tackler-bootstrap-ro`, `tackler-resman-ro` and `tackler-workloads-ro`** each end with
  exactly their stage access: read the objects under their own stage's prefix (`0-bootstrap/`,
  `1-resman/`, `2-workloads/`) in the state bucket, without listing the bucket's object names,
  and encrypt and decrypt with their own stage's state key (the key labelled
  `tackler-role=state-<n>-<name>`). `tackler-workloads-ro` also reads `outputs/`.
- **The `plan` environment** of the repository ends able to act as the three read-only
  identities and holding the custom role `tacklerKeyLister` (only `cloudkms.cryptoKeys.list`)
  on the key ring.

Every other grant naming one of them on the seed project, the organization, the billing
account, the `units` folder, the key ring and its keys, the state bucket, `gandi-read`,
`gandi-write` and the three read-only accounts is removed: `tackler-bootstrap-ro`'s thirteen
viewer roles, every read-only identity's first-state and lock grants and its read that also
lists the bucket (replaced by the prefix-only one), `tackler-resman-ro`'s read of `outputs/` and
its `roles/browser` and `roles/iam.securityReviewer` on the `units` folder, the `plan`
environment's `roles/cloudkms.viewer` on the ring, its signing with the read-only App's key and
its `gandi-read` access. Nothing else is touched: the read-write identities, approved runs, the
admin groups and every other principal. Each change adds or removes one grant; the program never
replaces a whole policy.

It **creates nothing**, `tacklerKeyLister` included: stage 0 creates that role. It stops,
changing nothing, when a setting is missing; when the key ring, a stage's state key, the state
bucket, the folder `units` or a read-only account can't be found or is found twice; when
`tacklerKeyLister` is missing or deleted (apply stage 0 first) or allows any permission but
`cloudkms.cryptoKeys.list`; or when any read fails. A change that fails stops it before the next
one; run it again after fixing the cause, it picks up from what exists.

## When to run it: at the cut-over, after stage 0's first apply

It removes grants main's own Plan, drift check and stage 1 need. Run it only once the rebuild
has replaced main (the cut-over, `docs/owner-review.md`), in this order:

1. The rebuild's Plan replaces main's. It lists the keys with main's `roles/cloudkms.viewer` on
   the ring, which the `plan` environment still holds.
2. The rebuild's Apply takes over stage 0 and applies it: that creates `tacklerKeyLister` and
   grants it to the `plan` environment.
3. This program, first with `PLAN=1`, then for real. Run earlier, it stops on the missing role.
   It adds before it removes, so the `plan` environment never loses the key listing.

## How to run it

Open **Cloud Shell** in the seed project. Check `go version` (1.21 or later fetches the pinned
toolchain from `go.mod`, checked against Go's checksum database). The repository is private, so
sign in to GitHub for the clone only:

```
gh auth login --hostname github.com --git-protocol https --web --expiring
gh repo clone tunnel49/tackler -- --depth 1
gh auth logout --hostname github.com
cd tackler
export PROJECT=$(gcloud config get-value project)
export ORG=$(gcloud projects get-ancestors "$PROJECT" --format='value(id)' | tail -n1)
export BILLING=$(gcloud billing projects describe "$PROJECT" --format='value(billingAccountName.basename())')
echo "project $PROJECT, organization $ORG, billing $BILLING"
PLAN=1 go run ./cmd/gcp-bootstrap
```

The three `export` lines read the settings from Google (as on main); if one is empty the
program stops before any call. `REPO` defaults to `tunnel49/tackler`.

`PLAN=1` only reads and prints every grant a run would add (`+`) or remove (`-`), under a
heading per object, each naming the role, the object, the member and any condition title, and
ends with how many changes a run would make. Read the removals. Then run it:

```
go run ./cmd/gcp-bootstrap
```

It prints the same lines as it makes each change (all additions first, then the removals) and
ends with `<n> changes made.`; run again, it says `No changes: everything already matches.`
To undo, grant back by hand from the preview's lines.

## What main's program did that waits for a later change

Main's program also enabled the seed project's APIs, created (or undeleted and set back) the
identity pool and provider, created the key ring, stage 0's state key, the state bucket (with its
settings, `outputs/1-resman.json` and the removal of the legacy reader bindings), folder `units`
and stage 0's two accounts, granted `tackler-bootstrap-rw` its impersonation and roles, set two
org policies and printed the repository variables.

Stage 0 now declares all of these objects itself, the seed project's APIs and folder `units`
included, and names in `tofu/0-bootstrap/bootstrap.targets` the ones a first run on a new
organization creates (design.md, "Stage 0"; spec `bootstrap-targets`). The program does not run
it yet: a later change ("the bootstrap program from nothing") makes it run stage 0's own code
once, `tofu plan`/`apply -target-file=bootstrap.targets` on a temporary local backend, move the
state into the new bucket and print the repository variables, with no creation logic of its
own. The org policies come with the organization baseline. Until then this program needs an
organization set up from main.
