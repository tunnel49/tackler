# Decisions

Read this list before proposing a change, then open the records that apply. Each line starts with when
it applies. A replaced decision leaves the list.

- **Adding a GitHub setting, or considering another GitHub provider:** Tackler uses only its own
  provider. [0001](0001-own-github-provider/adr.md)
- **Setting something up at Temporal Cloud, or giving a workflow access to it:** Tackler uses Temporal's
  own provider, but not for API keys. [0002](0002-temporal-provider/adr.md)
- **Adding something an application has outside Google Cloud and GitHub, or a new application:** each
  application has a stage of its own. [0003](0003-stage-per-application/adr.md)
- **Changing how Apply starts, or who may approve:** starting Apply is the approval, and Google checks who did
  it. [0004](0004-starting-apply-is-the-approval/adr.md)
- **Changing the organization's settings on GitHub, or giving an App rights on it:** no App administers the
  organization. The owner does it by hand for now. [0005](0005-no-app-with-organization-admin/adr.md)
- **Letting Plan look something up, or adding an import:** Plan reads only the state, and Apply compares with
  what is live. [0006](0006-plan-reads-only-the-state/adr.md)
- **Giving a GitHub App a key:** it stays in Cloud KMS, which signs for the job.
  [0007](0007-app-keys-in-cloud-kms/adr.md)
- **Adding a page or a button to Tackler's web service:** it only reads. Changes are made on github.com.
  [0008](0008-sign-in-page-only-reads/adr.md)
- **Installing a GitHub App, or adding a repository to one:** on all repositories, unless the installation is
  itself a limit. Then Tackler keeps the list. [0009](0009-apps-on-all-repositories/adr.md)
- **Giving something access to Grafana Cloud:** an Apply makes its key, with the one key Tackler has there.
  [0010](0010-tackler-makes-grafana-keys/adr.md)
- **Adding or changing a dashboard, or something else inside our Grafana:** Grafana reads dashboards from weave's
  repository itself. [0011](0011-grafana-reads-dashboards-from-git/adr.md)

How to write a record: [the same way as in loom](https://github.com/tunnel49/loom/blob/main/docs/decisions/README.md#writing-a-record).
