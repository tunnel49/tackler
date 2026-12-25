## Why

Loom's builds are to send what they did to Grafana Cloud, where changes and their numbers are shown. That takes a key,
and a workflow's secret lives in Google Secret Manager, declared by Tackler (tunnel49/weave, decision 0012). There is no
place for it yet.

Task: [tackler#408](https://github.com/tunnel49/tackler/issues/408).

## What Changes

- `folders/weave/loom.yaml` lists a third secret, `grafana-write-key`, read by Loom's environment `build`. The
  organization's admin group may see it and add a version, and reads no value.
- Its value is added by hand, as `claude-token`'s is. The Grafana provider (5.3.0) keeps a token that it makes in the
  state, which no key may be in.
- It is kept in `europe-north1`, beside the other two.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `unit-projects`: "Loom's project holds Loom's secrets" names the third one.

## Impact

- `config/gcp/project-factory/folders/weave/loom.yaml`, its stage test and `docs/design.md`.
- Live, one Apply of 2-project-factory: one secret and three grants.
