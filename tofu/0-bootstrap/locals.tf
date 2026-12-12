locals {
  # What to grant beyond each stage's state (config/gcp/org.yaml): read from the repository,
  # not from Google Cloud.
  org = yamldecode(file("${path.module}/../../config/gcp/org.yaml"))

  # The three stages, in apply order. Each has a read-only and a read-write service account in
  # the seed project, its own state prefix and its own state key (docs/design.md, Access).
  stages = {
    bootstrap = "0-bootstrap"
    resman    = "1-resman"
    workloads = "2-workloads"
  }
  service_accounts = merge([
    for name, prefix in local.stages : {
      for mode in ["ro", "rw"] : "${name}-${mode}" => { stage = name, prefix = prefix, mode = mode }
    }
  ]...)
  # Names and IDs are built from the inputs, not read from the objects (design.md, Decision 4):
  # every planned grant shows who gets what before anything is applied.
  sa_email   = { for k, _ in local.service_accounts : k => "tackler-${k}@${var.seed_project}.iam.gserviceaccount.com" }
  sa_name    = { for k, email in local.sa_email : k => "projects/${var.seed_project}/serviceAccounts/${email}" }
  app_key_id = { for role, name in var.app_keys : role => "${var.kms_key_ring}/cryptoKeys/${name}" }

  # The identity pool, named by the seed project's number (an input: nothing is looked up).
  pool = "projects/${var.seed_project_number}/locations/global/workloadIdentityPools/github"
  # Who Google lets act for each of this repository's GitHub environments. plan: any run of it
  # on main (attribute.repo_env). apply and app-import: only the approver's own manual run of
  # the workflow of that name (attribute.approved, seed.tf).
  environment = {
    plan         = "principalSet://iam.googleapis.com/${local.pool}/attribute.repo_env/${var.repo}:plan"
    apply        = "principalSet://iam.googleapis.com/${local.pool}/attribute.approved/${var.repo}:apply"
    "app-import" = "principalSet://iam.googleapis.com/${local.pool}/attribute.approved/${var.repo}:app-import"
  }

  # attribute.approved (seed.tf): "<owner>/<repo>:<environment>" only for a first attempt of a
  # manual run, started by the approver (config/gcp/org.yaml), of the workflow named after the
  # environment (apply.yaml for apply, app-import.yaml for app-import) on main; "none" for
  # anything else. GitHub signs these claims, so a scheduled or pushed run, another workflow
  # naming the environment, a job of a reusable workflow it calls (job_workflow_ref), someone
  # else's run, or a re-run (which keeps the original actor) gets nothing.
  approved_mapping = join(" ", [
    "assertion.event_name == 'workflow_dispatch'",
    "&& assertion.actor_id == '${local.org.approver_github_id}'",
    "&& assertion.run_attempt == '1'",
    "&& assertion.workflow_ref == assertion.repository + '/.github/workflows/' + assertion.environment + '.yaml@refs/heads/main'",
    "&& assertion.job_workflow_ref == assertion.workflow_ref",
    "? assertion.repository + ':' + assertion.environment : 'none'",
  ])
}
