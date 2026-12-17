# Scenario: The bootstrap read-write identity holds the baseline's roles
# (openspec/specs/stage-access/spec.md.)
# Planned with the repository's configuration (config/gcp/org-setup/, its `stages:`). The grants
# are read at stage-access's addresses, google_organization_iam_member.stage and
# google_billing_account_iam_member.stage, and the nine must be among them.
mock_provider "google" {}

# The test inputs (openspec/changes/archive/2026-12-12-stage-0-access/design.md, Decision 1),
# with the alert address.
variables {
  seed_project        = "t49-seedaa"
  seed_project_number = "123456789012"
  state_bucket        = "t49-tackler-state-aaaaaa"
  kms_key_ring        = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"
  state_keys          = {
    "0-bootstrap" = "t49-st0aaa"
    "1-resman"    = "t49-st1aaa"
    "2-workloads" = "t49-st2aaa"
  }
  app_keys            = {
    readonly = "t49-apprdo"
    repos    = "t49-apprep"
    labels   = "t49-applab"
    planning = "t49-applan"
  }
  repo                = "example/tackler"
  repo_id             = "1001"
  owner_id            = "2002"
  org_id              = "100000000001"
  billing_account     = "AAAAAA-BBBBBB-CCCCCC"
  alert_email         = "alerts@example.com"
}

# Stand-in values (openspec/changes/archive/2026-12-12-stage-0-grants-by-reference/design.md, Decision 2): under
# mock_provider a computed attribute gets a random value, so the attributes a grant may take its
# member or object from are given the values the provider returns for the test inputs.
override_resource {
  target = google_service_account.tackler["bootstrap-ro"]
  values = {
    email = "tackler-bootstrap-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-bootstrap-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.tackler["bootstrap-rw"]
  values = {
    email = "tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.tackler["resman-ro"]
  values = {
    email = "tackler-resman-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-resman-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.tackler["resman-rw"]
  values = {
    email = "tackler-resman-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-resman-rw@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.tackler["project-factory-ro"]
  values = {
    email = "tackler-project-factory-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-project-factory-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.tackler["workloads-ro"]
  values = {
    email = "tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.tackler["project-factory-rw"]
  values = {
    email = "tackler-project-factory-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-project-factory-rw@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.tackler["workloads-rw"]
  values = {
    email = "tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com"
  }
}
# FAST's IaC accounts (google_service_account.iac): one stand-in for all six, of the provider's
# form; a file that checks their grants gives each its own.
override_resource {
  target = google_service_account.iac
  values = {
    email = "iac@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_kms_crypto_key.state["bootstrap"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st0aaa" }
}
override_resource {
  target = google_kms_crypto_key.state["resman"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st1aaa" }
}
override_resource {
  target = google_kms_crypto_key.state["project-factory"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-stpfaa" }
}
override_resource {
  target = google_kms_crypto_key.state["workloads"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st2aaa" }
}
override_resource {
  target = google_kms_crypto_key.app["readonly"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-apprdo" }
}
override_resource {
  target = google_kms_crypto_key.app["repos"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-apprep" }
}
override_resource {
  target = google_kms_crypto_key.app["labels"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-applab" }
}
override_resource {
  target = google_kms_crypto_key.app["planning"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-applan" }
}
override_resource {
  target = google_kms_key_ring.tackler
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa" }
}
override_resource {
  target = google_project_iam_custom_role.import_jobs
  values = { name = "projects/t49-seedaa/roles/tacklerImportJobs" }
}
override_resource {
  target = google_project_iam_custom_role.key_importer
  values = { name = "projects/t49-seedaa/roles/tacklerKeyImporter" }
}
override_resource {
  target = google_project_iam_custom_role.key_lister
  values = { name = "projects/t49-seedaa/roles/tacklerKeyLister" }
}

override_resource {
  target = random_string.logs
  values = { result = "logsaa" }
}
override_resource {
  target = google_logging_project_bucket_config.audit
  values = { id = "projects/t49-logsaa/locations/europe-north1/buckets/audit-logs" }
}
override_resource {
  target = google_logging_organization_sink.audit
  values = { writer_identity = "serviceAccount:service-org-100000000001@gcp-sa-logging.iam.gserviceaccount.com" }
}
override_resource {
  target = google_service_account.web
  values = {
    email = "tackler-web@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-web@t49-seedaa.iam.gserviceaccount.com"
  }
}

run "bootstrap_read_write_holds_the_baselines_roles" {
  command = plan

  assert {
    condition = length(setsubtract(toset([
      { member = "serviceAccount:tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com", role = "roles/resourcemanager.organizationAdmin", on = "organizations/100000000001" },
      { member = "serviceAccount:tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com", role = "roles/resourcemanager.folderAdmin", on = "organizations/100000000001" },
      { member = "serviceAccount:tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com", role = "roles/resourcemanager.projectCreator", on = "organizations/100000000001" },
      { member = "serviceAccount:tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com", role = "roles/orgpolicy.policyAdmin", on = "organizations/100000000001" },
      { member = "serviceAccount:tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com", role = "roles/logging.admin", on = "organizations/100000000001" },
      { member = "serviceAccount:tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com", role = "roles/essentialcontacts.admin", on = "organizations/100000000001" },
      { member = "serviceAccount:tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com", role = "roles/bigquery.admin", on = "organizations/100000000001" },
      { member = "serviceAccount:tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com", role = "roles/serviceusage.serviceUsageAdmin", on = "organizations/100000000001" },
      { member = "serviceAccount:tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com", role = "roles/billing.admin", on = "billingAccounts/AAAAAA-BBBBBB-CCCCCC" },
    ]), toset(concat(
      [for k, g in google_organization_iam_member.stage : { member = g.member, role = g.role, on = "organizations/${trimprefix(g.org_id, "organizations/")}" }],
      [for k, g in google_billing_account_iam_member.stage : { member = g.member, role = g.role, on = "billingAccounts/${trimprefix(g.billing_account_id, "billingAccounts/")}" }],
    )))) == 0
    error_message = "the planned grants do not give tackler-bootstrap-rw roles/resourcemanager.organizationAdmin, roles/resourcemanager.folderAdmin, roles/resourcemanager.projectCreator, roles/orgpolicy.policyAdmin, roles/logging.admin, roles/essentialcontacts.admin, roles/bigquery.admin and roles/serviceusage.serviceUsageAdmin on the organization 100000000001, and roles/billing.admin on the billing account AAAAAA-BBBBBB-CCCCCC"
  }
}
