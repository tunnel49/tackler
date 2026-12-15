# Design

## Context

Stage 2's App readiness is only known inside `stage plan-run`, which runs OpenTofu with Google credentials. The issue needs a GitHub token with `issues: write`. Tackler's Plan workflow so far holds no GitHub credential at all.

## Decisions

### Decision 1: A separate command, with the job's own token, in its own step

`stage plan-run` hands the modules left out on in a file, `manual-steps.json`, and a later step runs `manual-issue` with `GITHUB_TOKEN: ${{ github.token }}`. The token never reaches the step that runs OpenTofu and gcloud, and `stage` gains no GitHub client. The job's token is enough: it only edits issues of its own repository (`issues: write`), it can't approve an Apply (Apply's approval is the `apply` environment's reviewer), and it is revoked when the job ends. A GitHub App token was rejected: it would need a new App and key for a job any repository token can do.

Alternative rejected: `stage plan-run` opening the issue itself. It would put a GitHub token in the environment of the step that runs OpenTofu.

### Decision 2: The issue is found by its author and title, not its label

The label `tackler:manual` is created by stage 2's `labels` module, which needs the labels App and the read-only App: the very Apps whose absence the issue reports. So the label can be missing when the issue is most needed. The command finds its issue among the open issues opened by `github-actions[bot]` (`creator=github-actions[bot]`) with the fixed title, and adds the label only when the repository already has it (asking for an issue with a label GitHub doesn't have would make GitHub create it, and stage 2's later create would then fail). Filtering by author also keeps a public repository's other users from steering the bot to edit or close their issue.

### Decision 3: A file, and its absence means "not reached"

Plan stops at the first stage with changes, so stage 2 is often not planned. Then no `manual-steps.json` is left (an earlier run's is removed at the start), and the issue keeps whatever the last run that reached stage 2 said. `[]` means stage 2 was planned and nothing was left out, which closes the issue. A file rather than a `GITHUB_OUTPUT` line because several specs fix the run's outputs to exactly four lines.

### Decision 4: The sign-in page's address comes from the sign-in App's manifest

The reasons link to `<service>/setup?app=<App>`. The service's address is already in the repository as the sign-in App's callback URL (`config/github/apps/signin.json`), which stage 2 checks against the service's real address; no new setting is needed. It is read only when a module is left out.

## Risks / Trade-offs

- The body holds the run's address, so every run that leaves modules out edits the issue. Edits don't notify; only opening (and closing) does, which is what should reach the owner.
- A run that stops after stage 2 was planned (a seal failure) leaves the issue as it was.
