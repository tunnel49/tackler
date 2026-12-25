# A public GitHub repository our Grafana reads dashboards from, set up when this object is made or changed
# (cmd/grafana-repository). Grafana then reads it once a minute by itself, so a new dashboard needs no Apply.
# Taking the object away leaves the repository at Grafana, where a person deletes it.
variable "stack" {
  description = "The stack at Grafana Cloud: its name, and its ID."
  type        = object({ name = string, id = string })
}

variable "name" {
  description = "The repository's name at Grafana."
  type        = string
}

variable "repository" {
  description = "What Grafana reads: the folder's title there, and the repository's address, branch and folder."
  type        = object({ title = string, url = string, branch = string, path = string })
}

resource "terraform_data" "this" {
  # A change of any of these runs the program again, which changes the repository at Grafana.
  triggers_replace = {
    stack  = var.stack.id
    title  = var.repository.title
    url    = var.repository.url
    branch = var.repository.branch
    path   = var.repository.path
  }

  # It reads Tackler's Grafana key from OpenTofu's own environment.
  provisioner "local-exec" {
    command = "go run ../../cmd/grafana-repository -stack \"$STACK\" -stack-id \"$STACK_ID\" -name \"$NAME\" -title \"$TITLE\" -url \"$URL\" -branch \"$BRANCH\" -path \"$FOLDER\""
    environment = {
      STACK    = var.stack.name
      STACK_ID = var.stack.id
      NAME     = var.name
      TITLE    = var.repository.title
      URL      = var.repository.url
      BRANCH   = var.repository.branch
      FOLDER   = var.repository.path
    }
  }
}
