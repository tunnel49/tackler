# A helper module for stage 0's scenarios that plan again with other organization policies
# (rule-lifted.tftest.hcl), not stage code: applied between two runs of stage 0, it rewrites the
# stage copy's only policy file, config/gcp/org-setup/organization/org-policies/test.yaml,
# which stage 0 reads with file(), with the given on/off rules enforced and nothing else, so the
# next run of the stage sees only that change. It uses only OpenTofu's built-in terraform_data
# and runs in the test's temporary tree (the stage copy is the working directory).

variable "enforce" {
  description = "The on/off rules to enforce, in FAST's form."
  type        = list(string)
}

locals {
  path = "${path.cwd}/../../config/gcp/org-setup/organization/org-policies/test.yaml"
}

resource "terraform_data" "policies" {
  input = var.enforce

  provisioner "local-exec" {
    command = "printf '%s' \"$POLICIES\" > \"$POLICIES_PATH\""
    environment = {
      POLICIES      = yamlencode({ for c in var.enforce : c => { rules = [{ enforce = true }] } })
      POLICIES_PATH = local.path
    }
  }
}
