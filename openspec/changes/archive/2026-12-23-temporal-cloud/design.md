## Decision 1: in a stage of the application's own

`3-weave`, after the other stages: a missing or expired Temporal key then stops only weave's own Apply
(`docs/decisions/0003-stage-per-application/`). The price is a name in every list of stages and one more
Apply when stage 0 has made its key and accounts.

## Decision 2: the command reads the key, not OpenTofu

OpenTofu could read the secret itself (`ephemeral "google_secret_manager_secret_version"`), but it
would do so at Plan too, where any branch's code runs, and Plan must not be able to read it. So the
command reads it at Apply and passes it like the GitHub tokens: an ephemeral input that is `none` at
Plan. It reads it with the job's own approved sign-in, as stage 0's other secrets, so no service
account can read it.
