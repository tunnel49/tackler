# Each application has a stage of its own

**Decided:** what an application has outside Google Cloud and GitHub is set up in its own stage,
`3-<application>`, from `config/<application>/`. The first is `3-weave`, with weave's namespace at
Temporal Cloud.

**For your change**
- Add to an application's stage what only that application uses. A stage for the service itself, such as
  a `2-temporal`, is for what several applications share there. There is nothing like that yet.
- A new application's stage needs its state key, state place and `iac-<application>-*` accounts from
  stage 0 first, then an Apply of its own.
- An application's Google projects stay in `2-project-factory`, and its repositories in `2-github`.
  Moving weave's repositories is [#366](https://github.com/tunnel49/tackler/issues/366).

**Turned down**
- In `2-project-factory`: a missing or expired Temporal key would stop every project's Apply.
- A stage per service, `2-temporal`: it would hold weave's namespace, which nothing else uses.
- One stage for all applications, `3-applications`: more are coming, and each would share its state,
  accounts and Apply with the others.

**Look again when** a new stage costs more than it separates, for instance when applications have one or
two objects each.

**Evidence:** 2026-12-23. The costs above were seen when the same namespace was built in
`2-project-factory` first and then as a stage.
