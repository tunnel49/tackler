# Scenario: iac-github-rw holds its configured roles
# (openspec/specs/stage-access/spec.md.)
# Runs with iac-stage-roles.org-setup/: iac-pf-rw one role on the units folder and one on
# the billing account, iac-github-rw one on the seed project.

mock_provider "google" {}

# The test inputs (design.md, Decision 1), with no units folder
# (openspec/changes/archive/2026-12-12-stage-0-declares-its-bootstrap/design.md, Decision 4).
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
}

# Stand-in values (openspec/changes/archive/2026-12-12-stage-0-grants-by-reference/design.md, Decision 2): under
# mock_provider a computed attribute gets a random value, so the attributes a grant may take its
# member or object from are given the values the provider returns for the test inputs.
# FAST's IaC accounts, each its own stand-in (this file checks their grants).
override_resource {
  target = google_service_account.iac["iac-org-ro"]
  values = {
    email = "iac-org-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac-org-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.iac["iac-org-rw"]
  values = {
    email = "iac-org-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac-org-rw@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.iac["iac-pf-ro"]
  values = {
    email = "iac-pf-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac-pf-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.iac["iac-pf-rw"]
  values = {
    email = "iac-pf-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac-pf-rw@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.iac["iac-github-ro"]
  values = {
    email = "iac-github-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac-github-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.iac["iac-weave-ro"]
  values = {
    email = "iac-weave-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac-weave-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.iac["iac-github-rw"]
  values = {
    email = "iac-github-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac-github-rw@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.iac["iac-weave-rw"]
  values = {
    email = "iac-weave-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac-weave-rw@t49-seedaa.iam.gserviceaccount.com"
  }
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

# The units folder stage 0 makes (openspec/changes/archive/2026-12-12-stage-0-declares-its-bootstrap/design.md,
# Decision 5): the old test input's ID, so a grant on it is planned on folders/300000000003.
override_resource {
  target = google_folder.units
  values = { name = "folders/300000000003" }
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

run "iac_github_rw_holds_its_configured_roles" {
  command = plan

  assert {
    condition = toset(concat(
      [for g in google_project_iam_member.stage : { on = trimprefix(g.project, "projects/"), role = g.role } if g.member == "serviceAccount:iac-github-rw@t49-seedaa.iam.gserviceaccount.com"],
      [for g in google_organization_iam_member.stage : { on = trimprefix(g.org_id, "organizations/"), role = g.role } if g.member == "serviceAccount:iac-github-rw@t49-seedaa.iam.gserviceaccount.com"],
      [for g in google_folder_iam_member.stage : { on = g.folder, role = g.role } if g.member == "serviceAccount:iac-github-rw@t49-seedaa.iam.gserviceaccount.com"],
      [for g in google_billing_account_iam_member.stage : { on = trimprefix(g.billing_account_id, "billingAccounts/"), role = g.role } if g.member == "serviceAccount:iac-github-rw@t49-seedaa.iam.gserviceaccount.com"],
      )) == toset([
      { on = "t49-seedaa", role = "roles/secretmanager.admin" },
    ])
    error_message = "iac-github-rw does not hold exactly its configured role on the seed project t49-seedaa"
  }
  assert {
    condition = toset([for g in [google_project_iam_member.iac_github_run_deployer, google_project_iam_member.iac_github_run_lister] : "${trimprefix(g.project, "projects/")} ${g.role}" if g.member == "serviceAccount:iac-github-rw@t49-seedaa.iam.gserviceaccount.com"]) == toset([
      "t49-seedaa projects/t49-seedaa/roles/tacklerRunDeployer",
      "t49-seedaa projects/t49-seedaa/roles/tacklerRunLister",
    ])
    error_message = "iac-github-rw's roles beyond its configured one are not tacklerRunDeployer and tacklerRunLister on the seed project t49-seedaa"
  }
}
