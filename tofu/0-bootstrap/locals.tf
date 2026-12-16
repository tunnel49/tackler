locals {
  # The org-setup dataset (config/gcp/org-setup/, in FAST's 0-org-setup layout): what to grant
  # beyond each stage's state, and the organization baseline's settings. Read from the
  # repository, not from Google Cloud. A file of comments only is empty; one that isn't YAML, or
  # isn't a mapping, is read as empty here and refused (checks.tf, not_mappings).
  dataset_dir = "${path.module}/../../config/gcp/org-setup"
  dataset_text = {
    for f in fileset(local.dataset_dir, "**") : f => file("${local.dataset_dir}/${f}")
  }
  dataset = {
    for f, text in local.dataset_text : f => try(yamldecode(text), null)
  }
  not_mappings = sort([
    for f, text in local.dataset_text : f
    if !try(yamldecode(text) == null || can(keys(yamldecode(text))), false)
  ])

  # The files with roles (iam_by_principals), by the object they grant on.
  iam_files = {
    seed_project    = "projects/core/iac-0.yaml"
    organization    = "organization/.config.yaml"
    units_folder    = "folders/units/.config.yaml"
    billing_account = "billing-accounts/default.yaml"
  }
  # Tackler's identities, as FAST writes its IaC accounts: the seed project (iac-0) and the
  # account's name.
  identity_prefix = "$iam_principals:service_accounts/iac-0/"
  principals = flatten([
    for scope, f in local.iam_files : [
      for principal, roles in try(local.dataset[f].iam_by_principals, {}) : {
        scope     = scope
        file      = f
        principal = principal
        roles     = roles
        group     = startswith(principal, "group:") ? trimprefix(principal, "group:") : null
        account   = startswith(principal, local.identity_prefix) ? trimprefix(principal, local.identity_prefix) : null
      }
    ]
  ])
  # An account of Tackler's, by the key stage 0 uses for it (tackler-bootstrap-rw → bootstrap-rw).
  identity_entries = [
    for p in local.principals : merge(p, { identity = trimprefix(p.account, "tackler-") }) if p.account != null
  ]
  # The org policy files, one per service.
  policy_files = sort(fileset(local.dataset_dir, "organization/org-policies/*.yaml"))
  policy_constraints = flatten([
    for f in local.policy_files : [
      for constraint in try(keys(local.dataset[f]), []) : { file = f, constraint = constraint, policy = local.dataset[f][constraint] }
    ]
  ])
  # FAST's rule shapes Tackler applies: exactly one rule, `enforce: true` or an allow list.
  policy_entries = [
    for e in local.policy_constraints : {
      file       = e.file
      constraint = e.constraint
      enforce = try(
        join(",", keys(e.policy)) == "rules" && length(e.policy.rules) == 1 &&
        join(",", keys(e.policy.rules[0])) == "enforce" && e.policy.rules[0].enforce == true,
        false
      )
      allow = try(
        join(",", keys(e.policy)) == "rules" && length(e.policy.rules) == 1 &&
        join(",", keys(e.policy.rules[0])) == "allow" && join(",", keys(e.policy.rules[0].allow)) == "values",
        false
      ) ? e.policy.rules[0].allow.values : null
    }
  ]

  # The configuration in the shape the stage's objects are keyed by (their addresses are kept;
  # design.md of config-fast-dataset, Decision 5).
  org = {
    approver_github_id = local.dataset["defaults.yaml"].tackler.approver_github_id
    logs = {
      project        = local.dataset["projects/core/log-0.yaml"].descriptive_name
      retention_days = local.dataset["projects/core/log-0.yaml"].log_buckets["audit-logs"].retention
    }
    policies = {
      enforce = distinct([for e in local.policy_entries : e.constraint if e.enforce])
      allow   = { for c, values in { for e in local.policy_entries : e.constraint => e.allow... if e.allow != null } : c => values[0] }
    }
    groups = {
      for scope in ["organization", "billing_account"] : scope => {
        for p in local.principals : p.group => p.roles if p.scope == scope && p.group != null
      }
    }
    # $email_addresses:alerts stands for the address the stage is given (input alert_email).
    contacts = {
      for c, kinds in try(local.dataset["organization/.config.yaml"].contacts, {}) :
      (c == "$email_addresses:alerts" ? "alerts" : c) => kinds
    }
    stages = {
      for scope, f in local.iam_files : scope => {
        for e in local.identity_entries : e.identity => e.roles if e.scope == scope
      }
    }
  }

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
  # manual run, started by the approver (config/gcp/org-setup/defaults.yaml), of the workflow named after the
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
