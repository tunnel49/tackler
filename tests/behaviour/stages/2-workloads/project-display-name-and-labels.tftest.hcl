# Scenario: Display name and labels of a planned project
# (openspec/specs/unit-projects/spec.md.)
# Runs with the test projects (test-projects.project-factory/).

mock_provider "github" {
  alias = "labels"
}

mock_provider "github" {
  alias = "repos"
}

mock_provider "google" {}

# The test inputs: owner tunnel49, the placeholder token none for every module, state bucket
# example-state, billing account 0A0A0A-1B1B1B-2C2C2C, seed project t49-seedaa (number
# 123456789012) and the image digest sha256: followed by 64 a.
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

run "display_name_and_labels_of_a_planned_project" {
  command = plan

  assert {
    condition     = module.unit["weave"].projects["example"].name == "t49-weave-example"
    error_message = "weave's project example is not displayed as t49-weave-example"
  }
  assert {
    condition = module.unit["weave"].projects["example"].labels == tomap({
      "managed-by"     = "tackler"
      "tackler-stage"  = "2-workloads"
      "tackler-unit"   = "weave"
      "tackler-role"   = "example"
      "integrity-tier" = "product"
      "data-class"     = "internal"
    })
    error_message = "t49-weave-example does not carry exactly managed-by=tackler, tackler-stage=2-workloads, tackler-unit=weave, tackler-role=example, integrity-tier=product and data-class=internal"
  }
  assert {
    condition     = alltrue(flatten([for u in module.unit : [for p in values(u.projects) : !contains(keys(coalesce(p.labels, {})), "tackler-root")]]))
    error_message = "a planned project carries tackler-root"
  }
}
