# A helper module for stage 0's scenarios that plan again with other organization policies
# (rule-lifted.tftest.hcl), not stage code: applied between two runs of stage 0, it rewrites the
# stage copy's config/gcp/org.yaml, which stage 0 reads with file(), with policies.enforce set
# to the given rules and everything else as it was, so the next run of the stage sees only that
# change. It uses only OpenTofu's built-in terraform_data and runs in the test's temporary tree
# (the stage copy is the working directory).

variable "enforce" {
  description = "The on/off rules to enforce (policies.enforce in config/gcp/org.yaml)."
  type        = list(string)
}

locals {
  path = "${path.cwd}/../../config/gcp/org.yaml"
  org  = yamldecode(file(local.path))
}

resource "terraform_data" "org" {
  input = var.enforce

  provisioner "local-exec" {
    command = "printf '%s' \"$ORG\" > \"$ORG_PATH\""
    environment = {
      ORG      = yamlencode(merge(local.org, { policies = merge(try(local.org.policies, {}), { enforce = var.enforce }) }))
      ORG_PATH = local.path
    }
  }
}
