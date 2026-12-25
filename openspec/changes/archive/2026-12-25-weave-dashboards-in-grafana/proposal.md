## Why

The first dashboard for our Grafana is a file in weave's repository, and Tackler has a program that tells Grafana to read it, but nothing runs that
program. And the builds' access policy was made in the wrong region of Grafana Cloud: our stack is in `prod-eu-west-4`, and Grafana says that a
policy is generally made where its stack is.

Task: [tackler#427](https://github.com/tunnel49/tackler/issues/427), part of
[weave#52](https://github.com/tunnel49/weave/issues/52).

## What Changes

- An Apply of `3-weave` tells our Grafana to read the dashboards in weave's folder `grafana/` on `main`, and again when one of those settings changes.
- The access policy `loom-builds` is made again in the stack's own region, with a new key in the secret `grafana-write-key`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `grafana-cloud`: adds "Our Grafana reads the dashboards in weave". "Loom's builds may only write traces to our stack" names the region.

## Impact

- `tofu/3-weave`, `config/weave/grafana.yaml` and `docs/design.md`.
- Live, one Apply of `3-weave`: Grafana gets one repository to read, and the access policy and its key are replaced. The old key stops working when its
  policy is deleted; a build that runs just then goes on, and only Grafana lacks its last steps.
- Decision records: [0010](../../../../docs/decisions/0010-tackler-makes-grafana-keys/adr.md) and
  [0011](../../../../docs/decisions/0011-grafana-reads-dashboards-from-git/adr.md).
