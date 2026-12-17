# A helper module for stage 2-project-factory's scenarios that plan again with changed projects
# (such as id-kept.tftest.hcl), not stage code: applied between two runs of the stage, it writes the
# stage copy's config/gcp/project-factory/, which the stage reads with file(), so the next run of
# the stage sees other projects. It uses only OpenTofu's built-in terraform_data and runs in the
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
