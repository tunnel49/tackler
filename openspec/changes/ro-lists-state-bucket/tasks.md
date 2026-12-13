## 1. Test list (one red-green-refactor cycle each)

- [x] 1.1 stage-access, Scenario "A read-only identity lists the state bucket's object names"
- [x] 1.2 stage-access, Scenario "A read-only identity can't read the bucket's settings or another stage's state" allows the listing clause
- [x] 1.3 bootstrap-program, the sweep's read-only prefix condition is stage 0's, with the listing clause (unit test)
- [x] 1.4 bootstrap-program, Scenarios "An organization set up from main loses the read-only identities' extra access", "Missing stage access is given" and "The preview lists the removals" with the listing kept

## 2. Docs

- [x] 2.1 docs/design.md and docs/owner-review.md say the read-only identities list the bucket
