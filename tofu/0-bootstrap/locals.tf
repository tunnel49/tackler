locals {
  org = yamldecode(file("${path.module}/../../config/gcp/org.yaml"))

  # The three roots, in apply order. Each has a read-only and a read-write service account in
  # t49-seed, its own state prefix and its own state key (docs/design.md, Roots).
  roots = {
    bootstrap = "0-bootstrap"
    resman    = "1-resman"
    workloads = "2-workloads"
  }
  service_accounts = merge([
    for name, prefix in local.roots : {
      for mode in ["ro", "rw"] : "${name}-${mode}" => { root = name, prefix = prefix, mode = mode }
    }
  ]...)
  sa_email = { for k, _ in local.service_accounts : k => "tackler-${k}@${var.seed_project}.iam.gserviceaccount.com" }

  # GitHub App keys (import-only, KMS signs with them; .github/actions/mint-app-token).
  app_keys = ["readonly", "repos", "labels", "planning"]

  pool = "projects/${data.google_project.seed.number}/locations/global/workloadIdentityPools/github"
  # Who Google lets act for each of this repository's GitHub environments. plan: any run of it
  # on main (attribute.repo_env). apply and app-import: only the approver's own manual run of
  # the workflow of that name (attribute.approved, seed.tf).
  environment = {
    plan         = "principalSet://iam.googleapis.com/${local.pool}/attribute.repo_env/${var.repo}:plan"
    apply        = "principalSet://iam.googleapis.com/${local.pool}/attribute.approved/${var.repo}:apply"
    "app-import" = "principalSet://iam.googleapis.com/${local.pool}/attribute.approved/${var.repo}:app-import"
  }
  approved_mapping = join(" ", [
    "assertion.event_name == 'workflow_dispatch'",
    "&& assertion.actor_id == '${local.org.approver_github_id}'",
    "&& assertion.run_attempt == '1'",
    "&& assertion.workflow_ref == assertion.repository + '/.github/workflows/' + assertion.environment + '.yaml@refs/heads/main'",
    "&& assertion.job_workflow_ref == assertion.workflow_ref",
    "? assertion.repository + ':' + assertion.environment : 'none'",
  ])
}

data "google_project" "seed" {
  project_id = var.seed_project
}
