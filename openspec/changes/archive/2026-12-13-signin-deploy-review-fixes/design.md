## Context

Fixes from the security review of `signin-deploy` (proposal.md). Most items are one setting
each; three leave a real choice.

## Decisions

### Decision 1: Two Cloud Run roles, one limited by a condition to the service `tackler` (L7)

A condition on `resource.name` is evaluated against the resource each permission is checked on.
For Cloud Run that is `projects/<p>/locations/<l>/services/<name>` for a service's own
permissions, and its revisions sit under it (`…/services/<name>/revisions/<r>`). But
`run.services.list` and `run.locations.list` are checked on the location or project, and
`run.operations.*` on `projects/<p>/locations/<l>/operations/<o>`: a condition on the
service's name would refuse them, and the provider waits on operations after every create,
update and delete. One custom role can't be granted half with a condition, so the role is
split:

- `tacklerRunDeployer` (create, get, update, delete, get/setIamPolicy of services; revisions,
  configurations and routes read), granted with the condition
  `resource.name == "projects/<seed>/locations/<location>/services/tackler" ||
  resource.name.startsWith("projects/<seed>/locations/<location>/services/tackler/")`
  (title `the sign-in service only`).
- `tacklerRunLister` (`run.services.list`, `run.locations.list`, `run.operations.get`,
  `run.operations.list`), granted without a condition. It reads only: it can't change a service
  or its IAM.

`run.services.create` stays in the conditioned role: Cloud Run checks a create against the name
of the service to be made (`parent` + `serviceId`), as it does for the other per-service
permissions. Not confirmed against Google, whose reference couldn't be reached here:
**flagged for the first real Apply** (docs/owner-review.md). If stage 2's first Apply is
refused `run.services.create` on the location, moving `run.services.create` to
`tacklerRunLister` keeps the rest of the narrowing (setIamPolicy, update and delete stay on
`tackler` only); a create could then make another service, but not change its IAM or deploy to
it after.

### Decision 2: The callback check is a precondition of stage 2's service

The manifest's callback must equal `https://tackler-<seed number>.<location>.run.app/callback`;
the seed number is an input, known only at Plan. So the check is a `lifecycle` precondition on
`google_cloud_run_v2_service.tackler`: Plan fails, naming the manifest, its callback and the
address it should be, before anything is deployed. A `check` block would only warn.

The stage tests' seed number (`123456789012`) isn't the real one in the repository's manifest,
so the stage test harness, when it copies `config/` for stage 2, rewrites the copy's
`config/github/apps/signin.json` callback to the stage 2 test inputs' address. A Go test reads
the repository's manifest itself for its form.

### Decision 3: Other Cloud Run types are refused twice

At Apply (the guard that matters: it reads the plan that will run, modules included) a create
or update of any resource whose type starts with `google_cloud_run` but isn't
`google_cloud_run_v2_service` stops Apply before the push; so does a service image in
`after_unknown`. A stage text check (like "No public grant") refuses declaring one, so the
mistake shows in CI before any Plan.

### Decision 4: `iam.disableCrossProjectServiceAccountUsage` (M7)

What stages 0-2 attach: stage 2's service runs as `tackler-web`, both in the seed project. No
other resource in stages 0-2 names a service account to run as (grants to service accounts on
other projects and folders, impersonation through Workload Identity Federation, and
Google-managed identities such as the audit sink's writer are not attachments). So the rule
breaks nothing today; a later unit project that wants a seed project account must use its own.
