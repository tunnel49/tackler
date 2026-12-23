# Scenario: A unit taken out of the configuration
# (openspec/specs/unit-folders/spec.md.)
# Run 1 applies stage 0 with units weave and lab (weave-and-lab.project-factory/). Stage 0 reads
# its units from config/gcp/project-factory/ with fileset(), not from an input, so run 2 applies
# the helper module take-lab-out/ (built-in terraform_data only), which writes the copy's
# config/gcp/project-factory/ with unit weave only. Run 3 plans stage 0 again on run 1's state:
# lab's folder would be destroyed, which the plan must refuse. The Go test checks that run 3
# fails naming lab.


# Stand-in values by type, not by address: a file-level override would also reach the helper
# module's run, which has none of stage 0's resources. The provider checks the form of a grant's
# service account, member and role, so these are of the provider's forms.
mock_provider "google" {
  mock_resource "google_service_account" {
    defaults = {
      email = "sa@t49-seedaa.iam.gserviceaccount.com"
      name  = "projects/t49-seedaa/serviceAccounts/sa@t49-seedaa.iam.gserviceaccount.com"
    }
  }
  mock_resource "google_kms_crypto_key" {
    defaults = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-keyaaa" }
  }
  mock_resource "google_kms_key_ring" {
    defaults = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa" }
  }
  mock_resource "google_project_iam_custom_role" {
    defaults = { name = "projects/t49-seedaa/roles/tacklerRole" }
  }
  mock_resource "google_logging_organization_sink" {
    defaults = { writer_identity = "serviceAccount:service-org-100000000001@gcp-sa-logging.iam.gserviceaccount.com" }
  }
}

# The test inputs (design.md, Decision 1).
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

run "apply_with_weave_and_lab" {
  command = apply

  assert {
    condition     = toset(keys(google_folder.unit)) == toset(["weave", "lab"])
    error_message = "run 1 did not apply unit folders weave and lab"
  }
}

run "take_lab_out" {
  command = apply

  module {
    source = "./tests/take-lab-out"
  }

  variables {
    files = {
      "folders/weave/.config.yaml" = ""
    }
  }
}

run "plan_with_weave_only" {
  command = plan
}
