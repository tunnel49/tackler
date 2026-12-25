# Grafana reads its dashboards from a public repository itself

**Decided:** our dashboards are files in weave's `grafana/`. Our Grafana reads that folder from `main` every minute (its Git Sync), without
a key to GitHub. An Apply sets this up once, with a program of ours.

**For your change**
- A new or changed dashboard is a pull request in weave. It needs no Plan and no Apply.
- Give Grafana no key to GitHub, and no right to write there: nobody edits a dashboard in Grafana and keeps it.
- What Tackler does inside our Grafana, it does with a service account that is deleted before the program ends. No token of it is kept.

**Turned down**
- Dashboards as objects of Grafana's provider in `3-weave`: every change of a panel would need an Apply, which a person has to start, and
  would void the plans that wait for one.
- The provider's own resource for the repository: it needs a token to our Grafana at Plan's and Apply's start, so the stages would have to
  make one and take it away again.
- Setting it up in Grafana's own pages: they ask for a GitHub token or a GitHub App even for a public repository.

**Look again when** the dashboards have to be private, or Grafana stops reading a public repository without a key.

**Evidence:** 2026-12-25, tried on a local Grafana 13.4 with weave's own repository. Not tried yet on Grafana Cloud.
