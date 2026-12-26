## Why

The first dashboard for our Grafana is a file in weave's repository, and Tackler has a program that tells Grafana to read it, but nothing runs that
program.

Task: [tackler#427](https://github.com/tunnel49/tackler/issues/427), part of
[weave#52](https://github.com/tunnel49/weave/issues/52).

## What Changes

- An Apply of `3-weave` tells our Grafana to read the dashboards in weave's folder `grafana/` on `main`, and again when one of those settings changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `grafana-cloud`: adds "Our Grafana reads the dashboards in weave".

## Impact

- `tofu/3-weave`, `config/weave/grafana.yaml` and `docs/design.md`.
- Live, one Apply of `3-weave`: Grafana gets one repository to read.
- Decision record: [0011](../../../../docs/decisions/0011-grafana-reads-dashboards-from-git/adr.md).
