## Why

Loom's builds are to run on Temporal Cloud (tunnel49/loom#206). They need a namespace there and an
account for the Worker, set up as code like the rest. Task tunnel49/weave#5.

## What Changes

- A new stage, `3-weave`, for what the application weave has outside Google Cloud and GitHub, with its
  own state, key and accounts (`docs/decisions/0003-stage-per-application/`). Plan, Apply, the bootstrap
  program and stage 0 know it.
- `config/weave/temporal.yaml` lists the namespaces (`region`, `retention_days`) and the service accounts
  that reach only one of them. `3-weave` makes them with Temporal's own OpenTofu provider, a new dependency
  (`docs/decisions/0002-temporal-provider/`). A plan never deletes a namespace. API keys aren't
  made, since the provider keeps them in the state.
- Stage 0 makes the secret `temporal-admin-key` for Tackler's own key. Only approved Apply runs read
  it. The organization's admin group may add a version by hand.
- Apply reads that key for a stage whose code asks for it. Plan gives a placeholder.

## Capabilities

### New Capabilities

- `temporal-cloud`: the namespaces and service accounts Tackler sets up at Temporal Cloud.

### Modified Capabilities

- `stage-apply`: adds "Apply gives Tackler's Temporal key to the stage that asks for it".
- `stage-plan`: adds "Plan never holds Tackler's Temporal key".
- `stage-code`: adds "Stage 0 makes the secret for Tackler's Temporal key, never a version", and the
  accounts and managed folder of `3-weave`.
- `stage-access`: adds "Only approved Apply runs read Tackler's Temporal key", and what the accounts of
  `3-weave` reach.
- `plan-run`, `plan-id`, `stage-untaint`, `bootstrap-program`: `3-weave` is one of the stages.

## Impact

- `tofu/3-weave/`, `tofu/0-org-setup/`, `internal/{stage,planid,bootstrap}/`, `config/weave/`,
  `config/gcp/org-setup/projects/core/iac-0.yaml`, `docs/`.
- Live, two Applies: stage 0 (the secret, the accounts, key and state place of `3-weave`, their grants),
  then `3-weave` (one namespace, one service account). Between them the key is pasted into the secret;
  until then `3-weave` can't be applied. No other stage waits for it.
