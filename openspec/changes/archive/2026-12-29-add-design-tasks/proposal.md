## Why

A Story isn't done until the page on its repo's current design is right. What no single Task of the Story covers, such as
how the parts fit together, gets a last Task of its own
([weave/ADR-0034](https://github.com/tunnel49/weave/blob/main/docs/decisions/0034-each-repo-has-its-current-design/adr.md)).
Its review asks whether the page matches `main` and hangs together, so it needs a kind that says so.

This is for [tackler#472](https://github.com/tunnel49/tackler/issues/472).

## What Changes

- The field Task kind gets the option Design, after the four that it has. Issues keep the values they have.

## Capabilities

### Modified Capabilities
- `github-issues`: "Stage 2 plans the configured issue types and issue fields" has the new option.

## Impact

- One Apply of stage `2-github`.
- loom's conventions and glossary change in loom ([loom#1058](https://github.com/tunnel49/loom/issues/1058)).
