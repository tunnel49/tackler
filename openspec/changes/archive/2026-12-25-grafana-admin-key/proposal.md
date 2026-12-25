## Why

Loom's builds are to send what they did to Grafana Cloud, and their key for that would be made and renewed by hand. For
Temporal Cloud, Tackler makes such keys itself, with one key of its own that a person makes. For Grafana Cloud it
has none, and there is no place for one.

Task: [tackler#414](https://github.com/tunnel49/tackler/issues/414), part of
[weave#52](https://github.com/tunnel49/weave/issues/52).

## What Changes

- Stage 0 makes the secret `grafana-admin-key` in the seed project, with the same grants as `temporal-admin-key`: only
  approved Apply runs read it, Plan sees its versions, and the organization's admin group adds them.
- `config/keys/grafana-admin-key.md` says how to make and renew the key, so the run page shows it while the key is missing or about to expire.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-code`: "Stage 0 makes the secrets for Tackler's own keys, never a version" replaces the one about the Temporal key alone.
- `stage-access`: so does "Only approved Apply runs read Tackler's own keys", and the `plan` environment sees both secrets' versions.
- `hand-made-keys`: the repository describes both keys.

## Impact

- `tofu/0-org-setup`, `config/gcp/org-setup/projects/core/iac-0.yaml`, `config/keys/` and `docs/design.md`.
- Live, one Apply of `0-org-setup`: one secret and five grants. Nothing that exists changes.
- The key's scopes are those that [Grafana's provider asks for](https://github.com/grafana/terraform-provider-grafana/blob/main/docs/index.md),
  without making or deleting stacks, and its realm is our one stack. Grafana doesn't document whether a key with
  `accesspolicies:write` can make one with more rights than it has, so it is guarded as if it could.
- Nothing uses the key yet: making the builds' key with it is [tackler#415](https://github.com/tunnel49/tackler/issues/415).
