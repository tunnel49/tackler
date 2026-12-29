## Summary

The board has a view for what waits for an approval. It only knows pull requests, so a design that waits on its issue is
nowhere to be seen, and an empty view says too little. This change has the view list issues too, those with the label
`needs-approval`. Whoever writes a design sets the label when it is ready to be read. So what could go wrong? If the label
is forgotten, the design is as hidden as before. If you say yes, the view keeps its address and gets one more group.
