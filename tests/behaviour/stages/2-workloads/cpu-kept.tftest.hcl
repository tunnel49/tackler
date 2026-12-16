# Scenario: CPU is kept between requests
# (openspec/changes/archive/2026-12-15-signin-cpu-kept-with-limits/specs/signin-service/spec.md: the limits are
# what makes the provider send the resources; it never sends cpu_idle false, run 49432524672.)

mock_provider "github" {
  alias = "labels"
}

mock_provider "github" {
  alias = "repos"
}

mock_provider "google" {}

# The stage 2 test inputs (openspec/changes/signin-deploy/specs/signin-service/spec.md): owner
# tunnel49, the placeholder token none for every module, state bucket example-state, billing
# account 0A0A0A-1B1B1B-2C2C2C, seed project t49-seedaa (number 123456789012) and the image
# digest sha256: followed by 64 a.
variables {
  owner               = "tunnel49"
  token_labels        = "none"
  token_repos         = "none"
  state_bucket        = "example-state"
  billing_account     = "0A0A0A-1B1B1B-2C2C2C"
  seed_project        = "t49-seedaa"
  seed_project_number = "123456789012"
  kms_key_ring        = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"
  signin_image        = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
}

# The stand-in outputs/1-resman.json, handing on the unit folders 222222222222 (weave) and
# 333333333333 (lab).
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
}

run "cpu_is_kept_between_requests" {
  command = plan

  assert {
    condition     = try(google_cloud_run_v2_service.tackler.template[0].containers[0].resources[0].cpu_idle == false, false)
    error_message = "the service's container does not keep its CPU between requests (template.containers.resources.cpu_idle is not false)"
  }
  assert {
    condition     = try(google_cloud_run_v2_service.tackler.template[0].containers[0].resources[0].limits == tomap({ cpu = "1000m", memory = "512Mi" }), false)
    error_message = "the service's container sets no limits of cpu 1000m and memory 512Mi, so the provider sends no resources and Cloud Run idles the CPU (it never sends cpu_idle false)"
  }
  assert {
    condition     = try(google_cloud_run_v2_service.tackler.template[0].scaling[0].min_instance_count, 0) == 0 || try(google_cloud_run_v2_service.tackler.template[0].scaling[0].min_instance_count == null, false)
    error_message = "the service's revision template's minimum instance count is neither 0 nor unset"
  }
}
