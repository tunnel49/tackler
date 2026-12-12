# Scenario: Created objects carry stage 0's labels
# (openspec/changes/stage-0-declares-its-bootstrap/specs/bootstrap-targets/spec.md.)
# Planned and applied with stand-in providers, limited to
# tofu/0-bootstrap/bootstrap.targets. managed-by and tackler-stage come from the provider's
# default_labels, which mock_provider doesn't apply: here no created object may set them to
# anything else; TestObjectsAreMarkedAsStage0sByTheProvider reads them from the provider block.

mock_provider "google" {}

# The test inputs (design.md, Decision 1), with no units folder (this change's design.md,
# Decision 4).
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
  target = google_service_account.tackler["workloads-ro"]
  values = {
    email = "tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.tackler["workloads-rw"]
  values = {
    email = "tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com"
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

run "created_objects_carry_stage_0s_labels" {
  command = apply

  # The bootstrap set: the harness writes `target = [ … ]` here from the copied stage's
  # tofu/0-bootstrap/bootstrap.targets (this change's design.md, Decision 5). Left as it is,
  # the run targets a resource no stage has and plans nothing, so it can't pass untargeted.
  plan_options {
    target = [terraform_data.BOOTSTRAP_TARGETS]
  }

  assert {
    condition     = try(alltrue([for x in concat(values(google_kms_crypto_key.state), values(google_kms_crypto_key.app), [google_storage_bucket.state]) : try(x.labels["managed-by"], "tackler") == "tackler" && try(x.labels["tackler-stage"], "0-bootstrap") == "0-bootstrap" && !contains(try(keys(x.labels), []), "tackler-root")]), false)
    error_message = "an object the bootstrap set creates sets managed-by or tackler-stage to something other than tackler and 0-bootstrap, or carries tackler-root"
  }
  assert {
    condition     = try(lookup(google_storage_bucket.state.labels, "tackler-role", "") == "state", false)
    error_message = "the state bucket the bootstrap set creates does not carry tackler-role=state"
  }
  assert {
    condition     = try(tomap({ for k in google_kms_crypto_key.state : k.name => lookup(k.labels, "tackler-role", "") }) == tomap({ "t49-st0aaa" = "state-0-bootstrap", "t49-st1aaa" = "state-1-resman", "t49-st2aaa" = "state-2-workloads" }), false)
    error_message = "a state key the bootstrap set creates does not carry its tackler-role label"
  }
  assert {
    condition     = try(tomap({ for k in google_kms_crypto_key.app : k.name => lookup(k.labels, "tackler-role", "") }) == tomap({ "t49-apprdo" = "app-readonly", "t49-apprep" = "app-repos", "t49-applab" = "app-labels", "t49-applan" = "app-planning" }), false)
    error_message = "an App key the bootstrap set creates does not carry its tackler-role label"
  }
}
