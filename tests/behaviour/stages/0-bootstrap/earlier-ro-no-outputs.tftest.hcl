# Scenario: Earlier read-only identities don't read the handed-on values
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

run "earlier_read_only_identities_do_not_read_outputs" {
  command = plan

  assert {
    condition     = alltrue([for x in concat(
      [for k, g in google_storage_bucket_iam_member.state : { address = "bucket_state[${k}]", member = g.member, role = g.role, on = trimprefix(g.bucket, "b/"), cond = try(g.condition[0].expression, "") }],
      [for k, g in google_storage_bucket_iam_member.outputs : { address = "bucket_outputs[${k}]", member = g.member, role = g.role, on = trimprefix(g.bucket, "b/"), cond = try(g.condition[0].expression, "") }],
    ) : x.cond != "" && !strcontains(x.cond, "/objects/outputs/") if x.member == "serviceAccount:tackler-bootstrap-ro@t49-seedaa.iam.gserviceaccount.com"])
    error_message = "tackler-bootstrap-ro may read the objects under outputs/ (a grant of the state bucket to it has no condition or names outputs/)"
  }
  assert {
    condition     = alltrue([for x in concat(
      [for k, g in google_storage_bucket_iam_member.state : { address = "bucket_state[${k}]", member = g.member, role = g.role, on = trimprefix(g.bucket, "b/"), cond = try(g.condition[0].expression, "") }],
      [for k, g in google_storage_bucket_iam_member.outputs : { address = "bucket_outputs[${k}]", member = g.member, role = g.role, on = trimprefix(g.bucket, "b/"), cond = try(g.condition[0].expression, "") }],
    ) : x.cond != "" && !strcontains(x.cond, "/objects/outputs/") if x.member == "serviceAccount:tackler-resman-ro@t49-seedaa.iam.gserviceaccount.com"])
    error_message = "tackler-resman-ro may read the objects under outputs/ (a grant of the state bucket to it has no condition or names outputs/)"
  }
}
