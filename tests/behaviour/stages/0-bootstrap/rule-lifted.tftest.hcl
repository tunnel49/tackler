# Scenario: A rule taken out is lifted
# (openspec/specs/organization-baseline/spec.md.)
# The scenario's policies (rule-lifted.org-policies.yaml) enforce compute.requireOsLogin and
# sql.restrictPublicIp. Run 1 applies stage 0 with the stand-in provider and the test inputs.
# Stage 0 reads its policies from config/gcp/org-setup/organization/org-policies/ with file(),
# not from an input, so run 2 applies the helper module set-policies/, which rewrites the copy's
# policy file with only compute.requireOsLogin enforced. Run 3 plans stage 0 again on run 1's state; the Go test reads
# its plan (tofu test -verbose prints it): sql.restrictPublicIp's policy destroyed, and nothing
# else added, changed or destroyed.

mock_provider "google" {}

# The test inputs (design.md, Decision 1), with the alert address.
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

run "apply_with_the_test_inputs" {
  command = apply

  # Stand-in values (openspec/changes/archive/2026-12-12-stage-0-grants-by-reference/design.md,
  # Decision 2): under mock_provider a computed attribute gets a random value, so the attributes
  # a grant may take its member or object from are given the values the provider returns for
  # the test inputs. Here and in run 3, not the file: the helper module's run has none of these
  # resources.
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
}

run "take_out_sql_restrict_public_ip" {
  command = apply

  module {
    source = "./tests/set-policies"
  }

  variables {
    enforce = ["compute.requireOsLogin"]
  }
}

run "plan_with_the_rule_taken_out" {
  command = plan
  plan_options {
    refresh = false
  }

  # Stand-in values (openspec/changes/archive/2026-12-12-stage-0-grants-by-reference/design.md,
  # Decision 2): under mock_provider a computed attribute gets a random value, so the attributes
  # a grant may take its member or object from are given the values the provider returns for
  # the test inputs. Here and in run 3, not the file: the helper module's run has none of these
  # resources.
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
}
