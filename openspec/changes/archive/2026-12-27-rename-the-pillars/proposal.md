## Why

The project's pillars are now the nine principles of [hyperagentic.org](https://hyperagentic.org/#principles), and no
longer five of our own ([weave#85](https://github.com/tunnel49/weave/issues/85)). The issue field Pillar still offers the
old five.

## What Changes

- The five options of the field Pillar are renamed to the first five of the nine principles, each with its own colour and
  description. No issue has a value in the field.
- The other four are added by the next change. A plan can't rename options and add others at once, since it couldn't tell
  a rename from a removal (spec `github-provider`).

## Capabilities

### Modified Capabilities
- `github-issues`: "Stage 2 plans the configured issue types and issue fields" has the new names.

## Impact

- One Apply of stage `2-github`, and one more for the change that adds the other four.
