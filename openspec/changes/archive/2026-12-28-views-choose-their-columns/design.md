## Summary

Our board can't show us labels, unless somebody sets that by hand on every view. And when Tackler makes a view again, what
was set by hand is gone. With this change, Tackler can be told which columns a view shows, and in which order. The view
itself stays, so links to it keep working. What if we say nothing about a view's columns? Then it keeps the ones it has.
So what could go wrong? GitHub hides the name of one kind of column when Tackler reads a view, the issue type. If somebody
removes that column by hand, Tackler won't notice. If you say yes, the factory builds this, and the columns of our own
views follow in a small change after it.

## Script

Setting: the board, on a day when somebody looks for what to review first.

Actors: Narrator; Owner, who looks at the board; Tackler, which keeps the board as it is written down; GitHub.

### Scene 1: The labels get a column

**Narrator:** Somebody writes down that a view shows the title, then the labels, then the status.

**Tackler:** GitHub, show these three in this view, in this order.

**GitHub:** Done. It's still the same view.

**Owner:** My link still works, and now I see the stars.

*New visible fields change the view in place*

### Scene 2: A column that isn't there

**Narrator:** Somebody misspells the name of a column.

**Tackler:** This project has no such field. I changed nothing. These are the fields it has.

*A visible field the project doesn't have changes nothing*

### Scene 3: Somebody moves a column by hand

**Owner:** I dragged the labels to the end, just to try.

**Tackler:** At the next plan I see that the order differs, and I propose to put it back.

*Visible fields changed outside Tackler are set back*

## Choices

- **The whole list, or nothing.** GitHub takes the complete list of columns and no single one. To add only the labels,
  Tackler would have to read what is there first, and a plan couldn't show the result.
- **No sort order here.** GitHub takes that only when a view is made, so changing it would give the view a new address.
