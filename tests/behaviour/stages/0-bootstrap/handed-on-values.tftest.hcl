# Scenario: Stage 1 writes the handed-on values and stage 2 reads them
# (specs/stage-access/spec.md in openspec/changes/stage-0-access/.)

mock_provider "google" {}

# The test inputs (design.md, Decision 1).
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
  units_folder        = "300000000003"
}

run "resman_writes_and_workloads_reads_the_handed_on_values" {
  command = plan

  assert {
    condition     = try(google_storage_bucket_iam_member.state["resman-rw"].member == "serviceAccount:tackler-resman-rw@t49-seedaa.iam.gserviceaccount.com" && google_storage_bucket_iam_member.state["resman-rw"].role == "roles/storage.objectUser" && strcontains(google_storage_bucket_iam_member.state["resman-rw"].condition[0].expression, "projects/_/buckets/t49-tackler-state-aaaaaa/objects/outputs/"), false)
    error_message = "tackler-resman-rw may not write the objects under outputs/ (google_storage_bucket_iam_member.state[\"resman-rw\"]: roles/storage.objectUser, condition naming projects/_/buckets/t49-tackler-state-aaaaaa/objects/outputs/)"
  }
  assert {
    condition     = try(google_storage_bucket_iam_member.outputs["workloads-rw"].member == "serviceAccount:tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com" && trimprefix(google_storage_bucket_iam_member.outputs["workloads-rw"].bucket, "b/") == "t49-tackler-state-aaaaaa" && google_storage_bucket_iam_member.outputs["workloads-rw"].role == "roles/storage.objectViewer" && strcontains(google_storage_bucket_iam_member.outputs["workloads-rw"].condition[0].expression, "projects/_/buckets/t49-tackler-state-aaaaaa/objects/outputs/"), false)
    error_message = "tackler-workloads-rw may not read the objects under outputs/ (google_storage_bucket_iam_member.outputs[\"workloads-rw\"]: roles/storage.objectViewer, condition on projects/_/buckets/t49-tackler-state-aaaaaa/objects/outputs/)"
  }
}
