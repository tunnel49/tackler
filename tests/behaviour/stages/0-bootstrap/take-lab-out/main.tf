# A helper module for the scenario "A unit taken out of the configuration"
# (unit-taken-out.tftest.hcl), not stage code: applied between two runs of stage 0, it writes
# the stage copy's config/gcp/project-factory/, which stage 0 reads with fileset(), so the next run of
# the stage sees other units. It uses only OpenTofu's built-in terraform_data and runs in the
# test's temporary tree (the stage copy is the working directory).

variable "files" {
  description = "The new content of config/gcp/project-factory/: path in it → the file's text."
  type        = map(string)
}

resource "terraform_data" "units" {
  input = var.files

  # The directory is written anew: each file's text goes through base64, so no quoting can
  # break the command.
  provisioner "local-exec" {
    command = join(" && ", concat(["rm -rf ../../config/gcp/project-factory"], [
      for p, text in var.files :
      "mkdir -p \"../../config/gcp/project-factory/${dirname(p)}\" && printf '%s' '${base64encode(text)}' | base64 -d > \"../../config/gcp/project-factory/${p}\""
    ]))
  }
}
