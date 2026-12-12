# Scenario: Approved Apply runs act as the read-write identities and find the keys
# (openspec/changes/stage-0-declares-its-bootstrap/specs/bootstrap-targets/spec.md.)
# Planned and applied with stand-in providers, limited to
# tofu/0-bootstrap/bootstrap.targets.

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

run "approved_apply_runs_act_as_read_write_identities_and_find_the_keys" {
  command = apply

  # The bootstrap set: the harness writes `target = [ … ]` here from the copied stage's
  # tofu/0-bootstrap/bootstrap.targets (this change's design.md, Decision 5). Left as it is,
  # the run targets a resource no stage has and plans nothing, so it can't pass untargeted.
  plan_options {
    target = [terraform_data.BOOTSTRAP_TARGETS]
  }

  assert {
    condition     = try(google_service_account_iam_member.impersonate["bootstrap-rw"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply" && google_service_account_iam_member.impersonate["bootstrap-rw"].role == "roles/iam.serviceAccountTokenCreator" && google_service_account_iam_member.impersonate["bootstrap-rw"].service_account_id == "projects/t49-seedaa/serviceAccounts/tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "the bootstrap set does not let approved runs of the apply environment act as tackler-bootstrap-rw (google_service_account_iam_member.impersonate[\"bootstrap-rw\"])"
  }
  assert {
    condition     = try(google_service_account_iam_member.impersonate["resman-rw"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply" && google_service_account_iam_member.impersonate["resman-rw"].role == "roles/iam.serviceAccountTokenCreator" && google_service_account_iam_member.impersonate["resman-rw"].service_account_id == "projects/t49-seedaa/serviceAccounts/tackler-resman-rw@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "the bootstrap set does not let approved runs of the apply environment act as tackler-resman-rw (google_service_account_iam_member.impersonate[\"resman-rw\"])"
  }
  assert {
    condition     = try(google_service_account_iam_member.impersonate["workloads-rw"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply" && google_service_account_iam_member.impersonate["workloads-rw"].role == "roles/iam.serviceAccountTokenCreator" && google_service_account_iam_member.impersonate["workloads-rw"].service_account_id == "projects/t49-seedaa/serviceAccounts/tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "the bootstrap set does not let approved runs of the apply environment act as tackler-workloads-rw (google_service_account_iam_member.impersonate[\"workloads-rw\"])"
  }
  assert {
    condition     = try(google_kms_key_ring_iam_member.find_keys["apply"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply" && google_kms_key_ring_iam_member.find_keys["apply"].role == "roles/cloudkms.viewer" && google_kms_key_ring_iam_member.find_keys["apply"].key_ring_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa", false)
    error_message = "the bootstrap set does not let approved runs of the apply environment list the key ring (google_kms_key_ring_iam_member.find_keys[\"apply\"])"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.state["bootstrap-rw"].member == "serviceAccount:tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com" && google_kms_crypto_key_iam_member.state["bootstrap-rw"].role == "roles/cloudkms.cryptoKeyEncrypterDecrypter" && google_kms_crypto_key_iam_member.state["bootstrap-rw"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st0aaa", false)
    error_message = "the bootstrap set does not let tackler-bootstrap-rw encrypt and decrypt with 0-bootstrap's state key t49-st0aaa (google_kms_crypto_key_iam_member.state[\"bootstrap-rw\"])"
  }
  assert {
    condition     = try(google_storage_bucket_iam_member.state["bootstrap-rw"].member == "serviceAccount:tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com" && trimprefix(google_storage_bucket_iam_member.state["bootstrap-rw"].bucket, "b/") == "t49-tackler-state-aaaaaa" && google_storage_bucket_iam_member.state["bootstrap-rw"].role == "roles/storage.objectUser" && strcontains(google_storage_bucket_iam_member.state["bootstrap-rw"].condition[0].expression, "projects/_/buckets/t49-tackler-state-aaaaaa/objects/0-bootstrap/"), false)
    error_message = "the bootstrap set does not let tackler-bootstrap-rw read, write and delete the objects under 0-bootstrap/ in the state bucket (google_storage_bucket_iam_member.state[\"bootstrap-rw\"]: roles/storage.objectUser, condition on projects/_/buckets/t49-tackler-state-aaaaaa/objects/0-bootstrap/)"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.state["resman-rw"].member == "serviceAccount:tackler-resman-rw@t49-seedaa.iam.gserviceaccount.com" && google_kms_crypto_key_iam_member.state["resman-rw"].role == "roles/cloudkms.cryptoKeyEncrypterDecrypter" && google_kms_crypto_key_iam_member.state["resman-rw"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st1aaa", false)
    error_message = "the bootstrap set does not let tackler-resman-rw encrypt and decrypt with 1-resman's state key t49-st1aaa (google_kms_crypto_key_iam_member.state[\"resman-rw\"])"
  }
  assert {
    condition     = try(google_storage_bucket_iam_member.state["resman-rw"].member == "serviceAccount:tackler-resman-rw@t49-seedaa.iam.gserviceaccount.com" && trimprefix(google_storage_bucket_iam_member.state["resman-rw"].bucket, "b/") == "t49-tackler-state-aaaaaa" && google_storage_bucket_iam_member.state["resman-rw"].role == "roles/storage.objectUser" && strcontains(google_storage_bucket_iam_member.state["resman-rw"].condition[0].expression, "projects/_/buckets/t49-tackler-state-aaaaaa/objects/1-resman/"), false)
    error_message = "the bootstrap set does not let tackler-resman-rw read, write and delete the objects under 1-resman/ in the state bucket (google_storage_bucket_iam_member.state[\"resman-rw\"]: roles/storage.objectUser, condition on projects/_/buckets/t49-tackler-state-aaaaaa/objects/1-resman/)"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.state["workloads-rw"].member == "serviceAccount:tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com" && google_kms_crypto_key_iam_member.state["workloads-rw"].role == "roles/cloudkms.cryptoKeyEncrypterDecrypter" && google_kms_crypto_key_iam_member.state["workloads-rw"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st2aaa", false)
    error_message = "the bootstrap set does not let tackler-workloads-rw encrypt and decrypt with 2-workloads's state key t49-st2aaa (google_kms_crypto_key_iam_member.state[\"workloads-rw\"])"
  }
  assert {
    condition     = try(google_storage_bucket_iam_member.state["workloads-rw"].member == "serviceAccount:tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com" && trimprefix(google_storage_bucket_iam_member.state["workloads-rw"].bucket, "b/") == "t49-tackler-state-aaaaaa" && google_storage_bucket_iam_member.state["workloads-rw"].role == "roles/storage.objectUser" && strcontains(google_storage_bucket_iam_member.state["workloads-rw"].condition[0].expression, "projects/_/buckets/t49-tackler-state-aaaaaa/objects/2-workloads/"), false)
    error_message = "the bootstrap set does not let tackler-workloads-rw read, write and delete the objects under 2-workloads/ in the state bucket (google_storage_bucket_iam_member.state[\"workloads-rw\"]: roles/storage.objectUser, condition on projects/_/buckets/t49-tackler-state-aaaaaa/objects/2-workloads/)"
  }
}
