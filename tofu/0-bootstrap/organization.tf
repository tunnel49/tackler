# Organization baseline: top folders, logging, billing export, org policies, admin groups and
# contacts (config/gcp/org.yaml). FAST stage 0's org setup, in small.

# Made by hand in the bootstrap (steps 4 and 5), adopted here.
resource "google_folder" "foundation" {
  display_name = "foundation"
  parent       = "organizations/${var.org_id}"
  lifecycle {
    prevent_destroy = true
  }
}

resource "google_folder" "units" {
  display_name = "units"
  parent       = "organizations/${var.org_id}"
  lifecycle {
    prevent_destroy = true
  }
}

# t49-logs: the organization's audit logs and the billing export, in foundation. A project ID
# can't change and is unique across all of Google, so it is opaque (t49-<random>); the name and
# labels say what the project is for, and can change.
resource "random_string" "logs" {
  length  = 6
  upper   = false
  special = false
}

resource "google_project" "logs" {
  project_id = "t49-${random_string.logs.result}"
  name       = local.org.logs.project
  # Classes (docs/design.md): Tackler's own, audit logs name people and principals.
  labels          = { tackler-role = "audit-logs", integrity-tier = "control", data-class = "confidential" }
  folder_id       = google_folder.foundation.folder_id
  billing_account = var.billing_account
  deletion_policy = "PREVENT"
}

resource "google_project_service" "logs" {
  for_each           = toset(["logging.googleapis.com", "bigquery.googleapis.com"])
  project            = google_project.logs.project_id
  service            = each.key
  disable_on_destroy = false
}

resource "google_logging_project_bucket_config" "audit" {
  project        = google_project.logs.project_id
  location       = var.location
  bucket_id      = "audit-logs"
  retention_days = local.org.logs.retention_days
  depends_on     = [google_project_service.logs]
}

# Every project's audit logs (admin activity, system events, policy denials) into that bucket.
# Data-access logs stay off: they are where logging costs grow.
resource "google_logging_organization_sink" "audit" {
  name             = "audit-logs"
  org_id           = var.org_id
  include_children = true
  destination      = "logging.googleapis.com/${google_logging_project_bucket_config.audit.id}"
  filter           = "logName:\"/logs/cloudaudit.googleapis.com\""
}

resource "google_project_iam_member" "audit_sink" {
  project = google_project.logs.project_id
  role    = "roles/logging.bucketWriter"
  member  = google_logging_organization_sink.audit.writer_identity
}

# Billing export lands here. Turning the export on is a Console click the API doesn't offer
# (docs/bootstrap.md, step 8).
resource "google_bigquery_dataset" "billing" {
  project       = google_project.logs.project_id
  dataset_id    = "billing_export"
  location      = "EU"
  friendly_name = "Billing export"
  labels        = { tackler-role = "billing-export" }
  depends_on    = [google_project_service.logs]
}

# Org policies (config/gcp/org.yaml, policies): boolean constraints and allowed-value lists.
resource "google_org_policy_policy" "boolean" {
  for_each = toset(local.org.policies.enforce)
  name     = "organizations/${var.org_id}/policies/${each.key}"
  parent   = "organizations/${var.org_id}"
  spec {
    rules {
      enforce = "TRUE"
    }
  }
}

resource "google_org_policy_policy" "list" {
  for_each = local.org.policies.allow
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

# Admin groups (made by hand in Cloud Identity, docs/bootstrap.md step 2): roles go to groups,
# never to a person, so a second admin is a group membership.
resource "google_organization_iam_member" "groups" {
  for_each = merge([
    for g, roles in local.org.groups.organization : { for r in roles : "${g} ${r}" => { group = g, role = r } }
  ]...)
  org_id = var.org_id
  role   = each.value.role
  member = "group:${each.value.group}"
}

resource "google_billing_account_iam_member" "groups" {
  for_each = merge([
    for g, roles in local.org.groups.billing_account : { for r in roles : "${g} ${r}" => { group = g, role = r } }
  ]...)
  billing_account_id = var.billing_account
  role               = each.value.role
  member             = "group:${each.value.group}"
}

resource "google_essential_contacts_contact" "org" {
  for_each                            = local.org.contacts
  parent                              = "organizations/${var.org_id}"
  email                               = each.key == "alerts" ? var.alert_email : each.key
  language_tag                        = "en"
  notification_category_subscriptions = each.value
}
