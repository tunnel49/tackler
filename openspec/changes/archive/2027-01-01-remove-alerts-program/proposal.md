## Why

Tackler sets up our alerts with a program of its own, without a decision that it should rather than Grafana's provider for OpenTofu. It is taken
out, so that the choice is made first.

Story: [weave#126](https://github.com/tunnel49/weave/issues/126).

## What Changes

- The command `grafana-alerts` goes, with its module and its configuration in `3-weave`, and the input that gave the stage the key for Claude.
- What it made at our Grafana, the folder `tackler-alerts` with two alerts and the contact point `claude-thread`, is deleted by hand, since the
  program can't delete.
- The secret `claude-thread-key`, its grants and its description stay for what sets up alerts next. Nothing uses them until then.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `grafana-cloud`: removes the seven requirements on alerts. Modifies "The sign-in to our Grafana doesn't outlive the program", which holds for one
  program again.
- `stage-apply`: removes "Apply gives Grafana's key for Claude to the stage that asks for it".
- `stage-plan`: removes "Plan never holds Grafana's key for Claude".

## Impact

- Live, one Apply of `3-weave`: one object leaves the state. It stood only for the program's last run, and nothing runs when it goes. No
  Apply makes the alerts again.
