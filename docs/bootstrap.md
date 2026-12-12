# Bootstrap program

`gcp-bootstrap` (`cmd/gcp-bootstrap`, logic in `internal/bootstrap`; spec
`openspec/specs/bootstrap-program`) is the one-time program an organization admin runs by hand
in Cloud Shell. It is the run allowed to change access outside any stage's state.

## What it does now

Only the access of two members (design.md, "Bootstrap program"):

- **`tackler-bootstrap-ro`** ends with exactly stage 0's minimal access: read the objects under
  `0-bootstrap/` in the state bucket (plus listing object names) and encrypt and decrypt with
  stage 0's state key (the key labelled `tackler-role=state-0-bootstrap`).
- **The `plan` environment** of the repository ends able to act as `tackler-bootstrap-ro`.

Every other grant naming either of them on the seed project, the organization, the billing
account, the key ring and its keys, the state bucket, `gandi-read`, `gandi-write` and
`tackler-bootstrap-ro`'s own account is removed: main's thirteen viewer roles, its first-state
and lock grants, the `plan` environment's key ring listing, its signing with the read-only App's
key and its `gandi-read` access. Nothing else is touched: other identities, approved runs, the
admin groups, the `plan` environment's right to act as `tackler-resman-ro` and
`tackler-workloads-ro`.

It **creates nothing**. It stops, changing nothing, when a setting is missing, when the seed
project, the key ring, stage 0's state key, the state bucket or `tackler-bootstrap-ro` can't be
found or is found twice, or when any read fails. A change that fails stops it before the next
one; run it again after fixing the cause, it picks up from what exists.

## When to run it: at the cut-over

It removes grants main's own Plan and drift check need. Run it only once the rebuild's Plan has
replaced main's (the cut-over, `docs/owner-review.md`); before that, it breaks main.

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
org policies and printed the repository variables. None of that is here yet; it comes back as a
later change ("the bootstrap program from nothing"). Until then this program needs an
organization set up from main.
