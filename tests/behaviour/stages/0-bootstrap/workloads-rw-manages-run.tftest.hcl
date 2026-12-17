# Scenario: The workloads read-write identity manages Cloud Run
# (openspec/changes/archive/2026-12-14-cloud-run-create-unconditioned/specs/stage-access/spec.md: two roles, the create unconditioned; the repository's config/gcp/org-setup/.
# The Go test checks that no planned grant, whatever its address, gives it a roles/run.* role.)

mock_provider "google" {}

# The test inputs (openspec/specs/stage-code/spec.md).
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
  target = google_project_iam_custom_role.run_deployer
  values = { name = "projects/t49-seedaa/roles/tacklerRunDeployer" }
}

override_resource {
  target = google_project_iam_custom_role.run_lister
  values = { name = "projects/t49-seedaa/roles/tacklerRunLister" }
}

run "the_workloads_read_write_identity_manages_cloud_run" {
  command = plan

  assert {
    condition     = google_project_iam_custom_role.run_deployer.project == "t49-seedaa" && google_project_iam_custom_role.run_deployer.role_id == "tacklerRunDeployer"
    error_message = "the custom role tacklerRunDeployer is not planned in the seed project t49-seedaa"
  }
  assert {
    condition = toset(google_project_iam_custom_role.run_deployer.permissions) == toset([
      "run.services.get", "run.services.update", "run.services.delete",
      "run.services.getIamPolicy",
      "run.revisions.get", "run.revisions.list", "run.configurations.get", "run.configurations.list",
      "run.routes.get", "run.routes.list",
    ])
    error_message = "tacklerRunDeployer does not hold exactly what acting on the sign-in service needs"
  }
  assert {
    condition     = google_project_iam_custom_role.run_lister.project == "t49-seedaa" && google_project_iam_custom_role.run_lister.role_id == "tacklerRunLister"
    error_message = "the custom role tacklerRunLister is not planned in the seed project t49-seedaa"
  }
  assert {
    condition = toset(google_project_iam_custom_role.run_lister.permissions) == toset([
      "run.services.list", "run.services.create", "run.services.setIamPolicy",
      "run.operations.get", "run.operations.list", "run.locations.list",
    ])
    error_message = "tacklerRunLister does not hold exactly run.services.list, run.services.create, run.services.setIamPolicy, run.operations.get, run.operations.list and run.locations.list"
  }
  assert {
    condition     = trimprefix(google_project_iam_member.run_lister.project, "projects/") == "t49-seedaa" && google_project_iam_member.run_lister.role == "projects/t49-seedaa/roles/tacklerRunLister" && google_project_iam_member.run_lister.member == "serviceAccount:tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com"
    error_message = "tackler-workloads-rw does not hold tacklerRunLister on the seed project t49-seedaa"
  }
  assert {
    condition     = trimprefix(google_project_iam_member.run_deployer.project, "projects/") == "t49-seedaa" && google_project_iam_member.run_deployer.role == "projects/t49-seedaa/roles/tacklerRunDeployer" && google_project_iam_member.run_deployer.member == "serviceAccount:tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com"
    error_message = "tackler-workloads-rw does not hold tacklerRunDeployer on the seed project t49-seedaa"
  }
}
