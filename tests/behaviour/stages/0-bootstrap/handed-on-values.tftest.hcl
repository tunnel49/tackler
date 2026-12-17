# Scenario: Stage 1 writes the handed-on values and stage 2 reads them
# (openspec/specs/stage-access/spec.md.)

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

run "resman_writes_and_workloads_reads_the_handed_on_values" {
  command = plan

  # A grant's condition may hold other clauses (its own prefix, the bucket-level one), joined
  # with " || "; each clause that names outputs/ is read on its own.
  assert {
    condition     = anytrue([for x in concat(
      [for k, g in google_storage_bucket_iam_member.state : { address = "bucket_state[${k}]", member = g.member, role = g.role, on = trimprefix(g.bucket, "b/"), cond = try(g.condition[0].expression, "") }],
      [for k, g in google_storage_bucket_iam_member.outputs : { address = "bucket_outputs[${k}]", member = g.member, role = g.role, on = trimprefix(g.bucket, "b/"), cond = try(g.condition[0].expression, "") }],
      [for k, g in google_storage_bucket_iam_member.handed_on : { address = "bucket_handed_on[${k}]", member = g.member, role = g.role, on = trimprefix(g.bucket, "b/"), cond = try(g.condition[0].expression, "") }],
    ) : x.on == "t49-tackler-state-aaaaaa" && x.role == "roles/storage.objectUser" && contains(split(" || ", x.cond), "resource.name == \"projects/_/buckets/t49-tackler-state-aaaaaa/objects/outputs/1-resman.json\"") if x.member == "serviceAccount:tackler-resman-rw@t49-seedaa.iam.gserviceaccount.com"])
    error_message = "tackler-resman-rw may not create and overwrite outputs/1-resman.json (no grant of the state bucket to it with roles/storage.objectUser and the condition clause resource.name == \"projects/_/buckets/t49-tackler-state-aaaaaa/objects/outputs/1-resman.json\")"
  }
  assert {
    condition     = alltrue([for x in concat(
      [for k, g in google_storage_bucket_iam_member.state : { address = "bucket_state[${k}]", member = g.member, role = g.role, on = trimprefix(g.bucket, "b/"), cond = try(g.condition[0].expression, "") }],
      [for k, g in google_storage_bucket_iam_member.outputs : { address = "bucket_outputs[${k}]", member = g.member, role = g.role, on = trimprefix(g.bucket, "b/"), cond = try(g.condition[0].expression, "") }],
      [for k, g in google_storage_bucket_iam_member.handed_on : { address = "bucket_handed_on[${k}]", member = g.member, role = g.role, on = trimprefix(g.bucket, "b/"), cond = try(g.condition[0].expression, "") }],
    ) : x.cond != "" && alltrue([for c in split(" || ", x.cond) : !strcontains(c, "/objects/outputs/") || c == "resource.name == \"projects/_/buckets/t49-tackler-state-aaaaaa/objects/outputs/1-resman.json\""]) if x.member == "serviceAccount:tackler-resman-rw@t49-seedaa.iam.gserviceaccount.com" && x.role != "roles/storage.objectViewer"])
    error_message = "a grant of the state bucket to tackler-resman-rw lets it create, overwrite or delete under outputs/ beyond outputs/1-resman.json (it has no condition, or a clause of its condition names outputs/ and is not resource.name == \"projects/_/buckets/t49-tackler-state-aaaaaa/objects/outputs/1-resman.json\")"
  }
  assert {
    condition     = try(google_storage_bucket_iam_member.outputs["workloads-rw"].member == "serviceAccount:tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com" && trimprefix(google_storage_bucket_iam_member.outputs["workloads-rw"].bucket, "b/") == "t49-tackler-state-aaaaaa" && google_storage_bucket_iam_member.outputs["workloads-rw"].role == "roles/storage.objectViewer" && strcontains(google_storage_bucket_iam_member.outputs["workloads-rw"].condition[0].expression, "projects/_/buckets/t49-tackler-state-aaaaaa/objects/outputs/"), false)
    error_message = "tackler-workloads-rw may not read the objects under outputs/ (google_storage_bucket_iam_member.outputs[\"workloads-rw\"]: roles/storage.objectViewer, condition on projects/_/buckets/t49-tackler-state-aaaaaa/objects/outputs/)"
  }
  assert {
    condition     = try(google_storage_bucket_iam_member.outputs["project-factory-rw"].member == "serviceAccount:tackler-project-factory-rw@t49-seedaa.iam.gserviceaccount.com" && trimprefix(google_storage_bucket_iam_member.outputs["project-factory-rw"].bucket, "b/") == "t49-tackler-state-aaaaaa" && google_storage_bucket_iam_member.outputs["project-factory-rw"].role == "roles/storage.objectViewer" && strcontains(google_storage_bucket_iam_member.outputs["project-factory-rw"].condition[0].expression, "projects/_/buckets/t49-tackler-state-aaaaaa/objects/outputs/"), false)
    error_message = "tackler-project-factory-rw may not read the objects under outputs/ (google_storage_bucket_iam_member.outputs[\"project-factory-rw\"]: roles/storage.objectViewer, condition on projects/_/buckets/t49-tackler-state-aaaaaa/objects/outputs/)"
  }
}
