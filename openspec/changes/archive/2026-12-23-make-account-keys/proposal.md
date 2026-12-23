## Why

A person makes the key of each service account at Temporal Cloud, pastes it into Secret Manager, and has to
do it again before it expires. Putting secrets where they belong is core work for Tackler. Task
tunnel49/tackler#373.

## What Changes

- An Apply of `3-weave` makes the key of each service account it sets up and adds it to the secret the
  configuration names. A plan shows it as an object to create, and a new one each year.
- The key is only ever in the memory of the program that makes it. No code, plan, state or log holds it.
- The stage's account may add versions to the secrets in the units' projects. It can't read one.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `temporal-cloud`: adds the keys.
- `stage-access`: adds what the account of `3-weave` may do with secrets.

## Impact

- `cmd/temporal-key`, `internal/temporalkey`, `tofu/3-weave/`, `config/weave/temporal.yaml`,
  `config/gcp/org-setup/folders/units/.config.yaml`, decision record 0002, `docs/design.md`.
- Live: a 0-org-setup Apply (one grant), then a 3-weave Apply (one key).
