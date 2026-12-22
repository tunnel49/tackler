## Context

A description must hold every attribute, and Plan reads no live object. So an attribute that only
GitHub knows makes an object impossible to import until something prints it.

## Decisions

1. **The `id` is the import id.** The Status field's node ID was in the state but never read from
   it: each write reads the field first. A view was found by its node ID; its number identifies it
   as well, since it stays when the view is renamed and a new view gets a new one. Alternative:
   have loom's planning print the node IDs. That adds to a flow Tackler is replacing, and every
   later import needs it again.
2. **A view's change reads the views first**, to find the node ID GraphQL's mutations take, as its
   deletion already does. A view gone since the plan fails the change, naming it, with nothing
   written.

`github_project` keeps its node ID: it is imported already, and its description is known.
