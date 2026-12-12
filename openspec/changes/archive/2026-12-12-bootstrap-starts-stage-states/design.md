# Design

## Context

The specs leave open how the program makes an empty state that Plan can read, with no code for
stages 1 and 2. Checked locally with OpenTofu 1.13.11, a local backend and a `pbkdf2` passphrase
standing in for the stage's KMS key:

- `tofu init` and `tofu plan` of a configuration with no resource write no state; `tofu apply`
  writes one (`serial` 1, no resources), encrypted (`encrypted_data`, with the key provider's
  name, `key_provider.pbkdf2.stage`, in its `meta`). `tofu state pull` and `state list` read it
  with the same configuration and fail with another passphrase.
- A second `tofu apply` on an existing state rewrites the file (new ciphertext) even with no
  changes. So "never touched" can't rest on OpenTofu doing nothing: the program must not run
  OpenTofu against a state that exists.

## Decisions

### An empty configuration applied with the stage's backend and Plan's encryption

For each missing state, the program applies a configuration with no resource and a `gcs` backend
at the stage's prefix, with the encryption Plan gives that stage (the same key provider and
method names, since the name is in the state's metadata), then reads it back with that
encryption alone. It needs no stage code and makes no `gcloud` write, and the state is exactly
what OpenTofu itself would read.

*Alternatives:* writing the object with `gcloud storage cp` (the program would have to produce
OpenTofu's encrypted format itself, and make a changing `gcloud` call); `tofu state push` of an
empty state (needs a plaintext state on disk first and is still a write through the same
backend, with no gain); relying on `tofu init` with the `gcs` backend to create the default
workspace's state (not checked locally, and not something to depend on).

### Look before writing

The program looks up `<stage>/default.tfstate` in the bucket and runs OpenTofu for that stage
only on "not found"; any other answer stops it. The window between the lookup and the apply is
the operator's own run, before Plan and Apply have been set up, so nothing else writes there.

## Risks / Trade-offs

- [The operator can't encrypt with stages 1 and 2's keys] → the run stops naming the stage, with
  stage 0's state already in the bucket; grant it and run again (as for stage 0's move).
- [`tofu init` with the `gcs` backend creates an empty, possibly unencrypted, state before the
  apply] → not checked locally (no `gcs` here); the read-back with the stage's encryption alone
  catches a state OpenTofu can't read that way. To check on the first real run.
