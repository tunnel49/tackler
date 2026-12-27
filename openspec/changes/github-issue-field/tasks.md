# Tasks

## 1. Making

- [ ] 1.1 Scenario "The provider offers only the resources listed"
- [ ] 1.2 Scenario "A missing issue field is made"
- [ ] 1.3 Scenario "An issue field that is already there is taken over"
- [ ] 1.4 Scenario "An issue field already as configured is taken over without a write"
- [ ] 1.5 Scenario "An issue field of another data type is not taken over"

## 2. Changing

- [ ] 2.1 Scenario "Options changed, moved and added keep the issues' values"
- [ ] 2.2 Scenario "A renamed option of an issue field keeps its issues"
- [ ] 2.3 Scenario "The options of an issue field are named by their IDs"
- [ ] 2.4 Scenario "A renamed issue field keeps its issues"
- [ ] 2.5 Scenario "An option taken out of an issue field is removed as planned"
- [ ] 2.6 Scenario "An option of an issue field that the plan didn't show is not removed"
- [ ] 2.7 Scenario "A rename together with a new, a moved or a removed option fails the plan"

## 3. Reading

- [ ] 3.1 Scenario "A matching issue field is left as it is"
- [ ] 3.2 Scenario "An issue field changed outside Tackler is set back"
- [ ] 3.3 Scenario "An issue field deleted outside Tackler is made again"
- [ ] 3.4 Scenario "An issue field gone since the plan is not changed"
- [ ] 3.5 Scenario "Issue fields that can't be read fail the plan"
- [ ] 3.6 Scenario "Planning an issue field from the state alone makes no request"

## 4. Others, taking out and refusals

- [ ] 4.1 Scenario "Other issue fields are left alone"
- [ ] 4.2 Scenario "An issue field taken out is only forgotten"
- [ ] 4.3 Scenario "A refused token for an issue field"
- [ ] 4.4 Scenario "A missing permission for an issue field"

## 5. Documentation

- [ ] 5.1 `docs/design.md` names the resource, its three requests and what taking it out leaves, what the fake GitHub API
  now answers, and the issue field's options among the lists that may be written whole
