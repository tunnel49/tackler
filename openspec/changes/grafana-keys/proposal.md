## Why

Loom's builds need a key to send what they did to Grafana Cloud. Made by hand, it has to be made again each year, and nobody
notices in time when it isn't. At Temporal Cloud, Tackler makes such keys itself, puts them in Secret Manager and renews
them. At Grafana Cloud it can't yet: Grafana's own provider can make a key, but keeps it in the state, where no key may be.

Task: [tackler#415](https://github.com/tunnel49/tackler/issues/415), part of
[weave#52](https://github.com/tunnel49/weave/issues/52).

## What Changes

- A new command, `grafana-key`, makes a key for an access policy at Grafana Cloud and adds it to a secret. If the key can't be
  stored, it is deleted again.
- A stage that declares the input `token_grafana` gets Tackler's own Grafana key at Apply, from the secret
  `grafana-admin-key`, and the placeholder `none` at Plan. Both work as for `token_temporal`.
- A key that a person makes may be one that never expires, as Tackler's own Grafana key is: its description in `config/keys/` then
  leaves out `lifetime-days`, and no run asks to renew it.

## Limits to hold to

- **The command** is `cmd/grafana-key`, which only calls `Main` of a package in `internal/`, as `cmd/temporal-key` does. What the two
  have in common is written once. Its flags are `-policy` (the access policy's ID), `-region` (such as `prod-eu-west-2`), `-name`,
  `-secret` (`projects/<project>/secrets/<name>`) and `-days`. It takes Tackler's key from `TF_VAR_token_grafana` and Google's from
  `GOOGLE_OAUTH_ACCESS_TOKEN`.
- **Grafana's API** is at `https://www.grafana.com/api/v1/`, with the key as bearer token. Tests give another address in `GRAFANA_CLOUD_API_URL`.
  - Making: `POST tokens?region=<region>` with `accessPolicyId`, `name` and `expiresAt` (RFC 3339). The answer has `id` and `token` at once,
    and there is no operation to wait for.
  - Deleting: `DELETE tokens/<id>?region=<region>`, answered 204.
- **A key's name** is unique in the organization and region, in lowercase letters, digits, hyphens and underscores. So the command adds
  the time in UTC to `-name`, to the second. Otherwise next year's key would be refused, since the old one still exists.
- An older key is left to expire, since what uses it goes on until it reads the secret's newest version.
- `config/` and `tofu/` stay as they are. No stage declares the input yet, so no Apply behaves differently.

## Capabilities

### New Capabilities

- `grafana-cloud`: "A Grafana key goes only into its secret" and "A Grafana key that can't be stored isn't left behind".

### Modified Capabilities

- `stage-apply`: adds "Apply gives Tackler's Grafana key to the stage that asks for it".
- `stage-plan`: adds "Plan never holds Tackler's Grafana key".
- `hand-made-keys`: "Plan shows a key that is about to expire" and "A description that can't be used stops Plan first" allow a key
  without a lifetime.

## Impact

- `cmd/`, `internal/` and `docs/design.md`. Nothing changes live.
- Decision record: [0010](../../../docs/decisions/0010-tackler-makes-grafana-keys/adr.md).
- Using it is OpenTofu, and a Task of its own: [tackler#417](https://github.com/tunnel49/tackler/issues/417). That Task also takes the
  lifetime out of `config/keys/grafana-admin-key.md`.
