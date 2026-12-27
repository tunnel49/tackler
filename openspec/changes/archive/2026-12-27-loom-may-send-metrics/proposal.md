## Why

Loom is to send the scores of the project's pillars to Grafana Cloud. They have to be kept as metrics, since Grafana answers
questions about traces over at most 24 hours. Loom's key may only write traces, so Grafana refuses metrics sent with it.

Task: [tackler#439](https://github.com/tunnel49/tackler/issues/439), part of
[weave#85](https://github.com/tunnel49/weave/issues/85).

## What Changes

- The access policy `loom-builds` gets the scope `metrics:write` beside `traces:write`, and no other. It stays for our one stack alone.
- The policy is changed in place and Loom keeps its key, so nothing is handed out again. The stage makes a new key only for another
  policy (by its ID), another secret or a new year, not for other scopes. So its code and the requirement "Tackler makes and renews the
  builds' Grafana key" stay as they are.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `grafana-cloud`: replaces "Loom's builds may only write traces to our stack" by "Loom's builds may only write traces and metrics to our
  stack".

## Impact

- `config/weave/grafana.yaml` (the scope and the comment above the policy) and the policy's test in `tests/behaviour/stages/`. That test
  skips itself where `tofu` is missing, and runs in ci.
- `config/gcp/project-factory/folders/weave/loom.yaml`: only the comment on `grafana-write-key`, which says that the key may only write
  traces.
- Live, one Apply of `3-weave`. Its Plan has to show one change, the scopes of `loom-builds` updated in place. The tests use a stand-in for
  Grafana's provider, so only the Plan shows that. If it replaces the policy or the key, don't apply it.
