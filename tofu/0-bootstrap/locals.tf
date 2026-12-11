locals {
  org = yamldecode(file("${path.module}/../../config/org.yaml"))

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

  # GitHub App keys (import-only, KMS signs with them; .github/actions/app-token).
  app_keys = ["readonly", "repos", "labels", "planning"]

  pool         = "projects/${data.google_project.seed.number}/locations/global/workloadIdentityPools/github"
  environment  = { for e in ["plan", "apply", "app-import"] : e => "principalSet://iam.googleapis.com/${local.pool}/attribute.environment/${e}" }
  impersonator = { ro = local.environment.plan, rw = local.environment.apply }
}

data "google_project" "seed" {
  project_id = var.seed_project
}
