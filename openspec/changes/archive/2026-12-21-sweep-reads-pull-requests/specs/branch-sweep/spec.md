## MODIFIED Requirements

### Requirement: The sweep workflow runs after every merge and only runs the command
The workflow `.github/workflows/sweep-branches.yaml` SHALL run on every push to `main`, once a day
and when started by hand, with no input; SHALL have one job that holds `contents: write` and
`pull-requests: read` and no other permission, in one concurrency group that never cancels a run;
and SHALL only check out the code, install the toolchain and run `sweep-branches` with the job's
token.

#### Scenario: The sweep runs after a merge, daily and by hand
- **WHEN** the workflow file is read
- **THEN** it runs on `push` to `main`, on a `schedule` and on `workflow_dispatch` with no input, and on nothing else

#### Scenario: The sweep job holds only what it needs
- **WHEN** the workflow file is read
- **THEN** the workflow's permissions are `contents: read`, its one job's are `contents: write` and `pull-requests: read` alone, and the job is in a concurrency group that doesn't cancel a run in progress
- **AND** its steps are the checkout (without kept credentials), the toolchain and `go run ./cmd/sweep-branches` with `GITHUB_TOKEN` set to the job's token
