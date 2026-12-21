# Scenario: A listed key is planned in its key ring
# (openspec/specs/unit-projects/spec.md.)
# Runs with the test projects plus a key (keys.project-factory/): weave's example lists key ring
# vault at europe-north1 with key files. Applied with stand-in providers, then planned again,
# so the random names are known.

mock_provider "google" {}

# The test inputs: outputs bucket example-outputs, billing account 0A0A0A-1B1B1B-2C2C2C.
variables {
  outputs_bucket  = "example-outputs"
  billing_account = "0A0A0A-1B1B1B-2C2C2C"
}

# The stand-in tfvars/0-org-setup.auto.tfvars.json, handing on the unit folders 222222222222 (weave) and
# 333333333333 (lab).
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
}

run "apply_with_the_key" {
  command = apply
}

run "a_listed_key_is_planned_in_its_key_ring" {
  command = plan

  assert {
    condition     = length(flatten([for u in module.unit : values(u.key_rings)])) == 1 && length(module.unit["lab"].key_rings) == 0
    error_message = "the stage does not make exactly one key ring, in weave's example"
  }
  assert {
    condition = (
      module.unit["weave"].key_rings["example/vault"].project == module.unit["weave"].projects["example"].project_id
      && module.unit["weave"].key_rings["example/vault"].location == "europe-north1"
      && can(regex("^t49-[a-z0-9]{6}$", module.unit["weave"].key_rings["example/vault"].name))
    )
    error_message = "key ring vault is not in t49-weave-example's project at europe-north1 with a name matching ^t49-[a-z0-9]{6}$"
  }
  assert {
    condition     = length(flatten([for u in module.unit : values(u.keys)])) == 1
    error_message = "the stage does not make exactly one key"
  }
  assert {
    condition = (
      module.unit["weave"].keys["example/vault/files"].key_ring == module.unit["weave"].key_rings["example/vault"].id
      && can(regex("^t49-[a-z0-9]{6}$", module.unit["weave"].keys["example/vault/files"].name))
      && module.unit["weave"].keys["example/vault/files"].purpose == "ENCRYPT_DECRYPT"
      && module.unit["weave"].keys["example/vault/files"].version_template[0].algorithm == "GOOGLE_SYMMETRIC_ENCRYPTION"
    )
    error_message = "key files is not a symmetric encrypt/decrypt key in key ring vault with a name matching ^t49-[a-z0-9]{6}$"
  }
  assert {
    condition = module.unit["weave"].keys["example/vault/files"].labels == tomap({
      "managed-by"    = "tackler"
      "tackler-stage" = "2-project-factory"
      "tackler-role"  = "vault-files"
    })
    error_message = "key files doesn't carry exactly managed-by=tackler, tackler-stage=2-project-factory, tackler-role=vault-files"
  }
}
