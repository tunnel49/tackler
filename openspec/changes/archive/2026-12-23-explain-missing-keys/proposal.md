## Why

Some keys can only be made by a person, in another service's console: today the two keys for Temporal
Cloud. Nothing in a run says that one is missing before Apply stops on it, how to make it, or that it is
about to expire. Task tunnel49/tackler#370.

## What Changes

- Each such key has one file, `config/keys/<name>.md`: which secret holds it, which stage needs it, how
  long it lasts, and the steps to make and renew it. The file is the documentation, and it is what the
  runs show.
- Plan looks whether each secret has a value, and how old it is. A key that is missing or expires within
  30 days is shown on the run page, and so in the pull request's plan comment, with its steps and links.
- When the stage to apply needs a missing key, the plan ID comes with the line to make that key first.
- Apply shows the steps when it stops because the key is missing, and after a stage is applied it shows
  the keys that are still missing.
- Plan and approved Apply runs may see the versions of the secrets in the units' projects and of
  `temporal-admin-key`. They get no new right to read a value.

## Capabilities

### New Capabilities

- `hand-made-keys`: what the runs say about keys only a person can make.

### Modified Capabilities

- `stage-access`: Plan and Apply may see the secrets' versions, never their values.

## Impact

- `internal/stage/`, `config/keys/`, `tofu/0-org-setup/access.tf`, `docs/design.md`.
- Live: a 0-org-setup Apply (four grants), and a 2-github Apply (the sign-in image is rebuilt, since it is
  built from the same packages). Until the first, Plan says that it can't look.
