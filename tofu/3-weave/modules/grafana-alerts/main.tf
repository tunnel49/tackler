# Our Grafana's receiver and alerts, set up when this object is made or changed (cmd/grafana-alerts). An alert taken
# away stays at Grafana, where a person deletes it.
variable "stack" {
  description = "The stack at Grafana Cloud: its name, and its ID."
  type        = object({ name = string, id = string })
}

variable "receiver" {
  description = "What an alert calls: the receiver's name at Grafana, the address, extra headers, a template for the call's body, and the day its key was made."
  type        = object({ name = string, url = string, headers = map(string), payload = string, key_since = string })
}

variable "alerts" {
  description = "The alerts, by their name at Grafana: a title, a query on Grafana's logs and how often it is asked."
  type        = map(object({ title = string, query = string, interval = string }))
}

resource "terraform_data" "this" {
  # A change of any of these runs the program again, which changes the receiver and the alerts at Grafana.
  triggers_replace = {
    stack     = var.stack.id
    receiver  = var.receiver.name
    url       = var.receiver.url
    headers   = var.receiver.headers
    payload   = var.receiver.payload
    key_since = var.receiver.key_since
    alerts    = var.alerts
  }

  # It reads Tackler's Grafana key and the receiver's key from OpenTofu's own environment.
  provisioner "local-exec" {
    command = "RECEIVER_KEY=\"$TF_VAR_token_claude\" go run ../../cmd/grafana-alerts -stack \"$STACK\" -stack-id \"$STACK_ID\" -receiver \"$RECEIVER\" -url \"$URL\" -headers \"$HEADERS\" -payload \"$PAYLOAD\" -alerts \"$ALERTS\""
    environment = {
      STACK    = var.stack.name
      STACK_ID = var.stack.id
      RECEIVER = var.receiver.name
      URL      = var.receiver.url
      HEADERS  = jsonencode(var.receiver.headers)
      PAYLOAD  = var.receiver.payload
      ALERTS   = jsonencode([for name, a in var.alerts : { name = name, title = a.title, query = a.query, interval = a.interval }])
    }
  }
}
