# Scenario: The budget covers the whole billing account
# (openspec/specs/organization-baseline/spec.md.)

mock_provider "google" {}
# The test inputs (openspec/changes/archive/2026-12-12-stage-0-access/design.md, Decision 1).
variables {
  seed_project        = "t49-seedaa"
  seed_project_number = "123456789012"
  state_bucket        = "t49-tackler-state-aaaaaa"
  kms_key_ring        = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"
  state_keys = {
    "0-org-setup" = "t49-st0aaa"
    "1-resman"    = "t49-st1aaa"
    "2-github"    = "t49-st2aaa"
    "3-weave"     = "t49-st3aaa"
  }
  app_keys = {
    readonly = "t49-apprdo"
    repos    = "t49-apprep"
    labels   = "t49-applab"
    planning = "t49-applan"
  }
  repo            = "example/tackler"
  repo_id         = "1001"
  owner_id        = "2002"
  org_id          = "100000000001"
  billing_account = "AAAAAA-BBBBBB-CCCCCC"
  alert_email     = "alerts@example.com"
}

# Stand-in values (openspec/changes/archive/2026-12-12-stage-0-grants-by-reference/design.md, Decision 2): under
# mock_provider a computed attribute gets a random value, so the attributes a grant may take its
# member or object from are given the values the provider returns for the test inputs.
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
  target = google_kms_crypto_key.state["weave"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st3aaa" }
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

override_resource {
  target = google_monitoring_notification_channel.alerts
  values = { name = "projects/t49-seedaa/notificationChannels/1234567890" }
}

run "the_budget_covers_the_whole_billing_account" {
  command = plan

  assert {
    condition     = try(google_billing_budget.all.billing_account == "AAAAAA-BBBBBB-CCCCCC", false)
    error_message = "stage 0 plans no budget (google_billing_budget.all) on the billing account AAAAAA-BBBBBB-CCCCCC"
  }
  assert {
    condition     = try(google_billing_budget.all.amount[0].specified_amount[0].units == "10" && google_billing_budget.all.amount[0].specified_amount[0].currency_code == "USD" && google_billing_budget.all.budget_filter[0].calendar_period == "MONTH", false)
    error_message = "the budget is not $10 a month"
  }
  assert {
    condition     = try(google_billing_budget.all.budget_filter[0].credit_types_treatment == "EXCLUDE_ALL_CREDITS", false)
    error_message = "the budget leaves out what credits pay for"
  }
  assert {
    condition = try(toset([for r in google_billing_budget.all.threshold_rules : "${r.threshold_percent} ${coalesce(r.spend_basis, "CURRENT_SPEND")}"]) == toset([
      "0.5 CURRENT_SPEND", "0.9 CURRENT_SPEND", "1 CURRENT_SPEND", "1 FORECASTED_SPEND",
    ]), false)
    error_message = "the budget does not warn at exactly 50, 90 and 100% spent and 100% forecast"
  }
  assert {
    condition     = try(google_monitoring_notification_channel.alerts.type == "email" && nonsensitive(google_monitoring_notification_channel.alerts.labels.email_address) == "alerts@example.com", false)
    error_message = "no mail channel is planned for the alert address"
  }
  assert {
    condition     = try(contains(google_billing_budget.all.all_updates_rule[0].monitoring_notification_channels, "projects/t49-seedaa/notificationChannels/1234567890") && google_billing_budget.all.all_updates_rule[0].disable_default_iam_recipients != true, false)
    error_message = "the budget's mail does not go to both the alert address and the billing account's administrators"
  }
}
