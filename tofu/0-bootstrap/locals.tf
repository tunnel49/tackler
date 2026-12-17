locals {
  # The organization's configuration, read from the repository, not from Google Cloud: files of
  # FAST's dataset (FAST v61.0.0) under config/gcp/org-setup/, one per object. A file left out
  # holds nothing. `org` gathers them, by scope.
  setup = "${path.module}/../../config/gcp/org-setup"
  setup_files = {
    cicd            = "cicd.yaml"
    logs            = "projects/core/log-0.yaml"
    organization    = "organization/.config.yaml"
    seed_project    = "projects/core/iac-0.yaml"
    units_folder    = "folders/units/.config.yaml"
    billing_account = "billing-accounts/default.yaml"
  }
  setup_data = {
    for k, f in local.setup_files : k => yamldecode(file("${local.setup}/${f}")) if fileexists("${local.setup}/${f}")
  }
  org = {
    approver_github_id = local.setup_data.cicd.approver_github_id
    logs = {
      project        = local.setup_data.logs.name
      retention_days = local.setup_data.logs.log_buckets["audit-logs"].retention
    }
    contacts = try(local.setup_data.organization.contacts, {})
    groups = {
      for scope in ["organization", "billing_account"] : scope => try(local.setup_data[scope].groups, {})
    }
    stages = {
      for scope in ["seed_project", "organization", "units_folder", "billing_account"] : scope => try(local.setup_data[scope].stages, {})
    }
  }

  # The organization policies, in FAST's form (FAST v61.0.0): one file per service under
  # config/gcp/org-setup/organization/org-policies/, each constraint -> rules. A rule
  # `enforce: true` is an on/off rule enforced; a rule `allow: { values: [...] }` a list rule.
  policy_dir = "${path.module}/../../config/gcp/org-setup/organization/org-policies"
  policies = merge([
    for f in fileset(local.policy_dir, "*.yaml") : yamldecode(file("${local.policy_dir}/${f}"))
  ]...)
  enforced_policies = [for c, p in local.policies : c if try(p.rules[0].enforce, false) == true]
  allowed_policies  = { for c, p in local.policies : c => p.rules[0].allow.values if can(p.rules[0].allow.values) }

  # The four stages, in apply order. Each has a read-only and a read-write service account in
  # the seed project, its own state prefix and its own state key (docs/design.md, Access).
  stages = {
    bootstrap         = "0-bootstrap"
    resman            = "1-resman"
    "project-factory" = "2-project-factory"
    workloads         = "2-workloads"
  }
  service_accounts = merge([
    for name, prefix in local.stages : {
      for mode in ["ro", "rw"] : "${name}-${mode}" => { stage = name, prefix = prefix, mode = mode }
    }
  ]...)

  # The identity pool, named by the seed project's number (an input: nothing is looked up). Its
  # principals are members, not an object a grant names, so they are built from the input, not
  # read from google_iam_workload_identity_pool.github.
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
  # manual run, started by the approver (config/gcp/org-setup/cicd.yaml), of the workflow named after the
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
