# The organization's objects stage 0 makes (docs/design.md, Stage 0): folder units, which holds
# a folder for each unit. Its configured roles are granted in access.tf, by reference.
resource "google_folder" "units" {
  display_name = "units"
  parent       = "organizations/${var.org_id}"
}

# One folder for each unit, directly inside the folder units. The units are in FAST's
# project-factory dataset (config/gcp/project-factory/, FAST v61.0.0): each
# folders/<unit>/.config.yaml is a unit. Read from the repository, not from Google Cloud.
resource "google_folder" "unit" {
  for_each     = { for c in fileset("${path.module}/../../config/gcp/project-factory", "folders/*/.config.yaml") : split("/", c)[1] => {} }
  display_name = each.key
  parent       = google_folder.units.name

  # A unit taken out of config/gcp/project-factory/ keeps its folder: a plan that would delete
  # one fails.
  lifecycle {
    prevent_destroy = true
  }
}

# The organization baseline (spec organization-baseline): folder foundation holds what every
# unit shares, such as the logs project.
resource "google_folder" "foundation" {
  display_name = "foundation"
  parent       = "organizations/${var.org_id}"
  lifecycle {
    prevent_destroy = true
  }
}

# The logs project: the organization's audit logs and the billing export, in foundation. A
# project ID can't change and stays taken after deletion, so it is opaque (t49-<random>, made once
# and kept in the state); the display name and labels say what the project is for.
resource "random_string" "logs" {
  length  = 6
  upper   = false
  special = false
}

resource "google_project" "logs" {
  project_id = "t49-${random_string.logs.result}"
  name       = local.org.logs.project
  # managed-by and tackler-stage come from the provider's default_labels. Classes
  # (docs/design.md): Tackler's own; audit logs name people and principals.
  labels          = { tackler-role = "audit-logs", integrity-tier = "control", data-class = "confidential" }
  folder_id       = google_folder.foundation.folder_id
  billing_account = var.billing_account
  deletion_policy = "PREVENT"
  lifecycle {
    prevent_destroy = true
  }
}

# Lets iac-org-rw update the logs project (its display name and labels; access.tf,
# iac_org_logs_updater), as the seed project's tacklerProjectUpdater does there.
resource "google_project_iam_custom_role" "logs_updater" {
  project     = google_project.logs.project_id
  role_id     = "tacklerProjectUpdater"
  title       = "tackler project updater"
  description = "Update the project's display name and labels; nothing else"
  permissions = ["resourcemanager.projects.update"]
}

# The logs project's APIs, never turned off by a plan (as the seed project's).
resource "google_project_service" "logs" {
  for_each                   = toset(["logging.googleapis.com", "bigquery.googleapis.com"])
  project                    = google_project.logs.project_id
  service                    = each.key
  disable_on_destroy         = false
  disable_dependent_services = false
}

# The organization's audit logs are kept in the log bucket audit-logs, for the configured days.
resource "google_logging_project_bucket_config" "audit" {
  project        = google_project.logs.project_id
  location       = var.location
  bucket_id      = "audit-logs"
  retention_days = local.org.logs.retention_days
  depends_on     = [google_project_service.logs]
}

# Every project's audit logs (admin activity, system events, policy denials) go to that bucket.
# Data-access logs stay off: they are where logging costs grow.
resource "google_logging_organization_sink" "audit" {
  name             = "audit-logs"
  org_id           = var.org_id
  include_children = true
  destination      = "logging.googleapis.com/${google_logging_project_bucket_config.audit.id}"
  filter           = "logName:\"/logs/cloudaudit.googleapis.com\""
}

# The sink's own identity may write to the logs project's log buckets, and nothing else.
resource "google_project_iam_member" "audit_sink" {
  project = google_project.logs.project_id
  role    = "roles/logging.bucketWriter"
  member  = google_logging_organization_sink.audit.writer_identity
}

# The billing export lands here. Turning the export on is a Console click the API doesn't offer
# (docs/bootstrap.md).
resource "google_bigquery_dataset" "billing" {
  project       = google_project.logs.project_id
  dataset_id    = "billing_export"
  location      = "EU"
  friendly_name = "Billing export"
  depends_on    = [google_project_service.logs]
}

# The organization policies (config/gcp/org-setup/organization/org-policies/, locals.tf), one rule per object: on/off rules
# enforced, list rules allowing only the listed values. A rule taken out of the configuration is
# lifted.
resource "google_org_policy_policy" "boolean" {
  for_each = toset(local.enforced_policies)
  name     = "organizations/${var.org_id}/policies/${each.key}"
  parent   = "organizations/${var.org_id}"
  spec {
    rules {
      enforce = "TRUE"
    }
  }
}

resource "google_org_policy_policy" "list" {
  for_each = local.allowed_policies
  name     = "organizations/${var.org_id}/policies/${each.key}"
  parent   = "organizations/${var.org_id}"
  spec {
    rules {
      values {
        allowed_values = each.value
      }
    }
  }
}

# Every Cloud Run service carries limits, so that a flood of calls can't run up a bill: one instance
# at most, and ten calls at a time in it. Cloud Run has no setting for calls per second. The
# condition names the fields of Cloud Run's v1 API, as Google's custom constraints for it do.
resource "google_org_policy_custom_constraint" "service_limits" {
  parent         = "organizations/${var.org_id}"
  name           = "custom.cloudRunServiceLimits"
  display_name   = "A Cloud Run service has limits"
  description    = "Set the service's maximum of instances to 1, and the calls at a time (concurrency) to 10 at most."
  resource_types = ["run.googleapis.com/Service"]
  method_types   = ["CREATE", "UPDATE"]
  action_type    = "ALLOW"
  condition      = "'run.googleapis.com/maxScale' in resource.metadata.annotations && resource.metadata.annotations['run.googleapis.com/maxScale'] == '1' && has(resource.spec.template.spec.containerConcurrency) && resource.spec.template.spec.containerConcurrency >= 1 && resource.spec.template.spec.containerConcurrency <= 10"
}

# A dry run: what breaks the rule is written to the audit logs, and nothing is refused (tackler#495).
resource "google_org_policy_policy" "service_limits" {
  name   = "organizations/${var.org_id}/policies/${google_org_policy_custom_constraint.service_limits.name}"
  parent = "organizations/${var.org_id}"
  dry_run_spec {
    rules {
      enforce = "TRUE"
    }
  }
}

# The admin groups (groups: in config/gcp/org-setup/organization/.config.yaml and
# billing-accounts/default.yaml; made by hand in Cloud Identity): roles go to groups, never to a
# person, so a second admin is a group membership.
resource "google_organization_iam_member" "groups" {
  for_each = merge([
    for g, roles in try(local.org.groups.organization, {}) : { for r in roles : "${g} ${r}" => { group = g, role = r } }
  ]...)
  org_id = var.org_id
  role   = each.value.role
  member = "group:${each.value.group}"
}

resource "google_billing_account_iam_member" "groups" {
  for_each = merge([
    for g, roles in try(local.org.groups.billing_account, {}) : { for r in roles : "${g} ${r}" => { group = g, role = r } }
  ]...)
  billing_account_id = var.billing_account
  role               = each.value.role
  member             = "group:${each.value.group}"
}

# Who gets Google's mail for the organization (contacts: in
# config/gcp/org-setup/organization/.config.yaml). `alerts` stands for the address the stage is
# given as a setting (input alert_email).
resource "google_essential_contacts_contact" "org" {
  for_each                            = try(local.org.contacts, {})
  parent                              = "organizations/${var.org_id}"
  email                               = var.alert_email
  language_tag                        = "en"
  notification_category_subscriptions = each.value
  lifecycle {
    # Not a required input, so a plan without it fails here, naming the setting.
    precondition {
      condition     = var.alert_email != null
      error_message = "stage 0 needs the input alert_email (the setting ALERT_EMAIL), the address Google's mail goes to"
    }
  }
}

# The budget for the whole billing account: it warns by mail and stops nothing. Google mails the
# billing account's administrators and users. The alert address gets the mail too, since Cloud Identity
# Free has no mailboxes.
resource "google_monitoring_notification_channel" "alerts" {
  project      = var.seed_project
  type         = "email"
  display_name = "The alert address"
  description  = local.description
  labels       = { email_address = var.alert_email }
  # iac-org-rw makes it with a role this stage gives it.
  depends_on = [google_project_service.seed, google_project_iam_member.stage]
}

resource "google_billing_budget" "all" {
  billing_account = var.billing_account
  display_name    = "Everything (managed by Tackler)"
  # No projects and no services named: all of them count, and so does what credits pay for.
  budget_filter {
    calendar_period        = "MONTH"
    credit_types_treatment = "EXCLUDE_ALL_CREDITS"
  }
  # The currency has to be the billing account's, or Google refuses the budget.
  amount {
    specified_amount {
      currency_code = "USD"
      units         = "10"
    }
  }
  dynamic "threshold_rules" {
    for_each = [0.5, 0.9, 1]
    content {
      threshold_percent = threshold_rules.value
    }
  }
  threshold_rules {
    threshold_percent = 1
    spend_basis       = "FORECASTED_SPEND"
  }
  all_updates_rule {
    monitoring_notification_channels = [google_monitoring_notification_channel.alerts.name]
  }
  depends_on = [google_project_service.seed, google_billing_account_iam_member.stage]
}

# What stage 0 hands on: the units folder's ID and the unit folders' IDs by unit. The project
# factory reads it from the bucket iac-outputs, as FAST's tfvars/0-org-setup.auto.tfvars.json
# (FAST v61.0.0, output-files.tf; Tackler's keys, docs/fast.md).
resource "google_storage_bucket_object" "tfvars" {
  bucket       = google_storage_bucket.fast["iac-outputs"].name
  name         = "tfvars/0-org-setup.auto.tfvars.json"
  content_type = "application/json"
  content = jsonencode({
    units_folder = google_folder.units.folder_id
    units        = { for unit, folder in google_folder.unit : unit => folder.folder_id }
  })
}
