## Why

We are to be told when Renovate fails or doesn't run, and to read its log in Grafana. Renovate runs in weave, and weave has no key to
send anything to Grafana with, nor a sign-in to Google to read one.

Task: [tackler#481](https://github.com/tunnel49/tackler/issues/481), part of
[weave#125](https://github.com/tunnel49/weave/issues/125).

## What Changes

- Weave's GitHub environment `renovate-log` can sign in to the Google project `t49-weave-loom`, on `main` only, through a provider of its
  own, `weave`, in the pool `github`. The provider `loom` stays as it is.
- That project gets a fourth secret, `renovate-grafana-key`, which only that environment may read.
- Grafana Cloud gets a second access policy, `renovate-log`, for our one stack, with the scope `logs:write` alone. An Apply makes its key,
  puts it in the secret and renews it, as it does for `loom-builds`.

Choices:

- **A key of its own, not loom's with one more right.** Loom's key is for its builds. This one can then be taken away alone, and what leaks
  from weave can write log lines and nothing else.
- **In loom's project, not a new one for weave.** Weave has no project, and one secret doesn't call for one. The cost: a project named
  after loom holds something of weave's.
- **Bound to a GitHub environment, not to the workflow's file,** as all our secrets are. Every workflow on weave's `main` could name that
  environment, and all of them are reviewed.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `unit-projects`: adds "Weave's Renovate log job signs in to read its one secret". Changes "Loom's project holds the sandbox's artifact
  key", "Loom's project holds Loom's secrets" and "The sandbox's jobs sign in only from a flow's run or a push", which count on one
  provider or three secrets.
- `grafana-cloud`: adds "Renovate's log job may only write logs to our stack". Changes "Loom's builds may only write traces and metrics to
  our stack" and "Tackler makes and renews the builds' Grafana key", which count on one policy.

## Impact

- `config/gcp/project-factory/folders/weave/loom.yaml`, `config/weave/grafana.yaml` and their tests. No code changes.
- Live, two Applies, in this order: `2-project-factory` (one provider, one secret and its three grants), then `3-weave` (one policy and its
  key). Neither plan may change or replace anything that exists.
- Nothing uses the key until weave's workflow does ([weave#127](https://github.com/tunnel49/weave/issues/127)).
