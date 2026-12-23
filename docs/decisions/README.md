# Decisions

Read this list before proposing a change, then open the records that apply. Each line starts with when
it applies. A replaced decision leaves the list.

- **Adding a GitHub setting, or considering another GitHub provider:** Tackler uses only its own
  provider. [0001](0001-own-github-provider/adr.md)
- **Setting something up at Temporal Cloud, or giving a workflow access to it:** Tackler uses Temporal's
  own provider, and API keys are made by hand. [0002](0002-temporal-provider/adr.md)
- **Adding something an application has outside Google Cloud and GitHub, or a new application:** each
  application has a stage of its own. [0003](0003-stage-per-application/adr.md)

How to write a record: [the same way as in loom](https://github.com/tunnel49/loom/blob/main/docs/decisions/README.md#writing-a-record).
