# Decisions for the owner to review

Choices made without the owner so the rebuild could go on. Each is the most reasonable reading at
the time; any of them can be changed later by a change of its own. Newest last. Remove an entry
once the owner has confirmed or replaced it.

## Change 2: the Plan run (`2026-12-11-plan-stops-at-first-changed-stage`)

- **State key settings.** Each stage's state key is the repository variable
  `GCP_STATE_KEY_<N>_<NAME>` (full KMS key resource name), passed to the command as
  `STATE_KEY_<N>_<NAME>`. Alternatives: one JSON variable, or short key names plus the key ring.
- **Names.** Subcommand `stage plan-run`; run page headings "Stage to apply", "Not planned",
  "Nothing to apply"; impersonation failure message `can't act as <account>; …`.
- **Nothing starts the next Plan run after Apply.** The run page says the next run plans the
  remaining stages; the owner (or a later Apply change) starts it.
- **Triggers.** By hand, and on a push to `main` (takes effect at the cut-over); not on pushes to
  `spec-first`.
- **No operator check on manual runs.** Main's Plan had `require-operator`; the request didn't ask
  for it, and Plan only reads. Can come back as its own change.
- **`gcloud storage objects describe --impersonate-service-account`** is assumed to work with the
  federated sign-in; untried on a real runner (fallback: main's `CLOUDSDK_AUTH_ACCESS_TOKEN`).

Still open from change 1 (`2026-12-11-plan-one-stage`): a stage without state stops; the saved
plan is named `plan.tfplan`; the "matched no objects" text that marks a missing state.
