# tackler — design

How the rebuild fits together. Behaviour is specified in `openspec/specs/`; this file explains
the shape and the reasons, and links the specs rather than repeating them. It grows with each
change.

## Stages

The setup is split into numbered stages, `tofu/<n>-<name>/`: `0-bootstrap`, `1-resman`,
`2-workloads`. Each has its own state (`gs://<bucket>/<stage>/default.tfstate`), its own state key
in Cloud KMS (labelled `tackler-role=state-<stage>`; key names are opaque and keys can't be
deleted, so code never names them), and its own pair of service accounts,
`tackler-<name>-ro` and `tackler-<name>-rw` in the seed project.

## Planning a stage (spec: `stage-plan`)

`cmd/stage plan <stage>` (logic in `internal/stage`) plans one stage against its state only:

1. Checks its arguments and settings (`STATE_BUCKET`, `STATE_KEY` the stage's state key,
   `SEED_PROJECT`) before calling anything.
2. Gets an access token for the stage's `-ro` account, masks it in the log, and reads the state
   object's generation with it, so a later Apply can refuse a state that moved. A stage with no
   state stops here: Plan creates nothing, and a stage's first state needs an approved run that
   reads the live objects (not built yet).
3. Runs `tofu init` and `tofu plan -refresh=false -lock=false` in the stage directory. OpenTofu
   gets only that token (`GOOGLE_OAUTH_ACCESS_TOKEN`; inherited `GOOGLE_*` credentials are
   dropped) and `TF_ENCRYPTION`, which encrypts state and plan with the stage key.
4. Writes `changes`, `generation` and `modules` (top-level modules the plan changes) to the job
   outputs and the plan text to the run page.

Why state only: the `-ro` identities must never read the objects under management, so a plan
compares the code with what was last applied. Plan reads the least it can: the token and the
state object are its only Google calls; it doesn't list the key ring or read the bucket's
settings, and assumes the bucket exists. Differences in the live objects are dealt with at
Apply time (a later change). There is no setting that turns refresh on.

## Tests

- Unit tests next to the code, on exported names only (`package x_test`).
- Behaviour tests in `tests/behaviour/<command>/` run the built command with a fake `gcloud` and
  `tofu` on PATH (`internal/testsupport/fakecli`, driven by `internal/testsupport/clitest`), which
  answers scripted rules and records every call with its directory and credentials. Each test
  names the spec scenario it covers in a `// Scenario: <name>` comment.
- `go test` can't see that a behaviour test's binary changed, so run them with `-count=1`.
