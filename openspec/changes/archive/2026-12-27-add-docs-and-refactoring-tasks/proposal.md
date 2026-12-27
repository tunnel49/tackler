## Why

Work that changes no Behaviour is a Chore today, however large it is. But a Chore is meant to be trivial, so that its
review can be short. A refactoring changes code or tests while every Behaviour stays as it is, and a text needs a
whole review of its own. Both need a kind that says so.

## What Changes

- The field Task kind gets the options Docs and Refactoring, after Change and Chore.
- Chore is described as trivial work, and the field and the type Task are described for four kinds. Issues keep the values they have.

## Capabilities

### Modified Capabilities
- `github-issues`: "Stage 2 plans the configured issue types and issue fields" has the two options.

## Impact

- One Apply of stage `2-github`.
- loom's conventions and glossary change in loom.
