# A helper module for stage 0's scenarios that plan again with the logs project's display name
# changed (logs-id-kept.tftest.hcl), not stage code: applied between two runs of stage 0, it
# rewrites the stage copy's config/gcp/org-setup/projects/core/log-0.yaml, which stage 0 reads
# with file(), with descriptive_name set to the given name and everything else as it was, so the
# next run of the stage sees only that change. It uses only OpenTofu's built-in terraform_data and
# runs in the test's temporary tree (the stage copy is the working directory).

variable "project" {
  description = "The logs project's new display name (descriptive_name in config/gcp/org-setup/projects/core/log-0.yaml)."
  type        = string
}

locals {
  path = "${path.cwd}/../../config/gcp/org-setup/projects/core/log-0.yaml"
  log0 = yamldecode(file(local.path))
}

resource "terraform_data" "log0" {
  input = var.project

  provisioner "local-exec" {
    command = "printf '%s' \"$LOG0\" > \"$LOG0_PATH\""
    environment = {
      LOG0      = yamlencode(merge(local.log0, { descriptive_name = var.project }))
      LOG0_PATH = local.path
    }
  }
}
