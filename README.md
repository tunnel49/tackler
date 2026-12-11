# tackler

tunnel49's GitHub setup as code: repo settings, rulesets, labels, issue types and the Loom
Project, managed with OpenTofu and tackler's own GitHub provider.

- Change something: edit `config/*.yaml` (or `tofu/`) in a PR. After it merges, the
  **Setup · Plan and apply** run shows the plan and waits for one approval.
- How it works: [docs/design.md](docs/design.md). Setting it up: [docs/bootstrap.md](docs/bootstrap.md).
- State: encrypted, in a Cloud Storage bucket in Google project t49-seed. Don't edit it by hand.
