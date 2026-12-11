# state

OpenTofu state for tackler (`tackler.tfstate`, encrypted). Written only by the apply job of
"Setup · Plan and apply", one commit per run that changed it. Don't edit by hand; to go back,
revert a commit here and run the workflow (docs/design.md, State on an orphan branch).
