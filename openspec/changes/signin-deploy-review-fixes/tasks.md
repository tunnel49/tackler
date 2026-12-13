# Tasks

Canon TDD test list, from the changed and added scenarios. One item at a time; the list changes
as the design emerges.

## 1. Test list

- [x] 1.1 Scenario "CPU is kept between requests" (M2)
- [ ] 1.2 Scenario "A service account is used only in its own project" (M7)
- [ ] 1.3 Scenario "The service is given the App's manifest"
- [ ] 1.4 Scenario "A manifest whose callback is another address"
- [ ] 1.5 Scenario "A manifest whose callback is the service's address"
- [ ] 1.6 Scenario "The repository's manifest names the seed project's service"
- [ ] 1.7 Scenario "Stage code declares no other Cloud Run resource" (M6)
- [ ] 1.8 Scenario "The plan makes another Cloud Run resource" (M6)
- [ ] 1.9 Scenario "The plan's image is known only after apply" (M6)
- [ ] 1.10 Scenario "The workloads read-write identity manages Cloud Run", changed: two roles (L7)
- [ ] 1.11 Scenario "The deployer role reaches only the service tackler" (L7)
- [ ] 1.12 Scenario "The image runs as 65532 whatever the base says" (L9)

## 2. Documentation

- [ ] 2.1 docs/bootstrap.md "Bringing up the sign-in page" (stage 2 first, then /setup and the
  import), docs/design.md, docs/owner-review.md (Decision 1 flagged for the first real Apply),
  CLAUDE.md
