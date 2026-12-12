# Scenario: Display name and labels of a planned project
# (openspec/specs/unit-projects/spec.md.)
# Runs with the test projects (test-projects.units.yaml).

mock_provider "github" {
  alias = "labels"
}

# The stand-in Gandi provider, under the configuration the dns module gets.
mock_provider "gandi" {
  alias = "dns"
}

mock_provider "google" {}

# The test inputs: owner tunnel49, the placeholder token none for every module and for Gandi,
# state bucket example-state and billing account 0A0A0A-1B1B1B-2C2C2C.
variables {
  owner           = "tunnel49"
  token_labels    = "none"
  token_gandi     = "none"
  state_bucket    = "example-state"
  billing_account = "0A0A0A-1B1B1B-2C2C2C"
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
