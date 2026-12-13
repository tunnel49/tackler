## 1. Test list (one red-green-refactor cycle each, roughly in this order; the list changes as the design emerges)

- [x] 1.1 Stage tests run with `hashicorp/random` (3.9.1, as main and stage 2) in stage 0; existing stage 0 scenarios still pass with the input `alert_email` declared
- [x] 1.2 organization-baseline, Scenario "The foundation folder is made under the organization"
- [x] 1.3 stage-code, Scenario "Replacing foundation or the logs project fails" (foundation)
- [x] 1.4 organization-baseline, Scenario "The logs project is planned in foundation"
- [x] 1.5 organization-baseline, Scenario "The logs project gets a random ID"
- [x] 1.6 organization-baseline, Scenario "The logs project's ID is kept"
- [x] 1.7 stage-code, Scenario "Replacing foundation or the logs project fails" (logs project)
- [x] 1.8 stage-code, Scenario "The logs project's ID is the only random name"
- [x] 1.9 organization-baseline, Scenario "The logs project's APIs are on"
- [x] 1.10 organization-baseline, Scenario "The audit bucket keeps logs for the configured days"
- [x] 1.11 organization-baseline, Scenario "The organization sink takes every project's audit logs"
- [x] 1.12 organization-baseline, Scenario "The sink's identity may only write logs to the logs project"
- [x] 1.13 organization-baseline, Scenario "Data-access logging is not turned on"
- [x] 1.14 organization-baseline, Scenario "The billing export dataset is in the logs project"
- [x] 1.15 organization-baseline, Scenario "Main's rules are in force"
- [x] 1.16 organization-baseline, Scenario "A rule taken out is lifted"
- [x] 1.17 object-writes, Scenario "Organization policies are written one rule per object"
- [x] 1.18 organization-baseline, Scenario "Configured group roles are granted to the group"
- [x] 1.19 organization-baseline, Scenario "Main's groups keep their roles"
- [x] 1.20 organization-baseline, Scenario "A role for a person is refused"
- [x] 1.21 organization-baseline, Scenario "The alert address gets main's kinds of mail"
- [x] 1.22 organization-baseline, Scenario "An address in the configuration is refused"
- [x] 1.23 organization-baseline, Scenario "A plan without the alert address fails"
- [x] 1.24 organization-baseline, Scenario "The plan doesn't show the address"
- [x] 1.25 organization-baseline, Scenario "Only groups and the sink get the baseline's grants"
- [x] 1.26 stage-access, Scenario "The bootstrap read-write identity holds the baseline's roles"
- [x] 1.27 stage-access, Scenario "No read-only identity gains access through the baseline"
- [x] 1.28 stage-code, Scenario "The APIs stage 0 uses are turned on in the seed project" (three more APIs); "An API stage 0 stops managing stays on" still passes
- [x] 1.29 stage-code, Scenario "The baseline's objects have main's names"
- [x] 1.30 stage-code, Scenario "Keys, ring, bucket and project come from the inputs" (baseline objects outside the seed project); "Objects are marked as stage 0's" covers the logs project and the dataset
- [x] 1.31 bootstrap-targets, Scenario "The first run makes none of the baseline"
- [x] 1.32 bootstrap-targets, Scenario "The first run needs no alert address"; the other bootstrap-targets scenarios still pass
- [x] 1.33 stage-plan, Scenario "Stage 0 gets its settings" (`alert_email` from `ALERT_EMAIL`)
- [x] 1.34 stage-plan, Scenario "Stage 0 stops without the alert address"
- [x] 1.35 stage-apply, Scenario "Stage 0's Apply gets its settings" (nine inputs)
- [x] 1.36 plan-run, Scenario "The workflow passes the settings the bootstrap printed" (`ALERT_EMAIL` from `vars.GCP_ALERT_EMAIL`); stage-apply's "Apply gets the same inputs as Plan" still passes
- [x] 1.37 The stage's address lists in the tests and every existing scenario still pass; `go test ./...` (Go's test cache on) and `openspec validate --all --strict` green

## 2. Documentation

- [ ] 2.1 Update `config/gcp/org.yaml` (main's `logs`, `policies`, `groups`, `contacts`, with comments), `docs/design.md` (Stage 0: the baseline, the random logs ID, what stays by hand), `docs/bootstrap.md` (set `GCP_ALERT_EMAIL`; the billing export click; the new-organization gaps), `docs/owner-review.md` (design.md Open Questions, proposal's Known gaps) and `CLAUDE.md` (stage 0's layout, the `ALERT_EMAIL` setting)
- [ ] 2.2 design.md, Decision 1's differences from main: the logs project's APIs gain `disable_dependent_services = false` (the scenario "The logs project's APIs are on" asks for it; main leaves it unset), an update in place
- [ ] 2.3 `CLAUDE.md`, stage tests: the audit sink's `writer_identity` gets a stand-in in every stage 0 test file that plans the sink, not only in the files that check it (the provider checks a grant member's form at plan, and mock_provider's random value fails it); likewise every stage 0 test file that plans all of the stage gives `alert_email` (the contact needs it)
