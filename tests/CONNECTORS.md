# Official connector editing acceptance
2026-12-28, actual Classic editor on app.diagrams.net, using the previous
synthetic multi-layer document (no user files). Round objectives delivered
to the dedicated Feishu group before this round started.

1. Selected connector "request", saw the attached endpoints in green and
   intermediate/segment handles in blue. Selected endpoint dragged from
   the original group child control to a different rectangle in the
   overlapping pair. The actual graph XML reported `target="upper"`;
   it removed the old `entryX/entryY` constraint, preserved the source
   FIFO, edge ownership Signals, label and existing two waypoints, and
   added a third routing waypoint.
2. Dragged the target into empty canvas: the target reference was removed
   and `<mxPoint x="580" y="520" as="targetPoint"/>` recorded the free
   endpoint. Source remained attached. Dragged the horizontal segment
   midpoint downward: the segment moved while the free endpoint stayed
   at its original position, adding two explicit routing waypoints at
   (325,580) and (580,580).
3. Opened the contextual Line end menu; different arrowheads are offered.
   The actual selected entry encoded `endArrow=classic;endFill=1;`.
   (The menu click did not select a diamond despite the intended visual
   target.) The editor still shows the detached connector after save.
4. File → Save as → Download yielded the original-format fixture
   `fixtures/official-endpoint-segment.drawio`. This is an actual original
   editor download. Its exact data is an acceptance fixture, not a claim
   that our approximate router reproduces all intermediate routes.

Implementation target: selected endpoints can attach to a different visible
unlocked vertex or become a free point (retain opposite endpoint/owner/label
and unrelated XML); explicit and orthogonal segment handles change waypoints
without altering attached source/target or fixed free endpoints. Lock and
visibility rules from the layer stage remain intact. Common marker styles
first, not full router/line-jump/curved-line parity. Validate native roundtrip,
undo/redo and performance. 
