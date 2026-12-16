# A helper module for stage 0's scenarios that plan again with org policy files taken out
# (rule-lifted.tftest.hcl), not stage code: applied between two runs of stage 0, it removes the
# given files from the stage copy's config/gcp/org-setup/organization/org-policies/, which stage
# 0 reads with fileset() and file(), so the next run of the stage sees the rules they held taken
# out. It uses only OpenTofu's built-in terraform_data and runs in the test's temporary tree (the
# stage copy is the working directory).

variable "files" {
  description = "The org policy files to remove, by name (such as sql.yaml)."
  type        = list(string)
}

resource "terraform_data" "removed" {
  input = var.files

  provisioner "local-exec" {
    command = "cd \"$POLICIES\" && rm -- $FILES"
    environment = {
      POLICIES = "${path.cwd}/../../config/gcp/org-setup/organization/org-policies"
      FILES    = join(" ", var.files)
    }
  }
}
