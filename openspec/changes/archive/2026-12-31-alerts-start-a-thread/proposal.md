## Why

Nobody is told when a run fails or Renovate doesn't run. The program that sets up a receiver and alerts in our Grafana is there, but nothing
runs it, and it has no key to call Claude with.

Task: [tackler#483](https://github.com/tunnel49/tackler/issues/483), part of
[weave#126](https://github.com/tunnel49/weave/issues/126).

## What Changes

- `config/weave/grafana.yaml` gets a receiver, Claude's address for one scheduled task, and two alerts: a run that ended badly, and Renovate
  not having run for eight days. An Apply of `3-weave` hands them to Grafana. A new alert is one entry more there.
- The receiver's key is a third key made by hand, in the secret `claude-thread-key`. Plan and Apply show its steps when it is missing.

Choices:

- **The day the key was made is in the configuration.** OpenTofu can't see that a key has changed, and a trace of it, such as a hash, would be
  in a public plan. The cost: renewing the key takes a pull request.
- **Any real run of Renovate counts, not only a scheduled one.** Otherwise the alert would hold from its first minute until the next Monday.
- **One alert for every workflow that sends its log,** since each ends its log with the same line. The next one needs no alert of its own.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `grafana-cloud`: adds "Our Grafana starts a Claude thread when an alert holds" and "No key to Claude is in the state".
- `stage-apply`: adds "Apply gives Grafana's key for Claude to the stage that asks for it".
- `stage-plan`: adds "Plan never holds Grafana's key for Claude".
- `stage-access`, `stage-code`, `hand-made-keys`: the requirements that count Tackler's own keys count one more.

## Impact

- Live, two Applies, in this order: `0-org-setup` (the secret and its five grants), then, once the key is added by hand, `3-weave` (the
  receiver and the alerts). Neither may change or replace anything that exists.
- Grafana accepts a wrong address or key without a word, so one real call has to be seen to arrive.
