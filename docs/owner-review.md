# Decisions for the owner to review

Choices made without the owner so the rebuild could go on. Each is the most reasonable reading at
the time; any of them can be changed later by a change of its own. Newest last. Remove an entry
once the owner has confirmed or replaced it.

## Reviewed 2026-12-12 (changes 2 to 5c)

The owner went through the choices of changes 2 to 5c. Everything not listed below is accepted
as built, including: Plan has no operator check (anyone with write access may start it);
nothing starts the next Plan after an Apply; the bootstrap program runs from a shallow clone in
Cloud Shell, sweeps every other grant to the identities it manages, removes the `plan`
environment's extra grants, and changes one binding per call; the organization baseline joins
stage 0 later; the read-write identities' organization, folder and billing roles stay in stage
0; stage 1's read-only identity does not read the handed-on values.

Replaced, each as a change of its own:

- **No whole-object overwrites** (Change 5c, Decision 5, extended): Tackler never uses calls
  that replace a whole policy or resource at once (`gcloud … set-iam-policy` and the like;
  authoritative `google_*_iam_policy` and `google_*_iam_binding` in stage code). Checked by
  tests; can change if a real need comes up.

Settled with it, as stories under tunnel49/loom#146 (Infrastructure as code setup):

- **Adoption** (Change 5b stays as built): stage code holds no `import` blocks for objects that
  already exist; Plan keeps stopping on an `import` whose object isn't in the state. Existing
  objects (main's at the cut-over, ones Google or a person creates) come in through an explicit,
  approved adopt mode of Setup · Apply that writes only the state (tackler#48); this replaces
  request 6.
- **A new organization from nothing** (tackler#47): stage 0 creates its own bootstrap objects on
  a first, targeted run with local state (`-target-file`), then moves the state into the new
  bucket; no imports, and created objects carry Tackler's labels. Only after the current
  rebuild has been shown to run.
- **The organization baseline in stage 0** (tackler#49).

## Change stage-0-grants-by-reference

- **The identity pool's principals stay built from `seed_project_number`** (design.md,
  Decision 1): grants refer to stage 0's resources, but the pool's `principalSet://` members are
  not an object a grant names, main built them from the project number too, and spec
  `stage-code` keeps its input. Alternative: take them from the pool's `.name` and drop the input.

## To check on the first real run

- `gcloud storage objects describe --impersonate-service-account` with the federated sign-in
  (fallback: main's `CLOUDSDK_AUTH_ACCESS_TOKEN`).
- From change 1: a stage without state stops; the "matched no objects" text that marks a
  missing state.
- Apply runs without `tofu init` (fallback: change 4's read-only `init`).
- Whether a GitHub App token made without naming repositories covers a repository created
  earlier in the same apply; whether GitHub accepts the client ID as the JWT's `iss` and the
  `issue_types` permission name; a saved plan applied with other values for the Gandi
  provider's ephemeral token.
- The bootstrap program: `gh repo clone` using gh's HTTPS credential in Cloud Shell; the field
  names in real gcloud output (`billing accounts get-iam-policy`, `kms keys list`); the
  `--condition` forms.
- Whether `tofu init` with the gcs backend needs to list the bucket: the read-only identities
  can't (change `stage-0-grants-by-reference`), so if it does, the first real Plan fails at
  `tofu init` and listing comes back in a change of its own.
- From change `plan-finds-keys-by-label`: that `gcloud kms keys list` works with only
  `cloudkms.cryptoKeys.list` on the ring (fallback: add the missing permission, such as
  `cloudkms.keyRings.get`, to `tacklerKeyLister` in a change of its own; still no key material),
  and that its real `--format=json(name,labels)` output has each key's full `name` and a
  `labels` object.
- Cut-over order (change `bootstrap-cleans-all-read-only`): the rebuild's Plan lists the keys
  with main's `roles/cloudkms.viewer` on the ring until stage 0 is applied; the rebuild's first
  apply of stage 0 creates `tacklerKeyLister` and grants it to the `plan` environment; the
  bootstrap program runs after that (it stops without the role) and removes the viewer role.
- The bootstrap program's new reads in real gcloud output: `iam roles describe` (the fields
  `includedPermissions` and `deleted`), `resource-manager folders list` (`value(name)` as
  `folders/<id>`) and `folders get-iam-policy`; and `--condition=None` on a folder's
  `add-`/`remove-iam-policy-binding`.
