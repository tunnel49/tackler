## Why

Loom's builds are to send what they did to Grafana Cloud. The secret for their key is there, and Tackler can make a key at
Grafana Cloud, but nothing says yet which key the builds get, and what it may do.

Task: [tackler#417](https://github.com/tunnel49/tackler/issues/417), part of
[weave#52](https://github.com/tunnel49/weave/issues/52).

## What Changes

- Stage `3-weave` makes an access policy at Grafana Cloud for Loom's builds. It may only write traces, and only to our stack.
- An Apply makes the policy's key with `grafana-key` and puts it in Loom's secret `grafana-write-key`, and makes a new one each year.
- `config/keys/grafana-admin-key.md` says that Tackler's own key doesn't expire, and names each token after its month.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `grafana-cloud`: adds "Loom's builds may only write traces to our stack", "Tackler makes and renews the builds' Grafana key" and
  "No Grafana key is in the state".

## Impact

- `tofu/3-weave`, `config/weave/grafana.yaml`, `config/keys/` and `docs/design.md`.
- Live, one Apply of `3-weave`: one access policy and one key. It is the first use of Tackler's own Grafana key.
- The provider `grafana/grafana` 5.3.0 is new in the stage. With the placeholder `none` it plans without calling Grafana.
- Decision record: [0010](../../../../docs/decisions/0010-tackler-makes-grafana-keys/adr.md).
