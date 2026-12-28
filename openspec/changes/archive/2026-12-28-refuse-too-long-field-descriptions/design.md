## Summary

GitHub takes at most 100 characters as an issue field's description, and today only the Apply finds out. This change
shortens the one that is too long and lets the plan refuse the next one. Why not check the descriptions of issue types
too? Two of those are longer than 100 characters, and GitHub took them. If you say yes, a description that is too long
is found in the pull request.
