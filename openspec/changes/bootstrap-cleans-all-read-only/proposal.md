# Proposal

## Why

The bootstrap program (change `bootstrap-minimal-access`) cleans up only stage 0's read-only
identity and leaves the other two with main's extra grants (first-state and lock grants,
`tackler-resman-ro`'s read of `outputs/` and its roles on the `units` folder), which stage 0
can't remove because its grants are additive. The owner replaced that choice in the review
(`docs/owner-review.md`, "Replaced"): the program cleans up all three read-only identities. Two
later changes also moved the target the program converges to: read-only identities no longer
list the bucket (`stage-0-grants-by-reference`), and the `plan` environment now holds the custom
role `tacklerKeyLister` on the key ring (`plan-finds-keys-by-label`), which the program today
would remove as an extra grant.

## What Changes

- **All three read-only identities end with exactly their stage access** (`stage-access`):
  `tackler-bootstrap-ro`, `tackler-resman-ro` and `tackler-workloads-ro` each read the objects
  under their own stage's prefix and use their own stage's state key; `tackler-workloads-ro`
  also reads `outputs/`. Every other grant naming them on the objects the program reads goes, by
  the same sweep as today: main's viewer roles, every first-state and lock grant,
  `tackler-resman-ro`'s `outputs/` read, its `roles/browser` and `roles/iam.securityReviewer` on
  the `units` folder.
- **The program reads the `units` folder's access** (found by name under the organization, as
  main's program found it) and the accounts of the two other read-only identities.
- **No bucket listing for read-only identities:** the wanted bucket grant is the prefix-only
  one stage 0 now gives; main's grant that also lists the bucket is removed.
- **The `plan` environment ends able to act as all three read-only identities and holding
  `tacklerKeyLister` on the key ring**, and nothing else on those objects: main's
  `roles/cloudkms.viewer` on the ring goes (after the key listing role is granted).
- **The program still creates nothing:** `tacklerKeyLister` is created by stage 0; the program
  stops, changing nothing, when the role is missing (saying stage 0 must be applied first) or
  allows more than `cloudkms.cryptoKeys.list`. Missing or doubled kept objects now include the
  `units` folder, stage 1's and 2's state keys and the other two read-only accounts.
- **One grant per call, never a whole policy:** stated as a requirement now (as the program
  already works), ahead of the owner's general rule in a later change.
- Docs: `docs/bootstrap.md`, `docs/design.md`, `CLAUDE.md`; `docs/owner-review.md` loses the
  "all three read-only identities" entry and its cut-over items change (the run order).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `bootstrap-program`:
  - Removed: "The first stage's read-only identity ends with its stage access and no more",
    "The plan environment ends able to act as the first stage's read-only identity and holding
    nothing else".
  - Added: "Each read-only identity ends with its stage access and no more", "The plan
    environment ends able to act as the read-only identities and list the keys, and holding
    nothing else", "The bootstrap program changes one grant at a time".
  - Modified: "The bootstrap program leaves other access alone" (the three read-only identities
    are managed; their accounts may change), "The preview shows the changes and makes none"
    (the removals it lists), "The bootstrap program stops rather than guess" (more kept objects,
    the key listing role).

`stage-access` is unchanged: it is the target.

## Impact

- `internal/bootstrap` (reads, wanted bindings, the role check), `cmd/gcp-bootstrap` unchanged.
- `tests/behaviour/gcp-bootstrap/`: the "set up from main" fixture grows (the `units` folder, the
  other two read-only accounts, the custom role).
- Cut-over order: stage 0 is applied (creating `tacklerKeyLister` and its grant) before the
  program runs; main's `roles/cloudkms.viewer` lets the rebuild's Plan list the keys until then.
- No workflow, stage code or other command changes. Nobody runs the program in this change.
