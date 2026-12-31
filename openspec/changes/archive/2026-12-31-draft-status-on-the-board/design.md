## Summary

GitHub keeps an issue's status and its Status on a project the same when the names match. So the project needs an option
`Draft`, and the two boards that are for work at hand filter it out. The table by type keeps drafts, because they have to
be found by whoever reads them over. So what could go wrong? Loom's intake gives an issue without a Status `Backlog`. If
it reads a new draft before GitHub has copied its status to the project, the draft becomes `Backlog`. That can only be
seen once the option is live.
