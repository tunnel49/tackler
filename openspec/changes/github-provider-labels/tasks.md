## 1. Test list (one red-green-refactor cycle each, in this order; the list changes as the design emerges)

Behaviour tests build the provider and run real OpenTofu against the fake GitHub API
(`tests/behaviour/`); the fake learns labels and issues as the items need them.

- [x] 1.1 github-provider, Scenario "OpenTofu installs the provider from a local directory" (first dependency in `go.mod`: the plugin framework, version checked on proxy.golang.org)
- [x] 1.2 github-provider, Scenario "The provider offers labels only"
- [x] 1.3 github-provider, Scenario "A missing label is created" (go-github enters `go.mod` here, the first call to GitHub; version checked on proxy.golang.org)
- [x] 1.4 github-provider, Scenario "A label carries no mark of Tackler"
- [x] 1.5 github-provider, Scenario "A saved plan is applied with the apply's token"
- [x] 1.6 github-provider, Scenario "Planning from the state alone makes no request"
- [x] 1.7 github-provider, Scenario "An empty token stops before any request" (go-github refuses the empty token when the client is made; the no-request check bites once Read calls GitHub, 1.8 on)
- [x] 1.8 github-provider, Scenario "A matching label is left as it is"
- [x] 1.9 github-provider, Scenario "A label changed outside Tackler is set back" (Update sends a `PATCH` of the changed colour only; `id` keeps its state value)
- [x] 1.9a github-provider, Scenario "A matching label is left as it is": a label configured with no `description` plans no change after it is applied (the state holds no null where GitHub returns `""`)
- [x] 1.9b github-provider, Scenario "A label changed outside Tackler is set back": a description changed outside Tackler is set back with a `PATCH` carrying only the description
- [x] 1.10 github-provider, Scenario "A label deleted outside Tackler is created again" (Read takes the label out of the state on any 404 for now)
- [x] 1.11 github-provider, Scenario "A hidden repository fails the read" (Read, which now drops the label on any 404, reads the repository after a 404 and fails when that is a 404 too: design.md Decision 5)
- [x] 1.12 github-provider, Scenario "A new name renames the label in place" (Update sends `new_name`; the id, `<repository>/<name>`, is planned unknown on a rename and follows the new name; the fake GitHub API keeps issues' labels through a rename and a deletion)
- [x] 1.13 github-provider, Scenario "A new repository replaces the label" (`repository` requires replacement; Delete sends a `DELETE` of the label in the state's repository; on a replace the id is planned unknown by the create, so 1.12's ModifyPlan needs no change; the fake GitHub API learns `DELETE`)
- [x] 1.14 github-provider, Scenario "Other labels are left alone" (passed at once: every request names only the configured label; shown red by a Read fetching `bug` and a Create patching every label)
- [x] 1.15 github-provider, Scenario "A label taken out of the configuration is deleted" (passed at once: 1.13's Delete; shown red by a Delete that does nothing and one in the wrong repository)
- [x] 1.16 github-provider, Scenario "A label already gone is deleted without error" (Delete takes any 404 as done, with no read of the repository: the spec asks only Read to fail on a hidden repository, and a deleted label has already left the configuration)
- [x] 1.17 github-provider, Scenario "A refused token" and "A missing permission" (one message function for every call: 401 says the token was refused, 403 says a permission was refused and names what was attempted, any other error as it is)
- [x] 1.18 github-provider, Scenario "An import of a label fails" (no code: github_label has no ImportState, so the plugin framework refuses the import before any call; the test was shown to fail with a temporary ImportState)
- [x] 1.19 github-provider, Scenario "No write replaces a whole object" (a check after every provider test that the fake got no `PUT` and no write naming more than one label); object-writes' existing text check covers the provider's code with no new test (passed at once; shown red by an Update that also sent a `PUT`)
- [x] 1.20 Whole suite green: `go test -count=1 ./...` (with `tofu` on PATH), `openspec validate --all --strict` (ci needs no change: it installs `tofu` and downloads the modules; the provider tests also pass with an empty module cache, no CLI configuration and `CI` set)

## 2. Documentation

- [x] 2.1 Update `docs/design.md` (the provider: source address, mirror, label resource, no import, `GITHUB_API_URL`), `CLAUDE.md` (commands and layout: the provider command, its logic, its dependencies, the fake's labels), and `docs/owner-review.md` (A9 option; no import, a departure from main; `GITHUB_API_URL` instead of `TACKLER_API_URL`); check by reading them against the spec

## Workflow follow-up

- 9b: rename `github_issue_label` to `github_label` in spec `stage-apply`'s stage 2 scenarios and the tests that use it.
