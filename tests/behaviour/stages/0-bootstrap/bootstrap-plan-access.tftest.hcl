# Scenario: Plan's identities and access are in the bootstrap set
# (openspec/changes/stage-0-declares-its-bootstrap/specs/bootstrap-targets/spec.md.)
# Planned and applied with stand-in providers, limited to
# tofu/0-bootstrap/bootstrap.targets: an assertion on an object outside the set can't be
# evaluated, so it fails.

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

run "plans_identities_and_access_are_in_the_bootstrap_set" {
  command = apply

  # The bootstrap set: the harness writes `target = [ … ]` here from the copied stage's
  # tofu/0-bootstrap/bootstrap.targets (this change's design.md, Decision 5). Left as it is,
  # the run targets a resource no stage has and plans nothing, so it can't pass untargeted.
  plan_options {
    target = [terraform_data.BOOTSTRAP_TARGETS]
  }

  assert {
    condition     = try(google_iam_workload_identity_pool.github.workload_identity_pool_id == "github" && trimprefix(google_iam_workload_identity_pool.github.project, "projects/") == "t49-seedaa", false)
    error_message = "the bootstrap set does not create the identity pool github in the seed project (google_iam_workload_identity_pool.github)"
  }
  assert {
    condition     = try(google_iam_workload_identity_pool_provider.tackler.workload_identity_pool_provider_id == "tackler" && google_iam_workload_identity_pool_provider.tackler.workload_identity_pool_id == "github", false)
    error_message = "the bootstrap set does not create the identity provider tackler in the pool github (google_iam_workload_identity_pool_provider.tackler)"
  }
  assert {
    condition     = try(google_storage_bucket.state.name == "t49-tackler-state-aaaaaa", false)
    error_message = "the bootstrap set does not create the state bucket t49-tackler-state-aaaaaa (google_storage_bucket.state)"
  }
  assert {
    condition     = try(google_kms_key_ring.tackler.name == "t49-ringaa" && google_kms_key_ring.tackler.location == "europe-north1" && google_kms_key_ring.tackler.project == "t49-seedaa", false)
    error_message = "the bootstrap set does not create the key ring t49-ringaa in europe-north1 in the seed project (google_kms_key_ring.tackler)"
  }
  assert {
    condition     = try(google_service_account_iam_member.impersonate["bootstrap-ro"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/example/tackler:plan" && google_service_account_iam_member.impersonate["bootstrap-ro"].role == "roles/iam.serviceAccountTokenCreator" && google_service_account_iam_member.impersonate["bootstrap-ro"].service_account_id == "projects/t49-seedaa/serviceAccounts/tackler-bootstrap-ro@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "the bootstrap set does not let the plan environment act as tackler-bootstrap-ro (google_service_account_iam_member.impersonate[\"bootstrap-ro\"])"
  }
  assert {
    condition     = try(google_service_account_iam_member.impersonate["resman-ro"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/example/tackler:plan" && google_service_account_iam_member.impersonate["resman-ro"].role == "roles/iam.serviceAccountTokenCreator" && google_service_account_iam_member.impersonate["resman-ro"].service_account_id == "projects/t49-seedaa/serviceAccounts/tackler-resman-ro@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "the bootstrap set does not let the plan environment act as tackler-resman-ro (google_service_account_iam_member.impersonate[\"resman-ro\"])"
  }
  assert {
    condition     = try(google_service_account_iam_member.impersonate["workloads-ro"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/example/tackler:plan" && google_service_account_iam_member.impersonate["workloads-ro"].role == "roles/iam.serviceAccountTokenCreator" && google_service_account_iam_member.impersonate["workloads-ro"].service_account_id == "projects/t49-seedaa/serviceAccounts/tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "the bootstrap set does not let the plan environment act as tackler-workloads-ro (google_service_account_iam_member.impersonate[\"workloads-ro\"])"
  }
  assert {
    condition     = try(google_kms_key_ring_iam_member.list_keys.member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/example/tackler:plan" && google_kms_key_ring_iam_member.list_keys.key_ring_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa" && google_kms_key_ring_iam_member.list_keys.role == "projects/t49-seedaa/roles/tacklerKeyLister", false)
    error_message = "the bootstrap set does not give the plan environment tacklerKeyLister on the key ring (google_kms_key_ring_iam_member.list_keys)"
  }
  assert {
    condition     = try(google_project_iam_custom_role.key_lister.role_id == "tacklerKeyLister" && google_project_iam_custom_role.key_lister.project == "t49-seedaa", false)
    error_message = "the bootstrap set does not create the custom role tacklerKeyLister in the seed project (google_project_iam_custom_role.key_lister)"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.state["bootstrap-ro"].member == "serviceAccount:tackler-bootstrap-ro@t49-seedaa.iam.gserviceaccount.com" && google_kms_crypto_key_iam_member.state["bootstrap-ro"].role == "roles/cloudkms.cryptoKeyEncrypterDecrypter" && google_kms_crypto_key_iam_member.state["bootstrap-ro"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st0aaa", false)
    error_message = "the bootstrap set does not let tackler-bootstrap-ro encrypt and decrypt with 0-bootstrap's state key t49-st0aaa (google_kms_crypto_key_iam_member.state[\"bootstrap-ro\"])"
  }
  assert {
    condition     = try(google_storage_bucket_iam_member.state["bootstrap-ro"].member == "serviceAccount:tackler-bootstrap-ro@t49-seedaa.iam.gserviceaccount.com" && trimprefix(google_storage_bucket_iam_member.state["bootstrap-ro"].bucket, "b/") == "t49-tackler-state-aaaaaa" && google_storage_bucket_iam_member.state["bootstrap-ro"].role == "roles/storage.objectViewer" && strcontains(google_storage_bucket_iam_member.state["bootstrap-ro"].condition[0].expression, "projects/_/buckets/t49-tackler-state-aaaaaa/objects/0-bootstrap/"), false)
    error_message = "the bootstrap set does not let tackler-bootstrap-ro read the objects under 0-bootstrap/ in the state bucket (google_storage_bucket_iam_member.state[\"bootstrap-ro\"]: roles/storage.objectViewer, condition on projects/_/buckets/t49-tackler-state-aaaaaa/objects/0-bootstrap/)"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.state["resman-ro"].member == "serviceAccount:tackler-resman-ro@t49-seedaa.iam.gserviceaccount.com" && google_kms_crypto_key_iam_member.state["resman-ro"].role == "roles/cloudkms.cryptoKeyEncrypterDecrypter" && google_kms_crypto_key_iam_member.state["resman-ro"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st1aaa", false)
    error_message = "the bootstrap set does not let tackler-resman-ro encrypt and decrypt with 1-resman's state key t49-st1aaa (google_kms_crypto_key_iam_member.state[\"resman-ro\"])"
  }
  assert {
    condition     = try(google_storage_bucket_iam_member.state["resman-ro"].member == "serviceAccount:tackler-resman-ro@t49-seedaa.iam.gserviceaccount.com" && trimprefix(google_storage_bucket_iam_member.state["resman-ro"].bucket, "b/") == "t49-tackler-state-aaaaaa" && google_storage_bucket_iam_member.state["resman-ro"].role == "roles/storage.objectViewer" && strcontains(google_storage_bucket_iam_member.state["resman-ro"].condition[0].expression, "projects/_/buckets/t49-tackler-state-aaaaaa/objects/1-resman/"), false)
    error_message = "the bootstrap set does not let tackler-resman-ro read the objects under 1-resman/ in the state bucket (google_storage_bucket_iam_member.state[\"resman-ro\"]: roles/storage.objectViewer, condition on projects/_/buckets/t49-tackler-state-aaaaaa/objects/1-resman/)"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.state["workloads-ro"].member == "serviceAccount:tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com" && google_kms_crypto_key_iam_member.state["workloads-ro"].role == "roles/cloudkms.cryptoKeyEncrypterDecrypter" && google_kms_crypto_key_iam_member.state["workloads-ro"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st2aaa", false)
    error_message = "the bootstrap set does not let tackler-workloads-ro encrypt and decrypt with 2-workloads's state key t49-st2aaa (google_kms_crypto_key_iam_member.state[\"workloads-ro\"])"
  }
  assert {
    condition     = try(google_storage_bucket_iam_member.state["workloads-ro"].member == "serviceAccount:tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com" && trimprefix(google_storage_bucket_iam_member.state["workloads-ro"].bucket, "b/") == "t49-tackler-state-aaaaaa" && google_storage_bucket_iam_member.state["workloads-ro"].role == "roles/storage.objectViewer" && strcontains(google_storage_bucket_iam_member.state["workloads-ro"].condition[0].expression, "projects/_/buckets/t49-tackler-state-aaaaaa/objects/2-workloads/"), false)
    error_message = "the bootstrap set does not let tackler-workloads-ro read the objects under 2-workloads/ in the state bucket (google_storage_bucket_iam_member.state[\"workloads-ro\"]: roles/storage.objectViewer, condition on projects/_/buckets/t49-tackler-state-aaaaaa/objects/2-workloads/)"
  }
}
